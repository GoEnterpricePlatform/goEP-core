# GoEP Core Modular Architecture

This guide explains how to add and compile backend addons. Official modules are linked statically: manifests provide discoverable metadata, but do not load Go code from disk. Adding an implementation requires regenerating the registry and building a new executable.

## Composition flavors

`backend.Config.Flavor` selects how addons are composed. If omitted, the empty value selects `backend.FlavorLite`. The main server (`cmd/api/server/v1`) explicitly declares `FlavorLite`.

- **Lite (`lite`, default):** discovers and validates addons, resolves dependencies, and initializes them in order. All backend modules compatible with the database provider are loaded and their API routes are registered. It does not read or create lifecycle state and does not use the `goep_core_modules` collection.
- **Managed (`managed`):** preserves the existing persisted install and enable lifecycle. This is the previous flavor, available to resume when in-app module administration is implemented.

The generated registry statically links addons in both flavors. “Lite” simplifies startup loading; it does not install Go code from the addons directory.

The implementation is split between `internal/modules/backend/lite/` and `internal/modules/backend/managed/`. Dispatch, configuration types, and shared service composition remain in `internal/modules/backend/`. The PostgreSQL migrations and schema for `goep_core_modules` also belong to `managed/`. Until further notice, do not apply Managed migrations; `make migrate-up` applies the Lite addon migrations only. See `docs/postgresql-migrations.md` for the current migration policy.

## Managed lifecycle

This section documents the `managed` flavor; it does not describe the default startup path.

- **Available:** its manifest was discovered and a compiled factory exists with the same name.
- **Installed:** persisted state contains `installed: true`.
- **Enabled:** state contains `enabled: true`; its API routes are registered on the public mux at startup.

State is global to the GoEP Core installation and is stored in MongoDB in `goep_core_modules`. On a fresh installation with an empty collection, discovered official modules are installed and enabled. Later startups use the saved state. If the collection is not empty, modules without a document remain disabled.

State changes take effect on the next startup. Web App is not yet part of the lifecycle: backend services are built so its pages continue to work, while API routes for disabled modules are isolated.

## Add a backend module

1. Create the directory and manifest under `addons/`:

   ```json
   {
     "name": "reports",
     "version": "1.0.0",
     "summary": "Report generation",
     "depends": ["identity"]
   }
   ```

   The existing AI module uses `ai-tool-calling` as both its directory and name.

2. Implement the module and its Go constructor in `addons/<name>/config/`. The package must expose exactly one constructor with this shape: `func New...Module(ModuleConfig) (*Module, error)`. The generator detects it automatically.

3. Implement `RegisterBackendModule(*modules.Registry) error` in the same package. This adapter builds the typed `ModuleConfig`, obtains dependencies with `modules.RequireService[T]`, and provides contracts to other modules with `modules.ProvideService[T]`. Add dependencies to `depends` for the modules that provide those contracts.

4. Regenerate the compiled registry:

   ```powershell
   go generate ./internal/modules/backend
   ```

   The generator reads direct manifests under `addons/` and updates `internal/modules/backend/factories_gen.go`. Do not edit the generated file or add manual imports to `factories.go`.

5. The backend initializes the adapter automatically based on `depends`; do not call the constructor from `internal/modules/backend/composition.go`. If other infrastructure code, such as `cmd/api/server/v1`, needs a service from the new module, expose it through `backend.Modules` and connect it at that application boundary.

6. Add tests for the manifest, factory, dependencies, required contracts, and the module's public routes.

7. Run the modular system tests and build a new binary:

   ```powershell
   go generate ./internal/modules/backend
   go test ./internal/modules/...
   go test ./cmd/api/...
   go build ./cmd/api/env/dev/main
   go build ./cmd/api/env/prod
   ```

## Managing lifecycle from Go

The bootstrap returns a `*lifecycle.Manager` in `backend.Modules.Lifecycle`. The manager provides `List`, `Install`, `Enable`, and `Disable`; it checks that dependencies are installed and enabled, and does not remove module data when disabling a module.

Example from backend code that has received `backend.Modules`:

```go
if err := backend.Lifecycle.Install(ctx, "reports"); err != nil {
    return err
}
if err := backend.Lifecycle.Enable(ctx, "reports"); err != nil {
    return err
}
```

To disable the module:

```go
if err := backend.Lifecycle.Disable(ctx, "reports"); err != nil {
    return err
}
```

The application does not yet expose endpoints or a CLI command for module administration. These operations are the internal API for integration with an administrative interface. Uninstalling is not implemented. The current policy is to disable a module first and, when uninstall is implemented, remove only its state document; data collections will not be deleted automatically.

## Testing with MongoDB

The standard suite does not require a MongoDB server. To also run the real persistence test across two connections, set `GOEP_TEST_MONGODB_URI` to a test instance:

```powershell
$env:GOEP_TEST_MONGODB_URI = "mongodb://localhost:27017"
go test ./internal/modules/lifecycle -run TestMongoStorePersistsStateAcrossClients
```

The test uses a uniquely named temporary database and removes it when finished. Do not point this variable at a database with important data.

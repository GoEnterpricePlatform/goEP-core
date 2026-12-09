# Module Registry Generator Guide

This guide explains what the CLI's `generate-module-registry` subcommand does, when it runs, who uses it, and which files it updates.

## Short version

The generator reads modules under `addons/` and updates these Go files:

```text
internal/modules/backend/factories_gen.go
internal/modules/assets/static_assets_gen.go
addons/<module>/static_assets_gen.go
addons/<module>/database/postgresql/migrations/migrations_gen.go
internal/modules/migrations/addons_gen.go
internal/modules/i18n/catalog_gen.go
```

Migration files are generated for backend addons that declare PostgreSQL support and have at least one `.up.sql` migration. The central registry stores their filesystems and manifest dependencies. All generated code stays in the repository and is compiled into the application by Go. The generator does not store registry records in MongoDB.

## Who uses it and when

It is used by developers who create or maintain backend modules:

- When creating a module.
- When removing a module.
- When changing which module packages should be compiled into the backend.
- When adding or removing PostgreSQL migrations from an addon.
- When activating, deactivating, or deleting a module with the CLI.

You do not need to run it when starting the API or after every internal module change. `make run`, `go build`, and `go test` do not invoke `go generate` automatically.

If you create a scaffold with the repository CLI, the generator runs at the end of that command:

```powershell
go run ./cmd/goep create-module invoices
```

If you create or remove a module manually, run it from the repository root:

```powershell
go generate ./internal/modules/backend
```

That command finds the `//go:generate` directive in `internal/modules/backend/factories.go`. The directive runs the CLI's `generate-module-registry` subcommand with `addons/` as input. It generates `factories_gen.go`, asset registries, i18n catalogs, and, when applicable, PostgreSQL migration embeds and the central migration registry. It does not run migrations against a database.

You can also run the program directly from the repository root. Its default paths are the same:

```powershell
go run ./cmd/goep generate-module-registry
```

For normal development, use the CLI to create modules and `go generate` after manual changes. Do not edit `factories_gen.go` directly.

## Module activity in the compiled app

The required `active` field in `manifest.json` controls whether a module is linked into the running app. Every manifest must set it explicitly to `true` or `false`; the manifest reader and registry generator reject a missing or `null` value. The create command asks whether the new module should be active; a non-interactive command can use `--active active` or `--active inactive`.

Use the CLI to change the state and regenerate the registries together:

```powershell
go run ./cmd/goep module activate invoices
go run ./cmd/goep module deactivate invoices
```

The interactive menu also lists each module's current state and lets you toggle it. A module cannot be deactivated while an active module depends on it, and activation is blocked until its dependencies are active. These checks keep the generated runtime dependency graph usable.

An inactive module is omitted from the compiled backend/web initializer registry, static asset registry, and translation catalog. **Its PostgreSQL migrations remain in the Lite migration registry.** Lite continues to apply the complete PostgreSQL schema set, regardless of which modules are active in the runtime. This active flag is source/build configuration; it is separate from Managed's persisted installation or enable state.

To remove a module, use the interactive menu or:

```powershell
go run ./cmd/goep module delete invoices
```

The CLI requires typing the exact module name before deleting its source files and regenerating the registries. It refuses to delete a module referenced by another module's dependency list. Deleting the source does **not** drop that module's database tables or data, and removes its migration files from future builds. Review the migration history and data separately before deleting a module already used by a database. `--yes` skips the confirmation prompt for a deliberate scripted use.

## Files it reads

The generator scans each direct subdirectory under `addons/`. Each backend module (a manifest without `type` or with `"type": "backend"`) requires a constructor and `RegisterBackendModule`. Each module with `"type": "web"` requires `RegisterWebModule(*modules.Registry) error`. Active modules are linked in `NewCompiledRegistry`; the composer initializes backend modules first, then web modules with the available services.

1. A `manifest.json` with a non-empty `name` field.
2. A `config/` package with exactly one exported constructor shaped like `func Name(ModuleConfig) (*Module, error)`.
3. A `RegisterBackendModule` function for backend modules or a `RegisterWebModule` function for web modules. It must be declared in a Go file under `config/`.

Por ejemplo, para `addons/invoices/`, espera una estructura similar a esta:

```text
addons/invoices/
├── manifest.json
└── config/
    ├── module_config.go
    └── backend_module.go
```

The generator does not inspect or generate code for `domain/`, `service/`, `handler/`, or `repository/`. Those packages contain the module implementation and are outside the registry list.

## Code it generates

`factories_gen.go` imports active modules' `config` packages and creates `NewCompiledRegistry()`. That function creates an in-memory registry and calls `RegisterBackendModule` for active backend modules and `RegisterWebModule` for active web modules.

For i18n, each module keeps `en.json` and `es.json` in `addons/<module>/i18n/`. The generator maintains `messages.go` there to embed those files and builds `internal/modules/i18n/catalog_gen.go`, which imports active i18n packages and registers their messages with the shared manager. `internal/shared/i18n` remains the generic engine; `internal/modules/i18n` only composes the available catalogs. Each module's name and description in the module list also live in its own catalogs under `module.<slug>.name` and `module.<slug>.summary`. Removing or deactivating a module and regenerating removes its import and registration.

For assets, it generates `addons/<module>/static_assets_gen.go` alongside the module code. Each file embeds only `static/dist/`. Then `internal/modules/assets/static_assets_gen.go` creates a map from active manifest names to the embedded addon filesystems. This separate package prevents the static service from depending on backend composition. In simplified form:

```go
// addons/invoices/static_assets_gen.go
package module

import "embed"

//go:embed static/dist
var StaticAssets embed.FS

// internal/modules/assets/static_assets_gen.go
package assets

var StaticDirectories = map[string]fs.FS{
    "invoices": assetModuleN.StaticAssets,
}
```

For PostgreSQL, whether a module is active or inactive, the generator creates `migrations_gen.go` in
`addons/<module>/database/postgresql/migrations/`, where it embeds the module's SQL files. `internal/modules/migrations/addons_gen.go` imports only backend modules that declare PostgreSQL and have `.up.sql` files; it includes their manifest dependencies so the runner applies them in order. If you add a migration after creating the module, run `go generate` again to update these files.

The asset compiler creates `static/dist/module-assets.json` even when the module declares no scripts, styles, or public files. This marker lets Go compile the `embed`; the server does not publish it as an asset.

The factory registry has this simplified shape:

```go
// Code generated by goep generate-module-registry; DO NOT EDIT.
package backend

import (
    module0 "github.com/GoEnterpricePlatform/goEP-core/addons/ai-tool-calling/config"
    module1 "github.com/GoEnterpricePlatform/goEP-core/addons/billing/config"
    // ...one import per module...
    "github.com/GoEnterpricePlatform/goEP-core/internal/modules"
)

func NewCompiledRegistry() (*modules.Registry, error) {
    registry := modules.NewRegistry()
    if err := module0.RegisterBackendModule(registry); err != nil {
        return nil, err
    }
    if err := module1.RegisterBackendModule(registry); err != nil {
        return nil, err
    }
    // ...one call to the appropriate registrar per module...
    return registry, nil
}
```

The `module0`, `module1`, and similar aliases are generated import names. Modules are sorted by manifest name, so the number is not a permanent module identifier.

## Example: add `invoices`

After creating the Invoices manifest and `config` package, run:

```powershell
go generate ./internal/modules/backend
```

The generator also scans the other directories under `addons/`, sorts the modules, and updates `internal/modules/backend/factories_gen.go`. In this example, `moduleN` represents the numeric alias assigned to that package:

```go
moduleN "github.com/GoEnterpricePlatform/goEP-core/addons/invoices/config"
```

and it registers the adapter:

```go
if err := moduleN.RegisterBackendModule(registry); err != nil {
    return nil, err
}
```

In the actual file, the alias would be `module0`, `module1`, and so on. For `invoices`, the number depends on the names of all current modules and their alphabetical order. Do not choose or change it by hand.

After regenerating, run the app as usual:

```powershell
make run
```

The build includes `factories_gen.go`. At startup, the backend calls `NewCompiledRegistry()` to register active implementations in memory and compares that registry with active manifests discovered under `addons/`. It then traverses modules in dependency order; in Managed flavor, persisted lifecycle state determines whether each active module receives the public mux or an isolated mux for its API routes.

## Relationship to MongoDB

The generator **does not connect to MongoDB or write data**. It only reads files and generates `factories_gen.go` in the repository.

The application does use MongoDB at startup to read and save module lifecycle state (for example, whether modules are installed or enabled). This process is separate from registry generation. Generating the file does not install or enable a module in the database.

## If you forget to regenerate

- **You add a module and run `make run` without generating:** discovery finds its manifest, but the compiled registry does not contain its implementation. The backend reports that the discovered module has no compiled implementation.
- **You remove a module package without regenerating:** `factories_gen.go` may still import the removed package and the build fails.
- **You remove only the manifest without regenerating:** the registry may contain a factory without a manifest, and startup validation fails.
- **You change logic inside an existing module:** regeneration is unnecessary as long as the module list, manifest, and registrar (`RegisterBackendModule` or `RegisterWebModule`) stay the same.

## Reported errors

Generation stops if it cannot read a manifest, the `name` field is missing, a backend module does not have exactly one constructor with the expected shape, or the registrar for its type is missing. Fix the module named in the error and run `go generate ./internal/modules/backend` again.

Include generated files in the change with the module files. This gives anyone building the repository the same registries without running the generator at application startup.

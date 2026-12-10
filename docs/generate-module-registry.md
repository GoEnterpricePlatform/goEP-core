# Module Registry Generator Guide

This guide explains what the CLI's `generate-module-registry` subcommand does, when it runs, who uses it, and which files it updates.

## Short version

The generator reads modules under `addons/` and updates these Go files:

```text
internal/modules/backend/factories_gen.go
internal/modules/assets/static_assets_gen.go
addons/<module>/static_assets_gen.go
addons/<module>/database/postgresql/migrations/migrations_gen.go
internal/modules/migrations/migrations_gen.go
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

## Runtime activity and Lite migration selection

Every manifest must set both `active` and `install` explicitly to `true` or `false`; the manifest reader and registry generator reject a missing or `null` value.

`active` controls runtime composition: backend/web registration, static assets, and translations. `install` controls whether the module's PostgreSQL migrations are included in the Lite migration registry. It is a source/build setting; it does not record what a particular database has already applied, and changing it never drops tables or data.

For a module with PostgreSQL migrations, `active: true` requires `install: true`. An inactive module can remain installed so its schema is still included in Lite migrations. Modules without PostgreSQL migrations can be active while `install` is false. The create command chooses `install: true` when PostgreSQL is selected and `false` otherwise.

Use the CLI to change the state and regenerate the registries together:

```powershell
go run ./cmd/goep module activate invoices
go run ./cmd/goep module deactivate invoices
```

The interactive menu lists both states and offers separate toggles. A module cannot be deactivated while an active module depends on it, and activation is blocked until its dependencies are active. For modules with PostgreSQL migrations, activation is also blocked until `install` is true.

After activating a module, rebuild and restart the application so it loads the regenerated registry. Then sign out and sign in again as an administrator: the current access token still contains the previous session permissions, so the module may not appear in the module list until a fresh session is created.

To include or exclude PostgreSQL migrations in Lite, use:

```powershell
go run ./cmd/goep module install invoices
go run ./cmd/goep module uninstall invoices
```

Installing a module's migrations requires migration-bearing dependencies to be installed first. Excluding a migration-bearing module is blocked while it is active or while an installed dependent needs it. The generator checks these dependency rules too, so editing JSON by hand cannot create an invalid registry.

## Which generated files change

| Manifest change | Generated output affected | Output that stays independent |
| --- | --- | --- |
| `active` | `internal/modules/backend/factories_gen.go`, `internal/modules/assets/static_assets_gen.go`, `internal/modules/i18n/catalog_gen.go` | PostgreSQL migration registries and each addon's embed source |
| `install` | `internal/modules/migrations/migrations_gen.go` | Factories, central asset/i18n registries, and each addon's `migrations_gen.go` embed source |

The per-addon files `addons/<module>/static_assets_gen.go` and `addons/<module>/database/postgresql/migrations/migrations_gen.go` are generated from source assets and SQL files. They do not change just because `active` or `install` changes. The central migration registry includes only modules with `install: true` and PostgreSQL `.up.sql` files. Lite applies that selected set in dependency order.

`install: false` only excludes migrations from future Lite runs of the built application. It does not reverse migrations already applied to a database. Review database history and data separately; do not treat `module uninstall` as a rollback or data deletion command.

## Developer verification checklist

After changing either state, regenerate and inspect the generated files. Then verify these cases manually:

**`active`**

1. Set a module to inactive and regenerate. Confirm it is removed from `factories_gen.go`; if it has assets or translations, confirm it is removed from the central asset or i18n registry.
2. With a dependency inactive, try to activate its dependent. Confirm the CLI rejects the change and names the dependency.
3. Activate the dependency first, then the dependent. Confirm both are present in the runtime registry.
4. With an active dependent, try to deactivate its dependency. Confirm the CLI rejects the change.
5. For a module with PostgreSQL migrations and `install: false`, try to activate it. Confirm the CLI rejects it until its migrations are included.

**`install`**

1. Set a PostgreSQL module to `install: false` and regenerate. Confirm only that module's migration import/entry disappears from `internal/modules/migrations/migrations_gen.go`; its per-addon `migrations_gen.go` remains.
2. With a migration-bearing dependency excluded, try to install its dependent. Confirm the CLI rejects the change.
3. Install the dependency first, then the dependent. Confirm both entries appear in the central registry and the dependency remains ordered before the dependent when Lite runs.
4. With an installed dependent, try to uninstall its migration-bearing dependency. Confirm the CLI rejects the change.
5. Try to uninstall a migration-bearing module while it is active. Confirm it is rejected; deactivate it first, then retry.
6. On a disposable database, run Lite `up` with a selected module included and confirm its migrations apply. Exclude it and run against a fresh disposable database to confirm they are omitted. Do not use a production database for this check.
7. Confirm excluding an already-applied module does not drop its tables or data; the `install` flag is not a database rollback.

Finally, build the application so the generated registries and imports are compiled together.

To remove a module, use the interactive menu or:

```powershell
go run ./cmd/goep module delete invoices
```

The CLI requires typing the exact module name before deleting its source files and regenerating the registries. It refuses to delete a module referenced by another module's dependency list. Deleting the source does **not** drop that module's database tables or data, and removes its migration files from future builds. Review the migration history and data separately before deleting a module already used by a database. `--yes` skips the confirmation prompt for a deliberate scripted use.

## Files it reads

The generator scans each direct subdirectory under `addons/`. Each manifest must provide `active` and `install`. Each backend module (a manifest without `type` or with `"type": "backend"`) requires a constructor and `RegisterBackendModule`. Each module with `"type": "web"` requires `RegisterWebModule(*modules.Registry) error`. Active modules are linked in `NewCompiledRegistry`; the composer initializes backend modules first, then web modules with the available services.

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

For PostgreSQL, the generator creates `migrations_gen.go` in `addons/<module>/database/postgresql/migrations/`, where it embeds the module's SQL files, regardless of `install`. `internal/modules/migrations/migrations_gen.go` imports only backend modules with `install: true` that declare PostgreSQL and have `.up.sql` files; it includes their manifest dependencies so the runner applies the selected set in order. If you add a migration after creating the module, run `go generate` again to update these files.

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

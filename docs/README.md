# Modular Architecture Documentation

The [GoEP Core modular architecture guide](modular-architecture.md) provides an overview.

For test commands, generated mocks, and coverage guidance, see [Testing](testing.md).

For a step-by-step guide to adding a module, see [Add a Backend Module](add-module.md).

To distinguish source schemas from schema assembly and PostgreSQL migrations, see [PostgreSQL Schemas and Migrations](postgresql-migrations.md).

For a complete workflow with example SQL, see [Example: PostgreSQL Module](example-module-postgresql.md).

For the migration runner and per-module execution flow, see [PostgreSQL Migrations](postgresql-migrations.md#apply-and-roll-back-in-databases).

To choose between TypeScript, Go handlers, and Datastar signals when implementing the UI, see [UI: Choosing an Interaction Layer](ui-guidelines.md).

To translate the Go UI by module, see [Internationalization](internationalization.md).

## Repository CLI

From the repository root, run the CLI without arguments to open the interactive menu:

```powershell
go run ./cmd/goep
```

The menu can create a module or assemble the PostgreSQL schema. You can also invoke actions directly from the command line.

### Create a module scaffold

From the repository root, run the CLI and provide a lowercase module name. Use hyphens to separate words:

```powershell
go run ./cmd/goep create-module invoices
```

To set the display name and description without prompts, pass their English values:

```powershell
go run ./cmd/goep create-module --name "Sales reports" --summary "Sales reports module" --ui dashboard --ui-layout replace sales-reports
```

The CLI prompts for these values when the options are omitted. The CLI and generated module scaffold use English text.

The command asks which database and UI type to use, and whether to show the `GOEP CORE` top bar. `--ui` accepts `simple` or `dashboard`; dashboard always uses the GoEP sidebar. `--ui-layout` accepts `topbar` (show the `GOEP CORE` top bar) or `replace` (hide it). If omitted, the CLI selects `replace`. Cards open the generated UI at `/v1/<name>/`.

The command creates `manifest.json`, the base `config/` and `domain/` packages, `ui/handler/` and `ui/pages/`, and `static/` with `assets.json`, `src/ts/`, `src/css/`, and `public/` under `addons/<name>/`. It then generates the Templ templates and runs `go generate ./internal/modules/backend` to add the module to the compiled registry. If a directory with that name already exists, the CLI stops without overwriting it. Complete the constructor with any services, routes, and assets the module needs; the scaffold does not add business logic or compile assets.

For `--ui dashboard`, the CLI also creates `ui/navigation/menu.go` with a sample plain link and expandable group. Edit `AdminMenu` there to add links or groups with `Children`. The generated handler resolves child routes and updates the title and active state. To add page content, register a route in `ui/handler/` and create its Templ view in `ui/pages/`. The `addons/billing` example organizes one view per provider in `ui/pages/payments/` and `ui/pages/subs/`.

## Reference documents

- [Backend Composition and Service Injection](backend-module-composition.md)
- [Manifest Discovery](module-discovery.md)
- [Compiled Registry and Dependencies](compiled-module-registry.md)
- [Detailed Registry Generator Guide](generate-module-registry.md)
- [Web App Module Asset Roadmap](web-app-module-assets.md)
- [Lifecycle Persistence](module-lifecycle.md)

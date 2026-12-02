# PostgreSQL Schemas and Migrations

This guide distinguishes schema assembly (`goep schema`) from versioned migrations that change a database.

## What `go run ./cmd/goep schema` does

From the repository root, the command reads these source files:

| Owner | Source file |
| --- | --- |
| identity | `addons/identity/database/postgresql/schema.sql` |
| posts | `addons/posts/database/postgresql/schema.sql` |
| catalog | `addons/catalog/database/postgresql/schema.sql` |
| billing | `addons/billing/database/postgresql/schema.sql` |

It generates `schema.sql` and `dev_reset.sql` under `internal/clients/postgresql/model/`. It also generates `managed_schema.sql` for the Managed-only schema:

- `schema.sql`: an assembled copy of the source schemas, with `IF NOT EXISTS` for tables and indexes.
- `dev_reset.sql`: first drops the included tables, then adds the assembled schema. **This is destructive; use it only with a disposable development database.**
- `managed_schema.sql`: assembled from Managed flavor `.up.sql` migrations and contains `goep_core_modules`; it is not part of the Lite schema or default reset.

The command does not connect to PostgreSQL, execute SQL, or change migration history. The application does not run `schema.sql` at startup either. These files are references and support the local reset workflow.

The source file list is currently explicit in `internal/cli/schema.go`. Therefore, creating a new addon does not automatically add it to `schema.sql`.

## When to run `schema`

Run `go run ./cmd/goep schema` (or `make schema`) after editing one of the source `schema.sql` files when you want to update the reference bundle and local reset.

You do not need to run it when creating an empty module. `go run ./cmd/goep create-module <name>` creates the addon scaffold and regenerates Go registries, but does not create tables or run `schema`.

If a new addon will use PostgreSQL and you want its schema in the generated bundle, create `addons/<name>/database/postgresql/schema.sql`, add that file to the `files` list in `internal/cli/schema.go`, and then run `go run ./cmd/goep schema`. The order must respect foreign keys between modules.

## Add a migration

Database migrations live with the schema owner:

```text
addons/<name>/database/postgresql/migrations/
├── 000001_create_example.up.sql
└── 000001_create_example.down.sql
```

The Managed flavor keeps its lifecycle migration in `internal/modules/backend/managed/migrations/` and its reference schema in `internal/modules/backend/managed/postgresql/schema.sql`. The Lite set does not include those files in `schema.sql` or `dev_reset.sql`. Use increasing numbers per module. Each `up` describes a forward change and each `down` rolls it back. A migration that has already been deployed is immutable: add another migration to change the schema.

For an addon:

1. Declare `"postgresql"` in `database_providers` in `manifest.json`.
2. Create a numbered `.up.sql` and `.down.sql` pair in the module directory.
3. Regenerate the embedded code and registry from the repository root:

   ```powershell
   go generate ./internal/modules/backend
   ```

   `create-module` runs this step when creating the scaffold. If you add migrations later, run it again.

4. Review `addons/<name>/database/postgresql/migrations/migrations_gen.go` and `internal/modules/migrations/addons_gen.go`; these files are generated and must not be edited manually.
5. Apply the migrations to the target database:

   ```powershell
   make migrate-up
   ```

The generated registry includes backend addons that declare PostgreSQL and have `.up.sql` migrations. The runner orders them by `depends`. Web addons and addons without PostgreSQL are excluded.

## Module creation through the CLI

```text
go run ./cmd/goep create-module reports
    └─ creates addons/reports/ and its manifest.json
    └─ runs go generate ./internal/modules/backend
       └─ regenerates factories, assets, and the migration registry
```

The scaffold does not contain a PostgreSQL schema or migrations, so the migration registry will not include the module until you add an `.up.sql` file and regenerate. The `schema` command is separate and is not run by `create-module`.

## Apply and roll back in databases

`make migrate-up` applies the Managed lifecycle migration, then addon migrations in dependency order, matching the API configured with `FlavorManaged`. Use `make migrate-lite-up` to apply addon migrations only. Each owner maintains its own version table: `schema_migrations_managed` and `schema_migrations_<module>`.

`make migrate-down` rolls back the Managed set; `make migrate-lite-down` rolls back the Lite set. Review the `down` SQL before using it because it may remove tables or data. In production, back up the database and run `migrate-up` before starting the new version.

The API does not apply migrations at startup. In development and production, explicitly run the migration command against the appropriate database.

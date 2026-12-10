# PostgreSQL Schemas and Migrations

This guide distinguishes schema assembly (`goep schema`) from versioned migrations that change a database.

> **Migration policy:** until further notice, use only the Lite migration set. Do not run `up managed` or `down managed`, directly or through automation. The Managed migration code remains in the repository, but it is out of use for now.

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

For example, if `000001_initial.up.sql` was applied while it only contained comments, adding `CREATE TABLE` to that same file later will not create the table: Lite has already recorded version 1 for that addon. Add the table in `000002_*.up.sql`, regenerate the embedded migrations, and run `make migrate-up` again. Do not reset the addon's migration history to replay an edited version.

For an addon:

1. Declare `"postgresql"` in `database_providers` in `manifest.json`.
2. Set `"install": true` in `manifest.json` to include the module's PostgreSQL migrations in Lite. Keep `"active"` as the separate runtime choice; a module with PostgreSQL migrations can be inactive and installed.
3. Create a numbered `.up.sql` and `.down.sql` pair in the module directory.
4. Regenerate the embedded code and registry from the repository root:

   ```powershell
   go generate ./internal/modules/backend
   ```

   `create-module` runs this step when creating the scaffold. If you add migrations later, run it again.

5. Review `addons/<name>/database/postgresql/migrations/migrations_gen.go` and `internal/modules/migrations/migrations_gen.go`; these files are generated and must not be edited manually.
6. Apply the migrations to the target database:

   ```powershell
   make migrate-up
   ```

The generated registry includes backend addons that declare PostgreSQL, set `install: true`, and have `.up.sql` migrations. The runner orders them by `depends`. Web addons and addons without PostgreSQL are excluded. Installing a migration-bearing addon requires its migration-bearing dependencies to be installed first.

## Module creation through the CLI

```text
go run ./cmd/goep create-module reports
    └─ creates addons/reports/ and its manifest.json
    └─ runs go generate ./internal/modules/backend
       └─ regenerates factories, assets, and the migration registry
```

When PostgreSQL is selected, the scaffold contains an example initial up/down migration and sets `install: true`; otherwise it sets `install: false`. The `schema` command is separate and is not run by `create-module`.

The `install` field controls inclusion in the generated Lite migration registry. It does not store per-database migration state and setting it to `false` does not roll back or drop tables. See [the registry guide](generate-module-registry.md#which-generated-files-change) for the generated-file map and developer verification checklist.

## Apply migrations and recover from a problem

`make migrate-up` applies only addon migrations in dependency order (Lite). Each addon maintains its own version table: `tb_<module>_schema_migrations`. Managed migrations are intentionally not exposed by the Makefile and must not be run until this policy changes.

`make migrate-down`, the migration CLI's `down` command, and the exported Go `Down` methods are intentionally blocked. Lite addons share one PostgreSQL database, and the old `down lite` behavior walked every registered addon in reverse dependency order and rolled back one applied migration for each owner. It did not target only the addon changed in the latest release. For example, a rollback intended for Billing could also undo the latest migration from Catalog and Identity. This may remove data or schema objects those modules still need, while the running API code remains unchanged.

Trying `go run ./cmd/migration/main.go down lite` now exits with a safety error before connecting to PostgreSQL. Calling `migrations.Down` or `migrations.DownManaged` from Go also returns that error without changing the database. The Makefile target prints the same warning and fails. Prefer a new forward migration that corrects the problem.

If recovery requires restoring a backup over the same database, use this order:

1. Pause the application and every background process that can write to the database.
2. Wait for in-flight writes to finish.
3. While writers remain paused, take the recovery backup you intend to use.
4. Keep writers paused while restoring and validating the database.
5. Resume the application and background processes after validation succeeds.

Writes made after the backup snapshot are absent from a restore of that snapshot. Pausing only immediately before restoring an older backup does not preserve writes made since that older snapshot. If you resume the app after taking the backup and later restore it, those intervening writes will be lost.

For staging rehearsals, restoring a production backup into the separate staging database does not roll back production writes. Pause the staging application and its background jobs while replacing the staging database and validating the restored copy. Production can continue serving traffic as the source database, subject to the backup procedure in use.

A future targeted rollback could select one addon or a specific migration version—for example, undo only Billing's latest migration instead of stepping every addon back. The current CLI does not support that selection. Even a targeted `down` can delete data, so it should remain a reviewed, manual recovery tool rather than the normal production deployment strategy.

Before production changes, keep a recoverable backup and rehearse the Lite migrations against a restored copy. A backup is a recovery point, not an automatic undo: if recovery requires restoring it over the live database, plan for writes since the snapshot and pause writers as described above.

## CI and development migrations

The workflows are split by purpose: `checks.yml` is reusable and runs Go tests, compiles the production API, and applies Lite migrations to an empty PostgreSQL 17 service. Pull requests call it directly; `dev.yml`, `staging.yml`, and `prod.yml` call it before their environment-specific steps. The branch workflows build the Docker image immediately after checks and before migration rehearsals or changes to a hosted database. The image is not pushed to a registry; the runner discards it after validating the Dockerfile.

When configured to deploy from this GitHub repository, Railway, Dockploy, or another provider can use the repository's `Dockerfile` as its default image build recipe. The Actions image build is only an early validation; the provider's GitHub integration handles its own build and deployment. The pipeline does not send an image to the provider or deploy it.

On a push to `dev`, Lite migrations run only when `PG_DB_URI` exists in the GitHub `dev` environment; otherwise they are skipped. A push to `staging` waits at the protected GitHub `staging` environment; use that pause to manually back up prod in Dockploy and restore it into staging, then approve the job. Staging uses its environment secret `PG_DB_URI`, rehearses Lite against a temporary copy of staging, and applies the migrations to the real staging database if rehearsal passes. A push to `prod` waits at the protected GitHub `prod` environment; take a fresh manual prod backup before approving. It then rehearses Lite against a temporary copy of prod and applies migrations to the real database if rehearsal passes. Each environment uses its own `PG_DB_URI`; it is optional only in `dev`. The workflow dumps for rehearsal are temporary on the GitHub runner and deleted after each job; they do not replace recoverable backups configured in Dockploy. Pull requests and manual checks do not alter environment databases. To migrate a local database, set `PG_DB_URI` in `.env` and run `make migrate-up`.

The API does not apply migrations at startup. In development and production, explicitly run the migration command against the appropriate database.

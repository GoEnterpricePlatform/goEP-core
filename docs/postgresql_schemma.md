# PostgreSQL schema

The Lite schema is owned by its addons:

- `addons/<module>/database/postgresql/schema.sql` contains that addon's tables.

The module lifecycle table belongs to the Managed flavor. Its canonical DDL is
the versioned migration under `internal/modules/backend/managed/migrations/`;
`make schema` assembles the `.up.sql` migrations into the reference artifact
`managed_schema.sql`.

Run `make schema` (or `go run ./cmd/goep schema`) from the repository root to
regenerate the Lite `schema.sql` bundle here. The bundle is a reference and
development reset artifact; the application no longer applies it at startup.

`dev_reset.sql` is generated as an optional destructive reset for a disposable
development database; it is not run by the application. Production and local
database changes use versioned migrations in each owner's migration directory
(`addons/<module>/database/postgresql/migrations/` for addons and
`internal/modules/backend/managed/migrations/` for lifecycle). Add a new numbered `.up.sql` and
matching `.down.sql` for every schema change; do not edit migrations that have
already shipped. Each owner has its own version table
(`schema_migrations_<owner>`).

`goep generate-module-registry` generates each addon migration embed and the
central migration registry from addon manifests and migration directories for
backend addons that declare PostgreSQL support. Run
`go generate ./internal/modules/backend` after adding a module migration; the
runner then applies the generated registry in `depends` order.

Run `make migrate-up` on a new database and before deploying a new application
version. It applies only the Lite addon migrations, matching the API's
`FlavorLite`. `make migrate-down` is blocked; use forward migrations or the documented backup recovery procedure. Managed
migrations are not to be used until further notice. The migration CLI and Go
runner also reject `down`; see the [migration recovery guide](postgresql-migrations.md#apply-migrations-and-recover-from-a-problem).

## Schema design reminders

- Decide which tables need `created_at` and `updated_at`.
- Choose deletion behavior deliberately: hard delete, soft delete with
  `deleted_at`, or explicit transactional cleanup.

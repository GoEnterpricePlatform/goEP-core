# Repository instructions

## PostgreSQL migration policy

- Until the user explicitly changes this policy, use only the Lite migration set.
- Do not run `go run ./cmd/migration/main.go up managed` or `down managed`, and do not configure Managed migrations in Makefile targets, CI/CD workflows, or deployment steps.
- `make migrate-up` and CI checks must use the Lite flavor. Dev migrations are optional and must be skipped when `PG_DB_URI` is not configured in the GitHub `dev` environment.
- See `docs/postgresql-migrations.md` for the user-facing explanation and workflow behavior.

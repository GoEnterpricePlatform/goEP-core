# Repository instructions

## Preserve existing functionality

- Do not remove, disable, or simplify an existing user-facing capability, CLI option, scaffold output, or generated registry behavior unless the user explicitly asks for that change. If a requested change seems to require removing a capability, preserve it where possible; otherwise ask before removing it.
- Treat the historical removal in commit `9496ba4` as a regression example: it removed the English/Spanish name and description prompts and the generated per-module `i18n/` catalogs from `internal/cli/module.go`. Preserve those module creation features when changing the CLI, alongside later additions such as module activation, installation, and deletion workflows.
- When updating a feature, carry forward adjacent behavior and compatibility unless the user explicitly requests a breaking change.

## PostgreSQL migration policy

- Until the user explicitly changes this policy, use only the Lite migration set.
- Do not run `go run ./cmd/migration/main.go up managed` or `down managed`, and do not configure Managed migrations in Makefile targets, CI/CD workflows, or deployment steps.
- `make migrate-up` and CI checks must use the Lite flavor. Dev migrations are optional and must be skipped when `PG_DB_URI` is not configured in the GitHub `dev` environment.
- See `docs/postgresql-migrations.md` for the user-facing explanation and workflow behavior.

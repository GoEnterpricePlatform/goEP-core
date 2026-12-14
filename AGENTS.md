# Repository instructions

## Preserve existing functionality

- Do not remove, disable, or simplify an existing user-facing capability, CLI option, scaffold output, or generated registry behavior unless the user explicitly asks for that change. If a requested change seems to require removing a capability, preserve it where possible; otherwise ask before removing it.
- Treat the historical removal in commit `9496ba4` as a regression example: it removed the English/Spanish name and description prompts and the generated per-module `i18n/` catalogs from `internal/cli/module.go`. Preserve those module creation features when changing the CLI, alongside later additions such as module activation, installation, and deletion workflows.
- When updating a feature, carry forward adjacent behavior and compatibility unless the user explicitly requests a breaking change.

## Handler and service boundaries

- Keep HTTP handlers as adapters: perform authentication and permission checks, decode the HTTP request, call a service/use-case method, and map its result or error to the HTTP response.
- Do not orchestrate multiple services/repositories, join records, calculate business summaries, validate domain relationships, or implement business rules in handlers. Put that work in a service/use-case method with a name that describes the operation, such as `ListRolesWithPermissions`.
- When an endpoint needs data from multiple services, expose one operation on the application service and have the handler call that operation instead of coordinating each service itself.
- Place service operations with the domain that owns the behavior: role creation, updates, deletion, listing, and permission assignment belong under `identity/roles`; user listing, status changes, and role assignment belong under `identity/users`, even when the user operation enriches results from the roles repository. Cross-domain general summaries belong under `identity/admin`.
- Prefer direct repository access from a service when its operation needs data from another domain. Service-to-service calls are valid when they represent a real use-case dependency, but should not be used only to reach a repository operation.
- Keep the general summary operation on the existing `AdminSrv` port and admin service; do not introduce a parallel `ManagementSrv` for it.
- Keep HTTP handlers in the owning Identity domain: user endpoints in `identity/users/handler`, role endpoints in `identity/roles/handler`, and only cross-domain summary endpoints in `identity/admin/handler`.
- Define HTTP request and response DTOs in `identity/core`; do not declare endpoint request/response structs inside handler files.
- The CLI module scaffold must create a `core/` package for module-level request/response DTOs.

## PostgreSQL migration policy

- Until the user explicitly changes this policy, use only the Lite migration set.
- Do not run `go run ./cmd/migration/main.go up managed` or `down managed`, and do not configure Managed migrations in Makefile targets, CI/CD workflows, or deployment steps.
- `make migrate-up` and CI checks must use the Lite flavor. Dev migrations are optional and must be skipped when `PG_DB_URI` is not configured in the GitHub `dev` environment.
- See `docs/postgresql-migrations.md` for the user-facing explanation and workflow behavior.

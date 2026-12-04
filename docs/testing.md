# Testing

Run tests from the repository root. The `make test` target runs tests for the core addons, command-line applications, and internal packages; it leaves out `community-addons`:

```powershell
make test
```

To see the complete output for a package while investigating a failure, run it directly with verbose output:

```powershell
go test -v ./addons/identity/auth/handler
```

## Shared generated mocks

Generated GoMock implementations live in the repository-level `mocks/` directory, grouped by module (for example, `mocks/identity/`). Keep them outside `addons/<module>/` so they remain shared test support code rather than part of an addon's package tree. This keeps generated mocks out of module-scoped test and coverage runs such as `go test ./addons/...`, and lets tests across packages reuse them.

Do not write tests for the generated mock itself. Use the mock in tests for real code, such as a handler or service: configure the mock's expected calls, run the handler or service, and check the result. The mock only replaces a dependency during that test; it is not addon functionality.

Keep generated mocks under the top-level `mocks/` directory, outside `addons/`. That way, commands such as `go test -cover ./addons/...` measure addon packages without including generated mocks in each addon's package tree. A command that measures every repository package may still show a separate coverage result for a mocks package; that number describes generated test helpers, not how much addon functionality is tested.

The repository declares `go.uber.org/mock/mockgen` as a Go tool in `go.mod`, so run it from the repository root without installing a separate binary. For example, to generate a mock for the identity authentication service interface:

```powershell
go tool mockgen -destination mocks/identity/mock_identity_auth_service.go -package identity github.com/GoEnterpricePlatform/goEP-core/addons/identity/auth/port AuthSrv
```

The command reads the `AuthSrv` interface from the specified Go package and writes the generated source to the destination. For another interface, change the destination, package name, import path, and interface name. Keep generated files checked in sync with their source interface by rerunning the corresponding command when that interface changes.

In a test, import the generated package and use GoMock expectations to control the dependency. For example, import `github.com/GoEnterpricePlatform/goEP-core/mocks/identity` (commonly with the alias `identitymocks`) and construct `identitymocks.NewMockAuthSrv(ctrl)`.

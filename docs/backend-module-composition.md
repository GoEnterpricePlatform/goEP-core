# Backend Module Composition

## Verified map

| Module | Consumes | Provides |
|---|---|---|
| Identity | `AppEnvs`, `AppClients`, MongoDB, and the API v1 mux. Uses email and storage clients when configured. | Authentication, user, admin, token, cookie, and role services; authentication middleware. |
| Posts | `AppEnvs`, `AppClients`, MongoDB, API v1, and the `middlewares/port.Authenticator` contract. | `posts/port.PostSrv`. |
| Billing | `AppEnvs`, `AppClients`, MongoDB, API v1, and `middlewares/port.Authenticator`. Uses `AppDataPath` for its key store. | Payment provider and encryption services from its constructor; no other module consumes them in the current bootstrap. |
| Catalog | `AppEnvs`, `AppClients`, MongoDB, API v1, and `middlewares/port.Authenticator`. Uses MinIO/Paddle when configured. | Variation and plan services from its constructor; no other module consumes them in the current bootstrap. |
| AI | `AppEnvs`, `AppClients`, API v1, and `posts/port.PostSrv`. Uses the OpenAI client when configured. | `ai-tool-calling/port.ToolCallingSrv`. |
| Web App | Identity token, authentication, cookie, admin, and role services; AI Tool Calling and Posts when available. | Registers web routes on the existing muxes. |

`AppClients` groups the optional Resend/Gmail, MongoDB, MinIO, OpenAI, and Paddle clients. `InitializeServices` prepares the database and MinIO bucket according to configuration. Each module receives the typed context it needs, although some configurations include shared fields that a module does not use.

## Order and contracts

The order is calculated from `depends`: Identity starts before Posts, Billing, and Catalog; Posts starts before AI. Identity provides the `middlewares/port.Authenticator` contract, and Posts provides `posts/port.PostSrv`. Adapters continue to populate typed `ModuleDeps` within each package. The shared registry looks up services through their Go interfaces, while constructors retain their concrete types.

`internal/modules/backend.Initialize` selects the flavor from `Config.Flavor` (an empty value means `FlavorLite`). Lite discovers manifests, checks compiled adapters, resolves dependencies, and loads compatible backend addons in order. It does not create `goep_core_modules` or check installation state. `FlavorManaged` retains the composition with persisted lifecycle state for future use. Flavor-specific logic lives under `internal/modules/backend/lite/` and `internal/modules/backend/managed/`; dispatch and shared composition remain in the `backend` package. Each backend module implements `RegisterBackendModule` to bind its typed constructor and declare the contracts it requires or provides. Each web module implements `RegisterWebModule` and initializes after backend services are available. Adapters receive `BackendRuntime` or `WebRuntime`; modules use `RequireService[T]` and `ProvideService[T]` for their contracts. The generator imports manifest-backed packages so the executable links them statically. Adding a module does not require editing `composition.go` or `factories.go`.

The `cmd/api/server/v1` package owns global resources, `/ping`, `/api/v1/`, `/v1/`, and global middleware. It calls `internal/modules/backend.Initialize` once with `FlavorLite`, which creates backend modules, publishes their contracts, and then initializes registered web modules. In Lite, all selected backend modules register routes on the public mux. In Managed, routes for disabled modules are registered on an isolated mux, while their backend services are still constructed so web modules can consume their contracts.

## References inspected

- `cmd/api/server/v1/v1.go`
- `internal/config/app_clients.go`
- `addons/identity/config/module_config.go`
- `addons/posts/config/module_config.go`
- `addons/billing/config/module_config.go`
- `addons/catalog/config/module_config.go`
- `addons/ai-tool-calling/config/module_config.go`
- `addons/identity/config/backend_module.go`
- `addons/posts/config/backend_module.go`
- `addons/billing/config/backend_module.go`
- `addons/catalog/config/backend_module.go`
- `addons/ai-tool-calling/config/backend_module.go`
- Ports and handlers that consume authentication and Posts.

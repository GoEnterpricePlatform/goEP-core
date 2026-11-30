package config

import (
	adminPort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/admin/port"
	authPort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/auth/port"
	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/initializer/permissions"
	permissionPort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/port"
	rolePort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/roles/port"
	tokenPort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/tokens/port"
	userPort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/users/port"
	"github.com/GoEnterpricePlatform/goEP-core/internal/modules"
	cookiePort "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/api/handler/cookie/port"
	middlewarePort "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/api/middlewares/port"
)

// RegisterBackendModule connects Identity's typed constructor to the generic
// backend lifecycle and publishes its authentication and permission contracts.
func RegisterBackendModule(registry *modules.Registry) error {
	if err := modules.RegisterPermissionInitializer(registry, "identity", permissions.Register); err != nil {
		return err
	}
	if err := modules.RegisterFactory(registry, modules.Factory[ModuleConfig, *Module]{
		Name: "identity",
		New:  NewIdentityModule,
	}); err != nil {
		return err
	}
	return modules.RegisterBackendInitializer(registry, "identity", func(runtime modules.BackendRuntime) (any, error) {
		module, err := NewIdentityModule(ModuleConfig{
			AppEnvs:    runtime.AppEnvs,
			AppClients: runtime.AppClients,
			APIv1:      runtime.APIv1,
			DB:         runtime.DB,
			PGConn:     runtime.PGConn,
		})
		if err != nil {
			return nil, err
		}
		if err := modules.ProvideService[middlewarePort.Authenticator](runtime.Services, module.AuthApiMdw); err != nil {
			return nil, err
		}
		if err := modules.ProvideService[authPort.AuthSrv](runtime.Services, module.AuthSrv); err != nil {
			return nil, err
		}
		if err := modules.ProvideService[adminPort.AdminSrv](runtime.Services, module.AdminSrv); err != nil {
			return nil, err
		}
		if err := modules.ProvideService[tokenPort.TokenSrv](runtime.Services, module.TokenSrv); err != nil {
			return nil, err
		}
		if err := modules.ProvideService[cookiePort.CookieSrv](runtime.Services, module.CookieSrv); err != nil {
			return nil, err
		}
		if err := modules.ProvideService[rolePort.RoleSrv](runtime.Services, module.RoleSrv); err != nil {
			return nil, err
		}
		if err := modules.ProvideService[userPort.UserSrv](runtime.Services, module.UserSrv); err != nil {
			return nil, err
		}
		if err := modules.ProvideService[permissionPort.PermissionSrv](runtime.Services, module.PermissionSrv); err != nil {
			return nil, err
		}
		return module, nil
	})
}

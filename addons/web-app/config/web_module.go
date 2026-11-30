package config

import (
	adminPort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/admin/port"
	authPort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/auth/port"
	permissionPort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/port"
	rolePort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/roles/port"
	tokenPort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/tokens/port"
	userPort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/users/port"
	"github.com/GoEnterpricePlatform/goEP-core/internal/modules"
	cookiePort "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/api/handler/cookie/port"
)

// RegisterWebModule connects Web App to the modular web bootstrap.
func RegisterWebModule(registry *modules.Registry) error {
	return modules.RegisterWebInitializer(registry, "web-app", initializeWebApp)
}

func initializeWebApp(runtime modules.WebRuntime) error {
	tokenSrv, err := modules.RequireService[tokenPort.TokenSrv](runtime.Services)
	if err != nil {
		return err
	}
	authSrv, err := modules.RequireService[authPort.AuthSrv](runtime.Services)
	if err != nil {
		return err
	}
	cookieSrv, err := modules.RequireService[cookiePort.CookieSrv](runtime.Services)
	if err != nil {
		return err
	}
	adminSrv, err := modules.RequireService[adminPort.AdminSrv](runtime.Services)
	if err != nil {
		return err
	}
	rolesSrv, err := modules.RequireService[rolePort.RoleSrv](runtime.Services)
	if err != nil {
		return err
	}
	permissionsSrv, err := modules.RequireService[permissionPort.PermissionSrv](runtime.Services)
	if err != nil {
		return err
	}
	usersSrv, err := modules.RequireService[userPort.UserSrv](runtime.Services)
	if err != nil {
		return err
	}

	NewWebAppModule(ModuleConfig{
		AppEnvs:    runtime.AppEnvs,
		Mux:        runtime.Mux,
		TemplateV1: runtime.TemplateV1,
		Deps: ModuleDeps{
			TokenSrv:      tokenSrv,
			AuthSrv:       authSrv,
			CookieSrv:     cookieSrv,
			AdminSrv:      adminSrv,
			RolesSrv:      rolesSrv,
			PermissionSrv: permissionsSrv,
			UsersSrv:      usersSrv,
		},
		AvailableModules: runtime.AvailableModules,
	})
	return nil
}

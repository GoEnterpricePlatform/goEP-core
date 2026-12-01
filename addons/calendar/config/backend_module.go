package config

import (
	"github.com/GoEnterpricePlatform/goEP-core/addons/calendar/initializer/permissions"
	authPort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/auth/port"
	rolePort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/roles/port"
	tokenPort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/tokens/port"
	"github.com/GoEnterpricePlatform/goEP-core/internal/modules"
	cookiePort "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/api/handler/cookie/port"
	middlewareServiceTmpl "github.com/GoEnterpricePlatform/goEP-core/internal/shared/front/api/middlewares"
)

func RegisterBackendModule(registry *modules.Registry) error {
	if err := modules.RegisterFactory(registry, modules.Factory[ModuleConfig, *Module]{
		Name: "calendar",
		New:  NewCalendarModule,
	}); err != nil {
		return err
	}
	if err := modules.RegisterPermissionInitializer(registry, "calendar", permissions.Register); err != nil {
		return err
	}

	return modules.RegisterBackendInitializer(registry, "calendar", func(runtime modules.BackendRuntime) (any, error) {
		tokenSrv, err := modules.RequireService[tokenPort.TokenSrv](runtime.Services)
		if err != nil {
			return nil, err
		}
		authSrv, err := modules.RequireService[authPort.AuthSrv](runtime.Services)
		if err != nil {
			return nil, err
		}
		cookieSrv, err := modules.RequireService[cookiePort.CookieSrv](runtime.Services)
		if err != nil {
			return nil, err
		}
		rolesSrv, err := modules.RequireService[rolePort.RoleSrv](runtime.Services)
		if err != nil {
			return nil, err
		}
		return NewCalendarModule(ModuleConfig{
			AppEnvs:    runtime.AppEnvs,
			AppClients: runtime.AppClients,
			APIv1:      runtime.APIv1,
			TemplateV1: runtime.TemplateV1,
			MdwSrvTmpl: middlewareServiceTmpl.NewMdwSrvTmpl(tokenSrv, authSrv, cookieSrv),
			Roles:      rolesSrv,
		})
	})
}

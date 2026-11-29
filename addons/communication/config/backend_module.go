package config

import (
	"github.com/GoEnterpricePlatform/goEP-core/addons/communication/initializer/permissions"
	authPort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/auth/port"
	tokenPort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/tokens/port"
	"github.com/GoEnterpricePlatform/goEP-core/internal/modules"
	cookiePort "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/api/handler/cookie/port"
	middlewareServiceTmpl "github.com/GoEnterpricePlatform/goEP-core/internal/shared/front/api/middlewares"
)

func RegisterBackendModule(registry *modules.Registry) error {
	if err := modules.RegisterFactory(registry, modules.Factory[ModuleConfig, *Module]{
		Name: "communication",
		New:  NewCommunicationModule,
	}); err != nil {
		return err
	}
	if err := modules.RegisterPermissionInitializer(registry, "communication", permissions.Register); err != nil {
		return err
	}

	return modules.RegisterBackendInitializer(registry, "communication", func(runtime modules.BackendRuntime) (any, error) {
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
		return NewCommunicationModule(ModuleConfig{
			AppEnvs:    runtime.AppEnvs,
			AppClients: runtime.AppClients,
			APIv1:      runtime.APIv1,
			TemplateV1: runtime.TemplateV1,
			DB:         runtime.DB,
			PGConn:     runtime.PGConn,
			MdwSrvTmpl: middlewareServiceTmpl.NewMdwSrvTmpl(tokenSrv, authSrv, cookieSrv),
		})
	})
}

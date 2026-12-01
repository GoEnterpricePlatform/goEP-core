package config

import (
	"fmt"
	"net/http"

	"github.com/GoEnterpricePlatform/goEP-core/addons/calendar/repository/postgresql"
	calendarService "github.com/GoEnterpricePlatform/goEP-core/addons/calendar/service"
	uiHandler "github.com/GoEnterpricePlatform/goEP-core/addons/calendar/ui/handler"
	rolePort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/roles/port"
	appConfig "github.com/GoEnterpricePlatform/goEP-core/internal/config"
	frontMiddleware "github.com/GoEnterpricePlatform/goEP-core/internal/shared/front/api/middlewares"
)

type ModuleConfig struct {
	AppEnvs    *appConfig.AppEnvs
	AppClients *appConfig.AppClients
	APIv1      *http.ServeMux
	TemplateV1 *http.ServeMux
	MdwSrvTmpl *frontMiddleware.MdwSrvTmpl
	Roles      rolePort.RoleSrv
}

type Module struct {
	UI *uiHandler.Handler
}

func NewCalendarModule(cfg ModuleConfig) (*Module, error) {
	if cfg.AppEnvs == nil || cfg.AppEnvs.DBProvider != appConfig.DBPostgresql {
		return nil, fmt.Errorf("calendar requires PostgreSQL")
	}
	if cfg.AppClients == nil || cfg.AppClients.PGConn == nil || cfg.AppClients.PGConn.Pool == nil {
		return nil, fmt.Errorf("calendar requires a PostgreSQL pool")
	}
	repo := postgresql.New(cfg.AppClients.PGConn.Pool)
	service := calendarService.New(repo)
	eventService := calendarService.NewEventService(repo)
	ui := uiHandler.NewHandler(service, eventService, cfg.Roles, cfg.MdwSrvTmpl)
	ui.RegisterRoutes(cfg.TemplateV1)
	return &Module{UI: ui}, nil
}

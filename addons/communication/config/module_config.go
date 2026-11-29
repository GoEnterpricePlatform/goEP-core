package config

import (
	"net/http"

	uiHandler "github.com/GoEnterpricePlatform/goEP-core/addons/communication/ui/handler"
	appConfig "github.com/GoEnterpricePlatform/goEP-core/internal/config"
	frontMiddleware "github.com/GoEnterpricePlatform/goEP-core/internal/shared/front/api/middlewares"
	"github.com/jackc/pgx/v5"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type ModuleConfig struct {
	AppEnvs    *appConfig.AppEnvs
	AppClients *appConfig.AppClients
	APIv1      *http.ServeMux
	TemplateV1 *http.ServeMux
	DB         *mongo.Database
	PGConn     *pgx.Conn
	MdwSrvTmpl *frontMiddleware.MdwSrvTmpl
}

type Module struct {
	UI *uiHandler.Handler
}

func NewCommunicationModule(cfg ModuleConfig) (*Module, error) {
	ui := uiHandler.NewHandler(cfg.MdwSrvTmpl)
	ui.RegisterRoutes(cfg.TemplateV1)
	return &Module{UI: ui}, nil
}

package handler

import (
	"net/http"

	adminPort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/admin/port"
	"github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/api/middlewares"
)

type Handler struct {
	AdminSrv   adminPort.AdminSrv
	AuthApiMdw *middlewares.AuthMiddleware
}

func NewHandler(adminSrv adminPort.AdminSrv, authApiMdw *middlewares.AuthMiddleware) *Handler {
	return &Handler{
		AdminSrv:   adminSrv,
		AuthApiMdw: authApiMdw,
	}
}

func (h *Handler) RegisterRoutes(server *http.ServeMux) {
	server.Handle("GET /identity/general", h.AuthApiMdw.AccessTokenMdw(h.General))
}

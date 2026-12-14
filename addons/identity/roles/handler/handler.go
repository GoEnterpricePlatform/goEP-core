package handler

import (
	"net/http"

	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/roles/port"
	"github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/api/middlewares"
)

type Handler struct {
	RoleSrv    port.RoleSrv
	AuthApiMdw *middlewares.AuthMiddleware
}

func NewHandler(roleSrv port.RoleSrv, authApiMdw *middlewares.AuthMiddleware) *Handler {
	return &Handler{RoleSrv: roleSrv, AuthApiMdw: authApiMdw}
}

func (h *Handler) RegisterRoutes(server *http.ServeMux) {
	server.Handle("GET /identity/roles", h.AuthApiMdw.AccessTokenMdw(h.ListRoles))
	server.Handle("POST /identity/roles", h.AuthApiMdw.AccessTokenMdw(h.CreateRole))
	server.Handle("PUT /identity/roles/{roleID}", h.AuthApiMdw.AccessTokenMdw(h.UpdateRole))
	server.Handle("DELETE /identity/roles/{roleID}", h.AuthApiMdw.AccessTokenMdw(h.DeleteRole))
	server.Handle("PUT /identity/roles/{roleID}/permissions", h.AuthApiMdw.AccessTokenMdw(h.SetRolePermissions))
}

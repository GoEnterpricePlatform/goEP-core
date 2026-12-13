package handler

import (
	"net/http"

	permissionPort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/port"
	rolePort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/roles/port"
	userPort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/users/port"
	"github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/api/middlewares"
)

type Handler struct {
	UserSrv       userPort.UserSrv
	RoleSrv       rolePort.RoleSrv
	PermissionSrv permissionPort.PermissionSrv
	AuthApiMdw    *middlewares.AuthMiddleware
}

func NewHandler(
	userSrv userPort.UserSrv,
	roleSrv rolePort.RoleSrv,
	permissionSrv permissionPort.PermissionSrv,
	authApiMdw *middlewares.AuthMiddleware,
) *Handler {
	return &Handler{
		UserSrv:       userSrv,
		RoleSrv:       roleSrv,
		PermissionSrv: permissionSrv,
		AuthApiMdw:    authApiMdw,
	}
}

func (h *Handler) RegisterRoutes(server *http.ServeMux) {
	server.Handle("GET /identity/general", h.AuthApiMdw.AccessTokenMdw(h.General))
	server.Handle("GET /identity/users", h.AuthApiMdw.AccessTokenMdw(h.ListUsers))
	server.Handle("PATCH /identity/users/{userID}/status", h.AuthApiMdw.AccessTokenMdw(h.SetUserActive))
	server.Handle("PUT /identity/users/{userID}/roles", h.AuthApiMdw.AccessTokenMdw(h.SetUserRoles))
}

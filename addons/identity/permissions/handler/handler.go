package handler

import (
	"net/http"

	identityCore "github.com/GoEnterpricePlatform/goEP-core/addons/identity/core"
	permissionDomain "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/domain"
	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/port"
	"github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/api/core"
	"github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/api/middlewares"
)

type Handler struct {
	PermissionSrv port.PermissionSrv
	AuthApiMdw    *middlewares.AuthMiddleware
}

func NewHandler(server *http.ServeMux, permissionSrv port.PermissionSrv, authApiMdw *middlewares.AuthMiddleware) *Handler {
	h := &Handler{PermissionSrv: permissionSrv, AuthApiMdw: authApiMdw}
	server.Handle("GET /identity/permissions", authApiMdw.AccessTokenMdw(h.ListPermissions))
	return h
}

func (h *Handler) ListPermissions(w http.ResponseWriter, r *http.Request) {
	if _, ok := identityCore.RequirePermission(w, r, string(permissionDomain.PIdentityViewRolesPermissions)); !ok {
		return
	}
	permissions, err := h.PermissionSrv.GetAll(r.Context())
	if err != nil {
		core.RespondError(w, err)
		return
	}
	items := make([]identityCore.PermissionResponse, 0, len(permissions))
	for _, permission := range permissions {
		if permission != nil {
			items = append(items, identityCore.PermissionResponse{ID: permission.ID, Name: permission.Name, Type: string(permission.Type)})
		}
	}
	identityCore.RespondJSON(w, http.StatusOK, identityCore.ListPermissionsResponse{Permissions: items})
}

package handler

import (
	"net/http"

	sharedCore "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/api/core"
	permissionDomain "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/domain"
	userPort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/users/port"
)

func (h *Handler) General(w http.ResponseWriter, r *http.Request) {
	claims, ok := accessClaims(r)
	if !ok || !hasPermission(claims, string(permissionDomain.PIdentityViewGeneral)) {
		respondForbidden(w)
		return
	}

	_, totalUsers, err := h.UserSrv.List(r.Context(), userPort.UserFilter{Limit: 1})
	if err != nil {
		sharedCore.RespondError(w, err)
		return
	}
	active := true
	_, activeUsers, err := h.UserSrv.List(r.Context(), userPort.UserFilter{Active: &active, Limit: 1})
	if err != nil {
		sharedCore.RespondError(w, err)
		return
	}
	roles, err := h.RoleSrv.GetAll(r.Context())
	if err != nil {
		sharedCore.RespondError(w, err)
		return
	}
	permissions, err := h.PermissionSrv.GetAll(r.Context())
	if err != nil {
		sharedCore.RespondError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, map[string]any{
		"total_users":       totalUsers,
		"active_users":      activeUsers,
		"inactive_users":    totalUsers - activeUsers,
		"role_count":        len(roles),
		"permission_count":  len(permissions),
		"can_view_users":    hasPermission(claims, string(permissionDomain.PIdentityViewUsers)),
		"can_view_roles":    hasPermission(claims, string(permissionDomain.PIdentityViewRolesPermissions)),
		"can_view_settings": hasPermission(claims, string(permissionDomain.PIdentityViewSettings)),
	})
}

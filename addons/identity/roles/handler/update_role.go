package handler

import (
	"encoding/json"
	"net/http"

	identityCore "github.com/GoEnterpricePlatform/goEP-core/addons/identity/core"
	permissionDomain "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/domain"
	sharedCore "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/api/core"
	sharedDomain "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/domain"
)

func (h *Handler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	if _, ok := identityCore.RequirePermission(w, r, string(permissionDomain.PRoleUpdate)); !ok {
		return
	}
	var body identityCore.UpdateRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		sharedCore.RespondError(w, sharedDomain.NewAppError(sharedDomain.ErrCodeInvalidParams, "invalid request"))
		return
	}
	role, err := h.RoleSrv.UpdateName(r.Context(), r.PathValue("roleID"), body.Name)
	if err != nil {
		sharedCore.RespondError(w, err)
		return
	}
	permissions := make([]identityCore.PermissionResponse, 0, len(role.Permissions))
	for _, permission := range role.Permissions {
		if permission != nil {
			permissions = append(permissions, identityCore.PermissionResponse{ID: permission.ID, Name: permission.Name, Type: string(permission.Type)})
		}
	}
	identityCore.RespondJSON(w, http.StatusOK, identityCore.RoleResponse{ID: role.ID, Name: role.Name, Permissions: permissions})
}

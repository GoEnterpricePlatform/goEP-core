package handler

import (
	"encoding/json"
	"net/http"

	identityCore "github.com/GoEnterpricePlatform/goEP-core/addons/identity/core"
	permissionDomain "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/domain"
	roleDomain "github.com/GoEnterpricePlatform/goEP-core/addons/identity/roles/domain"
	sharedCore "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/api/core"
	sharedDomain "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/domain"
)

func (h *Handler) CreateRole(w http.ResponseWriter, r *http.Request) {
	if _, ok := identityCore.RequirePermission(w, r, string(permissionDomain.PRoleCreate)); !ok {
		return
	}
	var body identityCore.CreateRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		sharedCore.RespondError(w, sharedDomain.NewAppError(sharedDomain.ErrCodeInvalidParams, "invalid request"))
		return
	}
	role := roleDomain.NewRole(body.Name)
	if err := h.RoleSrv.Create(r.Context(), role); err != nil {
		sharedCore.RespondError(w, err)
		return
	}
	identityCore.RespondJSON(w, http.StatusCreated, identityCore.RoleResponse{ID: role.ID, Name: role.Name, Permissions: []identityCore.PermissionResponse{}})
}

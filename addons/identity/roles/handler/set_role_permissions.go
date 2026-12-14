package handler

import (
	"encoding/json"
	"net/http"

	identityCore "github.com/GoEnterpricePlatform/goEP-core/addons/identity/core"
	permissionDomain "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/domain"
	sharedCore "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/api/core"
	sharedDomain "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/domain"
)

func (h *Handler) SetRolePermissions(w http.ResponseWriter, r *http.Request) {
	if _, ok := identityCore.RequirePermission(w, r, string(permissionDomain.PRoleAssignPermissions)); !ok {
		return
	}
	var body identityCore.SetRolePermissionsRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.PermissionIDs == nil {
		sharedCore.RespondError(w, sharedDomain.NewAppError(sharedDomain.ErrCodeInvalidParams, "permission_ids is required"))
		return
	}
	permissionIDs, err := h.RoleSrv.SetPermissions(r.Context(), r.PathValue("roleID"), body.PermissionIDs)
	if err != nil {
		sharedCore.RespondError(w, err)
		return
	}
	identityCore.RespondJSON(w, http.StatusOK, identityCore.SetRolePermissionsResponse{PermissionIDs: permissionIDs})
}

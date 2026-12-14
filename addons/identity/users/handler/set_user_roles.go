package handler

import (
	"encoding/json"
	"net/http"

	identityCore "github.com/GoEnterpricePlatform/goEP-core/addons/identity/core"
	permissionDomain "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/domain"
	sharedCore "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/api/core"
	sharedDomain "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/domain"
)

func (h *Handler) SetUserRoles(w http.ResponseWriter, r *http.Request) {
	claims, ok := identityCore.RequirePermission(w, r, string(permissionDomain.PUserAssignRoles))
	if !ok {
		return
	}
	var body identityCore.SetUserRolesRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.RoleIDs == nil {
		sharedCore.RespondError(w, sharedDomain.NewAppError(sharedDomain.ErrCodeInvalidParams, "role_ids is required"))
		return
	}
	roleIDs, err := h.UserSrv.SetRoles(r.Context(), claims.UserID, r.PathValue("userID"), body.RoleIDs)
	if err != nil {
		sharedCore.RespondError(w, err)
		return
	}
	identityCore.RespondJSON(w, http.StatusOK, identityCore.SetUserRolesResponse{RoleIDs: roleIDs})
}

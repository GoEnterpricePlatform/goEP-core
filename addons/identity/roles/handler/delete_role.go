package handler

import (
	"net/http"

	identityCore "github.com/GoEnterpricePlatform/goEP-core/addons/identity/core"
	permissionDomain "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/domain"
	sharedCore "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/api/core"
)

func (h *Handler) DeleteRole(w http.ResponseWriter, r *http.Request) {
	if _, ok := identityCore.RequirePermission(w, r, string(permissionDomain.PRoleDelete)); !ok {
		return
	}
	roleID := r.PathValue("roleID")
	if err := h.RoleSrv.Delete(r.Context(), roleID); err != nil {
		sharedCore.RespondError(w, err)
		return
	}
	identityCore.RespondJSON(w, http.StatusOK, identityCore.DeleteRoleResponse{ID: roleID})
}

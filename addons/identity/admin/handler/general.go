package handler

import (
	"net/http"

	identityCore "github.com/GoEnterpricePlatform/goEP-core/addons/identity/core"
	permissionDomain "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/domain"
	sharedCore "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/api/core"
)

func (h *Handler) General(w http.ResponseWriter, r *http.Request) {
	claims, ok := identityCore.RequirePermission(w, r, string(permissionDomain.PIdentityViewGeneral))
	if !ok {
		return
	}

	summary, err := h.AdminSrv.GetGeneralSummary(r.Context())
	if err != nil {
		sharedCore.RespondError(w, err)
		return
	}

	identityCore.RespondJSON(w, http.StatusOK, identityCore.IdentityGeneralResponse{
		GeneralSummary:  summary,
		CanViewUsers:    identityCore.HasPermission(claims, string(permissionDomain.PIdentityViewUsers)),
		CanViewRoles:    identityCore.HasPermission(claims, string(permissionDomain.PIdentityViewRolesPermissions)),
		CanViewSettings: identityCore.HasPermission(claims, string(permissionDomain.PIdentityViewSettings)),
	})
}

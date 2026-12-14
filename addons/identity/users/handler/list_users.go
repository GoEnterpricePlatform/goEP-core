package handler

import (
	"net/http"
	"strconv"

	identityCore "github.com/GoEnterpricePlatform/goEP-core/addons/identity/core"
	permissionDomain "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/domain"
	sharedCore "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/api/core"
)

func (h *Handler) ListUsers(w http.ResponseWriter, r *http.Request) {
	claims, ok := identityCore.RequirePermission(w, r, string(permissionDomain.PIdentityViewUsers))
	if !ok {
		return
	}
	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil {
		page = 1
	}
	usersPage, err := h.UserSrv.ListUsers(r.Context(), identityCore.UsersQuery{
		Query: r.URL.Query().Get("q"), RoleID: r.URL.Query().Get("role"),
		Status: r.URL.Query().Get("status"), Page: page, CurrentUserID: claims.UserID,
	})
	if err != nil {
		sharedCore.RespondError(w, err)
		return
	}
	identityCore.RespondJSON(w, http.StatusOK, identityCore.ListUsersResponse{
		UsersPage:       usersPage,
		CanChangeActive: identityCore.HasPermission(claims, string(permissionDomain.PUserChangeActive)),
		CanAssignRoles:  identityCore.HasPermission(claims, string(permissionDomain.PUserAssignRoles)),
	})
}

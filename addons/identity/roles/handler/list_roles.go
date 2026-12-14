package handler

import (
	"net/http"

	identityCore "github.com/GoEnterpricePlatform/goEP-core/addons/identity/core"
	permissionDomain "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/domain"
	sharedCore "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/api/core"
)

func (h *Handler) ListRoles(w http.ResponseWriter, r *http.Request) {
	claims, ok := identityCore.RequirePermission(w, r, string(permissionDomain.PIdentityViewRolesPermissions))
	if !ok {
		return
	}
	roles, err := h.RoleSrv.GetAllWithPermissions(r.Context())
	if err != nil {
		sharedCore.RespondError(w, err)
		return
	}
	roleItems := make([]identityCore.RoleResponse, 0, len(roles))
	for _, role := range roles {
		if role == nil {
			continue
		}
		rolePermissions := make([]identityCore.PermissionResponse, 0, len(role.Permissions))
		for _, permission := range role.Permissions {
			if permission != nil {
				rolePermissions = append(rolePermissions, identityCore.PermissionResponse{ID: permission.ID, Name: permission.Name, Type: string(permission.Type)})
			}
		}
		roleItems = append(roleItems, identityCore.RoleResponse{ID: role.ID, Name: role.Name, Permissions: rolePermissions})
	}

	identityCore.RespondJSON(w, http.StatusOK, identityCore.ListRolesResponse{
		Roles:                roleItems,
		CanCreateRole:        identityCore.HasPermission(claims, string(permissionDomain.PRoleCreate)),
		CanUpdateRole:        identityCore.HasPermission(claims, string(permissionDomain.PRoleUpdate)),
		CanDeleteRole:        identityCore.HasPermission(claims, string(permissionDomain.PRoleDelete)),
		CanAssignPermissions: identityCore.HasPermission(claims, string(permissionDomain.PRoleAssignPermissions)),
	})
}

package core

type IdentityGeneralResponse struct {
	*GeneralSummary
	CanViewUsers    bool `json:"can_view_users"`
	CanViewRoles    bool `json:"can_view_roles"`
	CanViewSettings bool `json:"can_view_settings"`
}

type ListUsersResponse struct {
	*UsersPage
	CanChangeActive bool `json:"can_change_active"`
	CanAssignRoles  bool `json:"can_assign_roles"`
}

type PermissionResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"permission_type"`
}

type RoleResponse struct {
	ID          string               `json:"id"`
	Name        string               `json:"name"`
	Permissions []PermissionResponse `json:"permissions"`
}

type ListRolesResponse struct {
	Roles                []RoleResponse `json:"roles"`
	CanCreateRole        bool           `json:"can_create_role"`
	CanUpdateRole        bool           `json:"can_update_role"`
	CanDeleteRole        bool           `json:"can_delete_role"`
	CanAssignPermissions bool           `json:"can_assign_permissions"`
}

type ListPermissionsResponse struct {
	Permissions []PermissionResponse `json:"permissions"`
}

type CreateRoleRequest struct {
	Name string `json:"name"`
}

type UpdateRoleRequest struct {
	Name string `json:"name"`
}

type SetRolePermissionsRequest struct {
	PermissionIDs []string `json:"permission_ids"`
}

type SetRolePermissionsResponse struct {
	PermissionIDs []string `json:"permission_ids"`
}

type DeleteRoleResponse struct {
	ID string `json:"id"`
}

type SetUserActiveRequest struct {
	Active *bool `json:"active"`
}

type SetUserActiveResponse struct {
	Active bool `json:"active"`
}

type SetUserRolesRequest struct {
	RoleIDs []string `json:"role_ids"`
}

type SetUserRolesResponse struct {
	RoleIDs []string `json:"role_ids"`
}

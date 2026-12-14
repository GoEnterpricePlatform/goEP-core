package domain

type PermissionType string

const (
	PermissionTypeSystem PermissionType = "SYSTEM"
	PermissionTypeView   PermissionType = "VIEW"
)

type Permission struct {
	ID   string         `json:"id"`
	Name string         `json:"name"`
	Type PermissionType `json:"permission_type"`
}

func NewPermission(name PermissionName, pType PermissionType) *Permission {
	return &Permission{
		Name: string(name),
		Type: pType,
	}
}

// system permissions should be saved in the db using initializer
type PermissionName string

const (
	// The user is authorized to enter the administrative domain of the system.
	// What it is for: Separate normal users from administrative users, prevent any authenticated account from operating internal functions
	// When used: access to the administrative panel, starting any internal system operations
	PAdminAccess PermissionName = "identity.admin.access"

	// Deprecated: use the action-specific user and role permissions below.
	// Kept so existing permission records and integrations remain recognizable.
	PAdminManage PermissionName = "identity.admin.manage"

	// The user can view system users and their basic information.
	// What it is for: Allow support, audit, or review of user accounts without granting modification rights.
	// When used: Listing users, viewing user profiles, support or auditing operations.
	PUserRead PermissionName = "identity.user.read"

	// The user can change the active status of a user account.
	// What it is for: Enable administrative control over user availability without modifying user data.
	// When used: Activating or deactivating user accounts, suspending access, enforcing moderation decisions.
	PUserChangeActive PermissionName = "identity.user.change.active"

	// User role assignment is separate from changing account status.
	PUserAssignRoles PermissionName = "identity.user.roles.assign"

	// Role capabilities are split by operation so each action can be granted independently.
	PRoleCreate            PermissionName = "identity.role.create"
	PRoleUpdate            PermissionName = "identity.role.update"
	PRoleDelete            PermissionName = "identity.role.delete"
	PRoleAssignPermissions PermissionName = "identity.role.permissions.assign"

	// The user can view global system configuration.
	// What it is for: Provide visibility into system-wide settings without allowing changes.
	// When used: Viewing system configuration, diagnostics, audits, and support-related checks.
	PSettingsRead PermissionName = "identity.settings.read"

	// The user can modify global system configuration.
	// What it is for: Allow controlled changes to system-wide behavior and critical settings.
	// When used: Updating system settings, enabling or disabling features, changing global operational parameters.
	PSettingsUpdate PermissionName = "identity.settings.update"

	// Module and section view permissions use <module>.view[.<section>].
	PIdentityView                 PermissionName = "identity.view"
	PIdentityViewGeneral          PermissionName = "identity.view.general"
	PIdentityViewUsers            PermissionName = "identity.view.users"
	PIdentityViewRolesPermissions PermissionName = "identity.view.roles.permissions"
	PIdentityViewSettings         PermissionName = "identity.view.settings"
)

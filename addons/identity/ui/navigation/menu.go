package navigation

import (
	permissionDomain "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/domain"
	sharedNavigation "github.com/GoEnterpricePlatform/goEP-core/internal/modules/navigation"
)

// AdminMenu contains the sections owned by Identity's admin UI.
var AdminMenu = []sharedNavigation.Item{
	{
		Title:      "General",
		TitleKey:   "identity.nav.general",
		Href:       "/v1/goep-admin/general",
		ActivePage: "general",
		Permission: string(permissionDomain.PIdentityViewGeneral),
	},
	{
		Title:      "Users",
		TitleKey:   "identity.nav.users",
		Href:       "/v1/goep-admin/users",
		ActivePage: "users",
		Permission: string(permissionDomain.PIdentityViewUsers),
	},
	{
		Title:      "Roles and permissions",
		TitleKey:   "identity.nav.roles_permissions",
		Href:       "/v1/goep-admin/roles-permissions",
		ActivePage: "roles-permissions",
		Permission: string(permissionDomain.PIdentityViewRolesPermissions),
	},
	{
		Title:      "Settings",
		TitleKey:   "identity.nav.settings",
		Href:       "/v1/goep-admin/settings",
		ActivePage: "settings",
		Permission: string(permissionDomain.PIdentityViewSettings),
	},
}

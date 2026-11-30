package components

import (
	"sort"
	"strings"

	permissionDomain "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/domain"
	roleDomain "github.com/GoEnterpricePlatform/goEP-core/addons/identity/roles/domain"
)

type PermissionGroup struct {
	Module      string
	Permissions []*permissionDomain.Permission
}

func GroupPermissions(permissions []*permissionDomain.Permission) []PermissionGroup {
	byModule := make(map[string][]*permissionDomain.Permission)
	for _, permission := range permissions {
		if permission == nil {
			continue
		}
		module, _, found := strings.Cut(permission.Name, ".")
		if !found {
			module = "general"
		}
		byModule[module] = append(byModule[module], permission)
	}
	modules := make([]string, 0, len(byModule))
	for module := range byModule {
		modules = append(modules, module)
	}
	sort.Strings(modules)
	groups := make([]PermissionGroup, 0, len(modules))
	for _, module := range modules {
		groups = append(groups, PermissionGroup{Module: module, Permissions: byModule[module]})
	}
	return groups
}

func roleHasPermission(role *roleDomain.Role, permissionID string) bool {
	for _, id := range role.PermissionIDs {
		if id == permissionID {
			return true
		}
	}
	return false
}

package port

import (
	"context"

	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/domain"
)

// PermissionRepo manages system-defined permissions.
//
// domain.PermissionName is used instead of string because permissions are
// NOT dynamic. They must be predefined and controlled by the system,
// unlike roles, which can be created dynamically from the UI.
type PermissionRepo interface {
	Insert(ctx context.Context, permission *domain.Permission) error
	Exists(ctx context.Context, name domain.PermissionName) (bool, error)
	FindByNames(ctx context.Context, names []domain.PermissionName) ([]*domain.Permission, error)
	FindByIDs(ctx context.Context, permissionsIDs []string) ([]*domain.Permission, error)
	FindAll(ctx context.Context) ([]*domain.Permission, error)
}

// PermissionSrv registers module-defined permissions and assigns them to the
// system administrator role.
type PermissionSrv interface {
	RegisterPermission(ctx context.Context, name domain.PermissionName, permissionType domain.PermissionType) error
	GetAll(ctx context.Context) ([]*domain.Permission, error)
}

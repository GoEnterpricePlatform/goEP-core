package permissions

import (
	"context"

	moduleDomain "github.com/GoEnterpricePlatform/goEP-core/addons/calendar/domain"
	permissionDomain "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/domain"
	permissionPort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/port"
	"github.com/GoEnterpricePlatform/goEP-core/internal/modules"
)

func Register(services *modules.Services) error {
	permissionService, err := modules.RequireService[permissionPort.PermissionSrv](services)
	if err != nil {
		return err
	}
	permissions := []permissionDomain.PermissionName{
		moduleDomain.PCalendarView,
		moduleDomain.PCalendarCreate,
		moduleDomain.PCalendarUpdate,
		moduleDomain.PCalendarDelete,
		moduleDomain.PCalendarShare,
		moduleDomain.PEventCreate,
		moduleDomain.PEventUpdate,
		moduleDomain.PEventDelete,
	}
	for _, name := range permissions {
		if err := permissionService.RegisterPermission(context.Background(), name, permissionDomain.PermissionTypeView); err != nil {
			return err
		}
	}
	return nil
}

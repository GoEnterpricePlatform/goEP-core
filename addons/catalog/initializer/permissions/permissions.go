package permissions

import (
	"context"

	moduleDomain "github.com/GoEnterpricePlatform/goEP-core/addons/catalog/domain"
	permissionDomain "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/domain"
	permissionPort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/port"
	"github.com/GoEnterpricePlatform/goEP-core/internal/modules"
)

func Register(services *modules.Services) error {
	permissionService, err := modules.RequireService[permissionPort.PermissionSrv](services)
	if err != nil {
		return err
	}
	permissions := []string{
		moduleDomain.PCatalogView,
		moduleDomain.PCatalogViewGeneral,
		moduleDomain.PCatalogViewVariations,
		moduleDomain.PCatalogViewPaddlePlans,
		moduleDomain.PCatalogViewPolarPlans,
	}
	for _, name := range permissions {
		if err := permissionService.RegisterPermission(context.Background(), permissionDomain.PermissionName(name), permissionDomain.PermissionTypeView); err != nil {
			return err
		}
	}
	return nil
}

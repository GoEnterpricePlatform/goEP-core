package service

import (
	permissionPort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/port"
	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/roles/port"
)

var _ port.RoleSrv = &Service{}

type Service struct {
	RoleRepo       port.RoleRepo
	PermissionRepo permissionPort.PermissionRepo
}

func NewRoleSrv(roleRepo port.RoleRepo, permissionRepo permissionPort.PermissionRepo) *Service {
	return &Service{
		RoleRepo:       roleRepo,
		PermissionRepo: permissionRepo,
	}
}

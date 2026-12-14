package service

import (
	rolePort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/roles/port"
	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/users/port"
)

var _ port.UserSrv = &Service{}

type Service struct {
	UserRepo    port.UserRepo
	UserFileStg port.UserFileStg
	RoleRepo    rolePort.RoleRepo
	MdlName     string
}

func NewUserSrv(userRepo port.UserRepo, userFileStg port.UserFileStg, roleRepo rolePort.RoleRepo, mdlName string) *Service {
	return &Service{
		UserRepo:    userRepo,
		UserFileStg: userFileStg,
		RoleRepo:    roleRepo,
		MdlName:     mdlName,
	}
}

package handler

import (
	"net/http"

	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/users/port"
	"github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/api/middlewares"
)

type Handler struct {
	UserSrv    port.UserSrv
	AuthApiMdw *middlewares.AuthMiddleware
}

func NewUserHandler(server *http.ServeMux, userSrv port.UserSrv, authApiMdw *middlewares.AuthMiddleware) *Handler {
	h := &Handler{
		UserSrv:    userSrv,
		AuthApiMdw: authApiMdw,
	}

	server.Handle("POST /users/{userId}/avatar", h.AuthApiMdw.AccessTokenMdw(h.UploadAvatar))
	server.Handle("GET /identity/users", h.AuthApiMdw.AccessTokenMdw(h.ListUsers))
	server.Handle("PATCH /identity/users/{userID}/status", h.AuthApiMdw.AccessTokenMdw(h.SetUserActive))
	server.Handle("PUT /identity/users/{userID}/roles", h.AuthApiMdw.AccessTokenMdw(h.SetUserRoles))

	return h
}

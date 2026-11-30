package handler

import (
	"net/http"

	"github.com/starfederation/datastar-go/datastar"
)

// SignOut revokes the refresh token and clears the admin session cookies.
func (h *Handler) SignOut(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie("refreshToken"); err == nil {
		if claims, parseErr := h.TokenSrv.ParseRefreshToken(cookie.Value); parseErr == nil {
			_ = h.AdminSrv.SignOut(r.Context(), claims.ID)
		}
	}

	h.CookieSrv.ClearForTemplate(w, "accessToken")
	h.CookieSrv.ClearForTemplate(w, "refreshToken")

	datastar.NewSSE(w, r).Redirect("/v1/goep-admin/auth/sign-in")
}

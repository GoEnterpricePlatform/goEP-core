package handler

import (
	"net/http"

	adminP "github.com/GoEnterpricePlatform/goEP-core/addons/identity/admin/port"
	tokenP "github.com/GoEnterpricePlatform/goEP-core/addons/identity/tokens/port"
	cookieP "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/api/handler/cookie/port"
	"github.com/GoEnterpricePlatform/goEP-core/internal/shared/front/api/middlewares"
)

type Handler struct {
	AdminSrv   adminP.AdminSrv
	TokenSrv   tokenP.TokenSrv
	CookieSrv  cookieP.CookieSrv
	ApiBaseUrl string
	MdwSrvTmpl *middlewares.MdwSrvTmpl
}

func NewAdminHandler(
	adminSrv adminP.AdminSrv,
	tokenSrv tokenP.TokenSrv,
	cookieSrv cookieP.CookieSrv,
	apiBaseUrl string,
	mdwSrvtmpl *middlewares.MdwSrvTmpl,
) *Handler {
	h := &Handler{
		ApiBaseUrl: apiBaseUrl,
		AdminSrv:   adminSrv,
		TokenSrv:   tokenSrv,
		CookieSrv:  cookieSrv,
		MdwSrvTmpl: mdwSrvtmpl,
	}

	return h
}

func (h Handler) RegisterRoutes(mux *http.ServeMux, templateV1 *http.ServeMux) {
	// Redirect
	mux.HandleFunc("/goep-admin", h.GoepAdmin)

	// Pages - render html
	templateV1.HandleFunc("GET /goep-admin/auth/sign-in", h.AdminSignInPage)
	templateV1.HandleFunc("GET /goep-admin/auth/sign-up", h.AdminSignUpPage)

	// muxV1.Handle("GET /goep-admin", h.MdwSrvTmpl.Authenticate(http.HandlerFunc(h.GoepAdminPage)))

	// Actions - form submissions
	// change to goep-admin, and also in the template forms
	templateV1.HandleFunc("POST /admin/auth/sign-up", h.SignUp)
	templateV1.HandleFunc("POST /admin/auth/sign-in", h.SignIn)
	templateV1.HandleFunc("POST /admin/auth/sign-out", h.SignOut)
}

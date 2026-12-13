package backend

import (
	"encoding/json"
	"net/http"
	"path"
	"strings"

	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/tokens/claim"
	tokenPort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/tokens/port"
	"github.com/GoEnterpricePlatform/goEP-core/internal/modules"
	authMiddleware "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/api/middlewares"
)

type modulesAPIHandler struct {
	availableModules []modules.Manifest
	staticPath       func(string) string
}

type moduleResponse struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Summary string `json:"summary"`
	IconURL string `json:"icon_url,omitempty"`
}

func registerModulesAPI(apiV1 *http.ServeMux, services *modules.Services, availableModules []modules.Manifest, staticPath func(string) string) error {
	if apiV1 == nil {
		return nil
	}
	tokenSrv, err := modules.RequireService[tokenPort.TokenSrv](services)
	if err != nil {
		return err
	}
	auth := authMiddleware.NewAuthMdw(tokenSrv)
	h := &modulesAPIHandler{availableModules: availableModules, staticPath: staticPath}
	apiV1.HandleFunc("GET /goep-admin/modules", auth.AccessTokenMdw(h.ModulesAPI))
	apiV1.HandleFunc("GET /goep-admin/modules/{module}", auth.AccessTokenMdw(h.ModuleAPI))
	return nil
}

func (h *modulesAPIHandler) ModulesAPI(w http.ResponseWriter, r *http.Request) {
	claims := moduleClaims(r)
	if claims == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	visibleModules := make([]moduleResponse, 0, len(h.availableModules))
	for _, manifest := range h.availableModules {
		if !hasModulePermission(claims, manifest.Name+".view") {
			continue
		}
		visibleModules = append(visibleModules, h.responseFor(manifest))
	}
	writeModulesJSON(w, http.StatusOK, visibleModules)
}

func (h *modulesAPIHandler) ModuleAPI(w http.ResponseWriter, r *http.Request) {
	claims := moduleClaims(r)
	if claims == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	name := r.PathValue("module")
	for _, manifest := range h.availableModules {
		if manifest.Name != name {
			continue
		}
		if !hasModulePermission(claims, manifest.Name+".view") {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		writeModulesJSON(w, http.StatusOK, h.responseFor(manifest))
		return
	}
	http.NotFound(w, r)
}

func (h *modulesAPIHandler) responseFor(manifest modules.Manifest) moduleResponse {
	response := moduleResponse{Name: manifest.Name, Version: manifest.Version, Summary: manifest.Summary}
	if manifest.Icon != "" && h.staticPath != nil {
		iconPath := path.Join("modules", manifest.Name, strings.TrimPrefix(manifest.Icon, "static/"))
		response.IconURL = h.staticPath(iconPath)
	}
	return response
}

func moduleClaims(r *http.Request) *claim.AccessTokenClaims {
	claims, _ := r.Context().Value(authMiddleware.AccessTokenClaimsIDKey).(*claim.AccessTokenClaims)
	return claims
}

func hasModulePermission(claims *claim.AccessTokenClaims, permission string) bool {
	if claims == nil {
		return false
	}
	for _, granted := range claims.Permissions {
		if granted == permission {
			return true
		}
	}
	return false
}

func writeModulesJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

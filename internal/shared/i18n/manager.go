package i18n

import (
	"context"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/url"
	"strings"

	goi18n "github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

const (
	LocaleCookie  = "goep_locale"
	DefaultLocale = "en"
)

var supportedTags = []language.Tag{language.English, language.Spanish}
var supportedMatcher = language.NewMatcher(supportedTags)

type contextKey uint8

const (
	localeKey contextKey = iota
	localizerKey
	requestPathKey
)

const DefaultReturnPath = "/v1/goep-admin/modules"

// Manager owns the application-wide message bundle. Modules register their
// message files during startup, while each request gets its own Localizer.
type Manager struct {
	bundle *goi18n.Bundle
}

func NewManager() *Manager {
	bundle := goi18n.NewBundle(language.English)
	bundle.RegisterUnmarshalFunc("json", json.Unmarshal)
	return &Manager{bundle: bundle}
}

// Register loads a module's locale files from an embedded or filesystem-backed FS.
func (m *Manager) Register(fsys fs.FS, files ...string) error {
	for _, file := range files {
		if _, err := m.bundle.LoadMessageFileFS(fsys, file); err != nil {
			return err
		}
	}
	return nil
}

// Middleware resolves the request locale and makes its Localizer available to
// Templ components through their rendering context.
func (m *Manager) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		locale := m.resolve(r)
		localizer := goi18n.NewLocalizer(m.bundle, locale, r.Header.Get("Accept-Language"))
		ctx := context.WithValue(r.Context(), localeKey, locale)
		ctx = context.WithValue(ctx, localizerKey, localizer)
		ctx = context.WithValue(ctx, requestPathKey, r.URL.RequestURI())
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (m *Manager) resolve(r *http.Request) string {
	if cookie, err := r.Cookie(LocaleCookie); err == nil {
		if locale := NormalizeLocale(cookie.Value); locale != "" {
			return locale
		}
	}

	preferred, _, err := language.ParseAcceptLanguage(r.Header.Get("Accept-Language"))
	if err == nil && len(preferred) > 0 {
		matched, _, _ := supportedMatcher.Match(preferred...)
		if matched == language.Spanish {
			return "es"
		}
	}
	return DefaultLocale
}

// NormalizeLocale returns the canonical supported locale or an empty string.
func NormalizeLocale(value string) string {
	tag, err := language.Parse(strings.TrimSpace(value))
	if err != nil {
		return ""
	}
	base, _ := tag.Base()
	switch base.String() {
	case "en":
		return "en"
	case "es":
		return "es"
	default:
		return ""
	}
}

// LanguageHandler stores an explicit language choice and returns to the page
// that submitted the language selector.
func (m *Manager) LanguageHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}
		locale := NormalizeLocale(r.FormValue("locale"))
		if locale == "" {
			http.Error(w, "Unsupported language", http.StatusBadRequest)
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:     LocaleCookie,
			Value:    locale,
			Path:     "/",
			MaxAge:   60 * 60 * 24 * 365,
			HttpOnly: true,
			Secure:   r.TLS != nil,
			SameSite: http.SameSiteLaxMode,
		})
		returnTo := r.FormValue("return_to")
		if returnTo == "" {
			returnTo = r.Header.Get("Referer")
		}
		http.Redirect(w, r, safeReturnPath(returnTo), http.StatusSeeOther)
	})
}

func safeReturnPath(referer string) string {
	parsed, err := url.Parse(referer)
	if err != nil || parsed.IsAbs() || parsed.Host != "" || !strings.HasPrefix(parsed.Path, "/") || strings.HasPrefix(parsed.Path, "//") {
		return DefaultReturnPath
	}
	if parsed.Path == "" {
		return DefaultReturnPath
	}
	return parsed.RequestURI()
}

// Locale returns the resolved locale for a request context.
func Locale(ctx context.Context) string {
	if locale, ok := ctx.Value(localeKey).(string); ok && locale != "" {
		return locale
	}
	return DefaultLocale
}

// RequestPath returns the local URL that should be restored after a language change.
func RequestPath(ctx context.Context) string {
	if requestPath, ok := ctx.Value(requestPathKey).(string); ok && strings.HasPrefix(requestPath, "/") && !strings.HasPrefix(requestPath, "//") {
		return requestPath
	}
	return DefaultReturnPath
}

// T looks up a message in the request's language. The key is returned if the
// message has not been added yet, which keeps partially translated modules usable.
func T(ctx context.Context, messageID string) string {
	localizer, ok := ctx.Value(localizerKey).(*goi18n.Localizer)
	if !ok || localizer == nil {
		return messageID
	}
	message, err := localizer.Localize(&goi18n.LocalizeConfig{MessageID: messageID})
	if err != nil {
		return messageID
	}
	return message
}

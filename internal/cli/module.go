package cli

import (
	"bufio"
	"flag"
	"fmt"
	"go/format"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

const modulePath = "github.com/GoEnterpricePlatform/goEP-core"

var validModuleName = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)

func CreateModule(args []string) error {
	flags := flag.NewFlagSet("create-module", flag.ContinueOnError)
	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), "Usage: go run ./cmd/goep create-module [--name-en \"Sales reports\"] [--name-es \"Informes de ventas\"] [--summary-en \"Sales reports module\"] [--summary-es \"Módulo de informes de ventas\"] [--database postgresql|mongo|both|none] [--active active|inactive] [--ui simple|dashboard] [--ui-layout topbar|replace] <module-name>")
		fmt.Fprintln(flags.Output(), "Example: go run ./cmd/goep create-module sales-reports")
		flags.PrintDefaults()
	}
	nameEn := flags.String("name-en", "", "module display name in English (prompted when omitted)")
	nameEs := flags.String("name-es", "", "module display name in Spanish (prompted when omitted)")
	nameAlias := flags.String("name", "", "deprecated alias for --name-en")
	summaryEn := flags.String("summary-en", "", "short module description in English (prompted when omitted)")
	summaryEs := flags.String("summary-es", "", "short module description in Spanish (prompted when omitted)")
	summaryAlias := flags.String("summary", "", "deprecated alias for --summary-en")
	database := flags.String("database", "", "database provider: postgresql, mongo, both, or none (default: prompt)")
	active := flags.String("active", "", "module availability: active or inactive (default: prompt)")
	ui := flags.String("ui", "", "UI type: simple or dashboard (default: prompt)")
	uiLayout := flags.String("ui-layout", "", "Show the GOEP CORE top bar: topbar or replace (default: prompt)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		flags.Usage()
		return fmt.Errorf("expected one module name")
	}
	name := flags.Arg(0)
	if !validModuleName.MatchString(name) {
		return fmt.Errorf("invalid module name %q: use lowercase letters and numbers separated by single hyphens", name)
	}
	if *nameAlias != "" {
		if *nameEn != "" && *nameEn != *nameAlias {
			return fmt.Errorf("--name and --name-en cannot have different values")
		}
		*nameEn = *nameAlias
	}
	if *summaryAlias != "" {
		if *summaryEn != "" && *summaryEn != *summaryAlias {
			return fmt.Errorf("--summary and --summary-en cannot have different values")
		}
		*summaryEn = *summaryAlias
	}
	input := bufio.NewReader(os.Stdin)
	localizedNameEn, err := chooseModuleText(*nameEn, input, os.Stdout, "Module display name in English", humanizeModuleName(name))
	if err != nil {
		return err
	}
	localizedNameEs, err := chooseModuleText(*nameEs, input, os.Stdout, "Module display name in Spanish", "")
	if err != nil {
		return err
	}
	localizedSummaryEn, err := chooseModuleText(*summaryEn, input, os.Stdout, "Module description in English", localizedNameEn+" module")
	if err != nil {
		return err
	}
	localizedSummaryEs, err := chooseModuleText(*summaryEs, input, os.Stdout, "Module description in Spanish", "")
	if err != nil {
		return err
	}
	provider, err := chooseDatabaseProvider(*database, input, os.Stdout)
	if err != nil {
		return err
	}
	moduleActive, err := chooseModuleActive(*active, input, os.Stdout)
	if err != nil {
		return err
	}
	uiType, err := chooseUIType(*ui, input, os.Stdout)
	if err != nil {
		return err
	}
	uiPresentation, err := chooseUILayout(*uiLayout, input, os.Stdout)
	if err != nil {
		return err
	}

	root, err := findRepositoryRoot()
	if err != nil {
		return fmt.Errorf("find repository root: %w", err)
	}
	moduleDir, err := createModule(root, name, localizedNameEn, localizedNameEs, localizedSummaryEn, localizedSummaryEs, provider, moduleActive, uiType, uiPresentation)
	if err != nil {
		return fmt.Errorf("create module: %w", err)
	}
	fmt.Printf("Created %s\n", filepath.ToSlash(filepath.Join("addons", name)))
	fmt.Println("Generating the module UI templates...")
	templ := exec.Command("go", "tool", "templ", "generate", "./addons/"+name+"/ui")
	templ.Dir = root
	templ.Stdout = os.Stdout
	templ.Stderr = os.Stderr
	if err := templ.Run(); err != nil {
		return fmt.Errorf("module files were created at %s, but UI template generation failed: %w", moduleDir, err)
	}
	fmt.Println("Generating the module, asset, migration, and translation registries...")

	if err := generateModuleRegistries(root); err != nil {
		return fmt.Errorf("module files were created at %s, but registry generation failed: %w", moduleDir, err)
	}
	if moduleActive {
		fmt.Printf("Module %q is active and included in the compiled module registry.\n", name)
	} else {
		fmt.Printf("Module %q is inactive in the compiled app; any PostgreSQL migrations remain in the Lite registry.\n", name)
	}
	return nil
}

func generateModuleRegistries(root string) error {
	generate := exec.Command("go", "generate", "./internal/modules/backend")
	generate.Dir = root
	generate.Stdout = os.Stdout
	generate.Stderr = os.Stderr
	return generate.Run()
}

func chooseModuleText(value string, input *bufio.Reader, output *os.File, prompt, defaultValue string) (string, error) {
	value = strings.TrimSpace(value)
	if value != "" {
		return value, nil
	}
	if defaultValue != "" {
		fmt.Fprintf(output, "%s [%s]: ", prompt, defaultValue)
	} else {
		fmt.Fprintf(output, "%s: ", prompt)
	}
	line, err := input.ReadString('\n')
	if err != nil && len(line) == 0 {
		return "", fmt.Errorf("read %s: %w", strings.ToLower(prompt), err)
	}
	value = strings.TrimSpace(line)
	if value == "" {
		value = defaultValue
	}
	if value == "" {
		return "", fmt.Errorf("%s is required", strings.ToLower(prompt))
	}
	return value, nil
}

func humanizeModuleName(name string) string {
	words := strings.Fields(strings.ReplaceAll(name, "-", " "))
	for i, word := range words {
		if word != "" {
			words[i] = strings.ToUpper(word[:1]) + word[1:]
		}
	}
	return strings.Join(words, " ")
}

func chooseUIType(value string, input *bufio.Reader, output *os.File) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	if value != "" {
		switch value {
		case "simple", "dashboard":
			return value, nil
		case "sidebar":
			return "dashboard", nil
		default:
			return "", fmt.Errorf("unsupported UI type %q: choose simple or dashboard", value)
		}
	}

	fmt.Fprintln(output, "What type of UI will the module have?")
	fmt.Fprintln(output, "  1) Simple: one page")
	fmt.Fprintln(output, "  2) Dashboard (GoEP sidebar layout)")
	fmt.Fprint(output, "Select [1]: ")
	line, err := input.ReadString('\n')
	if err != nil && len(line) == 0 {
		return "", fmt.Errorf("read UI type: %w", err)
	}
	switch strings.TrimSpace(line) {
	case "", "1":
		return "simple", nil
	case "2":
		return "dashboard", nil
	default:
		return "", fmt.Errorf("invalid UI selection %q: choose 1 or 2", strings.TrimSpace(line))
	}
}

func chooseUILayout(value string, input *bufio.Reader, output *os.File) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	if value != "" {
		switch value {
		case "sidebar": // Keep accepting values from the previous CLI prompt.
			return "replace", nil
		case "topbar", "replace":
			return value, nil
		default:
			return "", fmt.Errorf("unsupported UI layout %q: choose topbar or replace", value)
		}
	}

	defaultLayout := "replace"
	fmt.Fprintln(output, "Show the GOEP CORE top bar?")
	fmt.Fprintln(output, "  1) Yes, include the top bar")
	fmt.Fprintln(output, "  2) No, hide the top bar")
	fmt.Fprint(output, "Select [2]: ")
	line, err := input.ReadString('\n')
	if err != nil && len(line) == 0 {
		return "", fmt.Errorf("read UI layout: %w", err)
	}
	switch strings.TrimSpace(line) {
	case "":
		return defaultLayout, nil
	case "1", "topbar":
		return "topbar", nil
	case "2", "replace":
		return "replace", nil
	default:
		return "", fmt.Errorf("invalid UI layout selection %q: choose 1 or 2", strings.TrimSpace(line))
	}
}

func chooseDatabaseProvider(value string, input *bufio.Reader, output *os.File) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	if value != "" {
		switch value {
		case "postgresql", "mongo", "both", "none":
			return value, nil
		default:
			return "", fmt.Errorf("unsupported database provider %q: choose postgresql, mongo, both, or none", value)
		}
	}

	fmt.Fprintln(output, "Which database provider will the module use?")
	fmt.Fprintln(output, "  1) PostgreSQL")
	fmt.Fprintln(output, "  2) MongoDB")
	fmt.Fprintln(output, "  3) Both")
	fmt.Fprintln(output, "  4) None")
	fmt.Fprint(output, "Select [1]: ")
	line, err := input.ReadString('\n')
	if err != nil && len(line) == 0 {
		return "", fmt.Errorf("read database provider: %w", err)
	}
	switch strings.TrimSpace(line) {
	case "", "1":
		return "postgresql", nil
	case "2":
		return "mongo", nil
	case "3":
		return "both", nil
	case "4":
		return "none", nil
	default:
		return "", fmt.Errorf("invalid database selection %q: choose 1, 2, 3, or 4", strings.TrimSpace(line))
	}
}

func chooseModuleActive(value string, input *bufio.Reader, output *os.File) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "true", "active":
		return true, nil
	case "false", "inactive":
		return false, nil
	case "":
	default:
		return false, fmt.Errorf("unsupported module state %q: choose active or inactive", value)
	}

	fmt.Fprintln(output, "Include this module in the compiled app?")
	fmt.Fprintln(output, "  1) Active (default)")
	fmt.Fprintln(output, "  2) Inactive")
	fmt.Fprint(output, "Select [1]: ")
	line, err := input.ReadString('\n')
	if err != nil && len(line) == 0 {
		return false, fmt.Errorf("read module state: %w", err)
	}
	switch strings.TrimSpace(line) {
	case "", "1", "active":
		return true, nil
	case "2", "inactive":
		return false, nil
	default:
		return false, fmt.Errorf("invalid module state %q: choose 1 or 2", strings.TrimSpace(line))
	}
}

func createModule(root, name, displayNameEn, displayNameEs, summaryEn, summaryEs, provider string, active bool, uiType, uiLayout string) (string, error) {
	addonsDir := filepath.Join(root, "addons")
	moduleDir := filepath.Join(addonsDir, name)
	if _, err := os.Stat(moduleDir); err == nil {
		return "", fmt.Errorf("%s already exists", moduleDir)
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("check %s: %w", moduleDir, err)
	}

	tempDir, err := os.MkdirTemp(addonsDir, ".create-module-")
	if err != nil {
		return "", fmt.Errorf("create temporary module directory: %w", err)
	}
	defer os.RemoveAll(tempDir)

	files := map[string]string{
		"manifest.json":                                               manifestTemplate(name, summaryEn, provider, active, uiType, uiLayout),
		filepath.Join("i18n", "messages.go"):                          i18nMessagesTemplate(),
		filepath.Join("i18n", "en.json"):                              moduleMessagesTemplate(name, "en", displayNameEn, summaryEn),
		filepath.Join("i18n", "es.json"):                              moduleMessagesTemplate(name, "es", displayNameEs, summaryEs),
		filepath.Join("config", "module_config.go"):                   moduleConfigTemplateWithUI(name),
		filepath.Join("config", "backend_module.go"):                  backendModuleTemplate(name),
		filepath.Join("initializer", "permissions", "permissions.go"): permissionInitializerTemplate(name),
		filepath.Join("core", "core.go"):                              "package core\n",
		filepath.Join("domain", "domain.go"):                          domainTemplate(name),
		filepath.Join("static", "assets.json"):                        assetsManifestTemplate(),
		filepath.Join("static", "src", "ts", ".gitkeep"):              "",
		filepath.Join("static", "src", "css", ".gitkeep"):             "",
		filepath.Join("static", "public", ".gitkeep"):                 "",
		filepath.Join("ui", "handler", "handler.go"):                  uiHandlerTemplate(name, uiType, uiLayout),
	}
	if uiType == "dashboard" {
		files[filepath.Join("ui", "navigation", "menu.go")] = uiNavigationTemplate(name)
		files[filepath.Join("ui", "pages", "overview.templ")] = dashboardPageTemplate(name, "Overview", "Overview", "Your dashboard module is ready.")
		files[filepath.Join("ui", "pages", "example_group.templ")] = dashboardPageTemplate(name, "ExampleGroup", "Example group", "Add the content for this dashboard section here.")
		files[filepath.Join("ui", "pages", "example.templ")] = dashboardPageTemplate(name, "Example", "Example child", "Add the content for this dashboard page here.")
		files[filepath.Join("ui", "pages", "page.templ")] = dashboardRootPageTemplate(name)
		files[filepath.Join("ui", "pages", "content.go")] = dashboardContentTemplate(name)
	} else {
		files[filepath.Join("ui", "pages", "page.templ")] = uiPageTemplate(name, uiType)
	}
	if provider == "postgresql" || provider == "both" {
		files[filepath.Join("database", "postgresql", "migrations", "000001_initial.up.sql")] = initialUpMigrationTemplate(name)
		files[filepath.Join("database", "postgresql", "migrations", "000001_initial.down.sql")] = initialDownMigrationTemplate(name)
	}
	for relativePath, contents := range files {
		path := filepath.Join(tempDir, relativePath)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return "", fmt.Errorf("create directory for %s: %w", relativePath, err)
		}
		if strings.HasSuffix(path, ".go") {
			formatted, err := format.Source([]byte(contents))
			if err != nil {
				return "", fmt.Errorf("format %s: %w", relativePath, err)
			}
			contents = string(formatted)
		}
		if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
			return "", fmt.Errorf("write %s: %w", relativePath, err)
		}
	}

	if err := os.Rename(tempDir, moduleDir); err != nil {
		if copyErr := copyModuleTree(tempDir, moduleDir); copyErr != nil {
			return "", fmt.Errorf("install module directory: rename failed: %v; copy fallback failed: %w", err, copyErr)
		}
	}
	return moduleDir, nil
}

func i18nMessagesTemplate() string {
	return `package i18n

import "embed"

//go:embed en.json es.json
var Messages embed.FS
`
}

func moduleMessagesTemplate(name, locale, displayName, summary string) string {
	translations := [][2]string{
		{"name", displayName},
		{"summary", summary},
	}
	pageTranslations := [][2]string{
		{"overview.title", "Overview"},
		{"overview.description", "Your dashboard module is ready."},
		{"example_group.title", "Example group"},
		{"example_group.description", "Add the content for this dashboard section here."},
		{"example.title", "Example child"},
		{"example.description", "Add the content for this dashboard page here."},
	}
	if locale == "es" {
		pageTranslations = [][2]string{
			{"overview.title", "Resumen"},
			{"overview.description", "El módulo de panel está listo."},
			{"example_group.title", "Grupo de ejemplo"},
			{"example_group.description", "Agrega aquí el contenido de esta sección del panel."},
			{"example.title", "Página de ejemplo"},
			{"example.description", "Agrega aquí el contenido de esta página del panel."},
		}
	}
	translations = append(translations, pageTranslations...)
	var contents strings.Builder
	contents.WriteString("{\n")
	for index, translation := range translations {
		if index > 0 {
			contents.WriteString(",\n")
		}
		fmt.Fprintf(&contents, "  %q: {\"other\": %q}", "module."+name+"."+translation[0], translation[1])
	}
	contents.WriteString("\n}\n")
	return contents.String()
}

func copyModuleTree(source, destination string) error {
	if err := os.Mkdir(destination, 0o755); err != nil {
		return fmt.Errorf("create destination directory: %w", err)
	}
	if err := filepath.WalkDir(source, func(sourcePath string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relativePath, err := filepath.Rel(source, sourcePath)
		if err != nil {
			return err
		}
		if relativePath == "." {
			return nil
		}
		destinationPath := filepath.Join(destination, relativePath)
		if entry.IsDir() {
			return os.MkdirAll(destinationPath, 0o755)
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("unsupported file type at %s", sourcePath)
		}
		if err := os.MkdirAll(filepath.Dir(destinationPath), 0o755); err != nil {
			return err
		}
		input, err := os.Open(sourcePath)
		if err != nil {
			return err
		}
		output, err := os.OpenFile(destinationPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err != nil {
			input.Close()
			return err
		}
		_, copyErr := io.Copy(output, input)
		inputCloseErr := input.Close()
		outputCloseErr := output.Close()
		if copyErr != nil {
			return copyErr
		}
		if inputCloseErr != nil {
			return inputCloseErr
		}
		return outputCloseErr
	}); err != nil {
		if cleanupErr := os.RemoveAll(destination); cleanupErr != nil {
			return fmt.Errorf("copy module files: %w (remove incomplete destination: %v)", err, cleanupErr)
		}
		return fmt.Errorf("copy module files: %w", err)
	}
	return nil
}

func findRepositoryRoot() (string, error) {
	current, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(current, "go.mod")); err == nil {
			if _, err := os.Stat(filepath.Join(current, "addons")); err == nil {
				return current, nil
			}
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", fmt.Errorf("could not find go.mod and addons/; run this command inside the goEP-core repository")
		}
		current = parent
	}
}

func goIdentifier(name string) string {
	parts := strings.Split(name, "-")
	for i, part := range parts {
		parts[i] = strings.ToUpper(part[:1]) + part[1:]
	}
	return strings.Join(parts, "")
}

func manifestTemplate(name, summary, provider string, active bool, uiType, uiLayout string) string {
	install := provider == "postgresql" || provider == "both"
	providers := ""
	switch provider {
	case "postgresql":
		providers = `,
  "database_providers": ["postgresql"]`
	case "mongo":
		providers = `,
  "database_providers": ["mongo"]`
	case "both":
		providers = `,
  "database_providers": ["postgresql", "mongo"]`
	}
	return fmt.Sprintf(`{
  "name": %q,
  "version": "1.0.0",
  "summary": %q,
  "active": %t,
  "install": %t,
  "ui": {"style": %q, "layout": %q},
  "depends": ["identity"]%s
}
`, name, summary, active, install, uiType, uiLayout, providers)
}

func moduleConfigTemplateWithUI(name string) string {
	identifier := goIdentifier(name)
	return fmt.Sprintf(`package config

import (
	"net/http"

	appConfig %q
	uiHandler %q
	frontMiddleware "github.com/GoEnterpricePlatform/goEP-core/internal/shared/front/api/middlewares"
	"github.com/jackc/pgx/v5"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type ModuleConfig struct {
	AppEnvs    *appConfig.AppEnvs
	AppClients *appConfig.AppClients
	APIv1      *http.ServeMux
	TemplateV1 *http.ServeMux
	DB         *mongo.Database
	PGConn     *pgx.Conn
	MdwSrvTmpl *frontMiddleware.MdwSrvTmpl
}

type Module struct {
	UI *uiHandler.Handler
}

func New%sModule(cfg ModuleConfig) (*Module, error) {
	ui := uiHandler.NewHandler(cfg.MdwSrvTmpl)
	ui.RegisterRoutes(cfg.TemplateV1)
	return &Module{UI: ui}, nil
}
`, modulePath+"/internal/config", modulePath+"/addons/"+name+"/ui/handler", identifier)
}

func backendModuleTemplate(name string) string {
	identifier := goIdentifier(name)
	return fmt.Sprintf(`package config

import (
	authPort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/auth/port"
	cookiePort "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/api/handler/cookie/port"
	tokenPort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/tokens/port"
	"github.com/GoEnterpricePlatform/goEP-core/addons/%s/initializer/permissions"
	"github.com/GoEnterpricePlatform/goEP-core/internal/modules"
	middlewareServiceTmpl "github.com/GoEnterpricePlatform/goEP-core/internal/shared/front/api/middlewares"
)

func RegisterBackendModule(registry *modules.Registry) error {
	if err := modules.RegisterFactory(registry, modules.Factory[ModuleConfig, *Module]{
		Name: %q,
		New:  New%sModule,
	}); err != nil {
		return err
	}
	if err := modules.RegisterPermissionInitializer(registry, %q, permissions.Register); err != nil {
		return err
	}

	return modules.RegisterBackendInitializer(registry, %q, func(runtime modules.BackendRuntime) (any, error) {
		tokenSrv, err := modules.RequireService[tokenPort.TokenSrv](runtime.Services)
		if err != nil {
			return nil, err
		}
		authSrv, err := modules.RequireService[authPort.AuthSrv](runtime.Services)
		if err != nil {
			return nil, err
		}
		cookieSrv, err := modules.RequireService[cookiePort.CookieSrv](runtime.Services)
		if err != nil {
			return nil, err
		}
		return New%sModule(ModuleConfig{
			AppEnvs:    runtime.AppEnvs,
			AppClients: runtime.AppClients,
			APIv1:      runtime.APIv1,
			TemplateV1: runtime.TemplateV1,
			DB:         runtime.DB,
			PGConn:     runtime.PGConn,
			MdwSrvTmpl: middlewareServiceTmpl.NewMdwSrvTmpl(tokenSrv, authSrv, cookieSrv),
		})
	})
}
`, name, name, identifier, name, name, identifier)
}

func permissionInitializerTemplate(name string) string {
	return fmt.Sprintf(`package permissions

import (
	"context"

	moduleDomain "github.com/GoEnterpricePlatform/goEP-core/addons/%s/domain"
	permissionDomain "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/domain"
	permissionPort "github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/port"
	"github.com/GoEnterpricePlatform/goEP-core/internal/modules"
)

func Register(services *modules.Services) error {
	permissionService, err := modules.RequireService[permissionPort.PermissionSrv](services)
	if err != nil {
		return err
	}
	return permissionService.RegisterPermission(context.Background(), permissionDomain.PermissionName(moduleDomain.PView), permissionDomain.PermissionTypeView)
}
`, name)
}

func uiHandlerTemplate(name, uiType, uiLayout string) string {
	identifier := goIdentifier(name)
	generated := fmt.Sprintf(`package handler

import (
	"net/http"
	"strings"

	__MODULE_DOMAIN_IMPORT__
	"github.com/GoEnterpricePlatform/goEP-core/addons/web-app/src/ui/layouts"
	"github.com/GoEnterpricePlatform/goEP-core/addons/%s/ui/pages"
	__MODULE_NAVIGATION_IMPORT__
	"github.com/GoEnterpricePlatform/goEP-core/internal/shared/front/api/middlewares"
)

type Handler struct {
	MdwSrvTmpl *middlewares.MdwSrvTmpl
}

func NewHandler(mdwSrvTmpl *middlewares.MdwSrvTmpl) *Handler {
	return &Handler{MdwSrvTmpl: mdwSrvTmpl}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	if mux == nil {
		return
	}
	mux.Handle("GET /goep-admin/modules/%s", h.MdwSrvTmpl.Authenticate(h.MdwSrvTmpl.RequirePermission(%s, http.HandlerFunc(h.render))))
	mux.HandleFunc("GET /%s", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/v1/%s/", http.StatusPermanentRedirect)
	})
	mux.Handle("GET /%s/", h.MdwSrvTmpl.Authenticate(h.MdwSrvTmpl.RequirePermission(%s, http.HandlerFunc(h.render))))
}

func (h *Handler) render(w http.ResponseWriter, r *http.Request) {
	activePage, pageTitle := modulePage(r.URL.Path)
	if %q == "dashboard" {
		if %q == "topbar" {
			page := layouts.GoEPDashboardLayout(activePage, __MODULE_MENU__, pages.%sContent(activePage))
			if err := page.Render(r.Context(), w); err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
			return
		}
		page := layouts.DashboardLayout(activePage, []string{"ROLE_SYSTEM_ADMIN"}, nil, __MODULE_MENU__, pages.%sContent(activePage))
		if err := page.Render(r.Context(), w); err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
		return
	}
	if %q == "topbar" {
		page := layouts.GoEPModuleLayout(pages.%sContent(pageTitle))
		if err := page.Render(r.Context(), w); err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
		return
	}
	if err := pages.%sPage().Render(r.Context(), w); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func modulePage(path string) (string, string) {
	page := strings.Trim(path, "/")
	page = strings.TrimPrefix(page, "v1/")
	if page == %q {
		return "overview", %q
	}
	prefix := %q + "/"
	if !strings.HasPrefix(page, prefix) {
		return "overview", %q
	}
	page = strings.TrimPrefix(page, prefix)
	if page == "" {
		return "overview", %q
	}
	title := strings.ReplaceAll(strings.ReplaceAll(page, "-", " "), "/", " / ")
	return page, strings.Title(title)
}
	`, name, name, "moduleDomain.PView", name, name, name, "moduleDomain.PView", uiType, uiLayout, identifier, identifier, uiLayout, identifier, identifier, name, strings.Title(strings.ReplaceAll(name, "-", " ")), name, strings.Title(strings.ReplaceAll(name, "-", " ")), strings.Title(strings.ReplaceAll(name, "-", " ")))
	generated = strings.ReplaceAll(generated, "__MODULE_DOMAIN_IMPORT__", fmt.Sprintf("moduleDomain %q", modulePath+"/addons/"+name+"/domain"))
	if uiType == "dashboard" {
		generated = strings.ReplaceAll(generated, "__MODULE_NAVIGATION_IMPORT__", fmt.Sprintf("moduleNavigation %q", modulePath+"/addons/"+name+"/ui/navigation"))
		generated = strings.ReplaceAll(generated, "__MODULE_MENU__", "moduleNavigation.AdminMenu")
	} else {
		generated = strings.ReplaceAll(generated, "__MODULE_NAVIGATION_IMPORT__", "")
		generated = strings.ReplaceAll(generated, "__MODULE_MENU__", "nil")
	}
	return generated
}

func uiNavigationTemplate(name string) string {
	return fmt.Sprintf(`package navigation

import sharedNavigation %q

// AdminMenu contains the pages owned by the %s module.
// Sections and their child links can each point to their own page.
var AdminMenu = []sharedNavigation.Item{
	{
		Title:      "Overview",
		TitleKey:   %q,
		Href:       "/v1/%s/",
		ActivePage: "overview",
	},
	{
		Title:      "Example group",
		TitleKey:   %q,
		Href:       "/v1/%s/example-group",
		ActivePage: "example-group",
		Children: []sharedNavigation.Item{
			{Title: "Example child", TitleKey: %q, Href: "/v1/%s/example", ActivePage: "example"},
		},
	},
}
`, modulePath+"/internal/modules/navigation", name, "module."+name+".overview.title", name, "module."+name+".example_group.title", name, "module."+name+".example.title", name)
}

func uiPageTemplate(name, uiType string) string {
	title := strings.Title(strings.ReplaceAll(name, "-", " "))
	identifier := goIdentifier(name)
	style := "simple"
	if uiType == "dashboard" {
		style = "dashboard"
	}
	return fmt.Sprintf(`package pages

import "github.com/GoEnterpricePlatform/goEP-core/addons/web-app/resources"

templ %sContent(pageTitle string) {
	<section>
		<div class="mb-6">
			<h1 class="text-2xl font-bold tracking-tight text-black">{ pageTitle }</h1>
			<p class="mt-1 text-sm text-zinc-500">Your %s module is ready.</p>
		</div>
		if %q == "dashboard" {
			<div class="grid grid-cols-1 gap-5 md:grid-cols-2 lg:grid-cols-4">
				<div class="rounded-xl border border-zinc-200 bg-white p-5"><p class="text-sm text-zinc-500">Overview</p><p class="mt-2 text-2xl font-bold">Ready</p></div>
				<div class="rounded-xl border border-zinc-200 bg-white p-5"><p class="text-sm text-zinc-500">Module</p><p class="mt-2 text-2xl font-bold">%s</p></div>
			</div>
		}
	</section>
}

templ %sPage() {
	<!DOCTYPE html>
	<html lang="en">
		<head>
			<meta charset="UTF-8"/>
			<meta name="viewport" content="width=device-width, initial-scale=1.0"/>
			<title>%s</title>
			<link href={ resources.StaticPath("css/app.css") } rel="stylesheet" type="text/css"/>
		</head>
		<body class="min-h-screen bg-white text-zinc-900 antialiased">
			<main class="mx-auto max-w-7xl px-6 py-10 lg:px-8">
				@%sContent("%s")
			</main>
		</body>
	</html>
}
`, identifier, style, style, title, identifier, title, identifier, title)
}

func dashboardPageTemplate(name, page, title, description string) string {
	identifier := goIdentifier(name)
	pageKey := map[string]string{"Overview": "overview", "ExampleGroup": "example_group", "Example": "example"}[page]
	if pageKey == "" {
		pageKey = strings.ToLower(page)
	}
	return fmt.Sprintf(`package pages

import sharedi18n "github.com/GoEnterpricePlatform/goEP-core/internal/shared/i18n"

templ %s%sPage() {
	<section>
		<div class="mb-6">
			<h1 class="text-2xl font-bold tracking-tight text-black">{ sharedi18n.T(ctx, %q) }</h1>
			<p class="mt-1 text-sm text-zinc-500">{ sharedi18n.T(ctx, %q) }</p>
		</div>
	</section>
}
`, identifier, page, "module."+name+"."+pageKey+".title", "module."+name+"."+pageKey+".description")
}

func dashboardContentTemplate(name string) string {
	identifier := goIdentifier(name)
	return fmt.Sprintf(`package pages

import "github.com/a-h/templ"

// %sContent selects the page component associated with the active menu item.
func %sContent(activePage string) templ.Component {
	switch activePage {
	case "example-group":
		return %sExampleGroupPage()
	case "example":
		return %sExamplePage()
	default:
		return %sOverviewPage()
	}
}
`, identifier, identifier, identifier, identifier, identifier)
}

func dashboardRootPageTemplate(name string) string {
	identifier := goIdentifier(name)
	title := strings.Title(strings.ReplaceAll(name, "-", " "))
	return fmt.Sprintf(`package pages

import "github.com/GoEnterpricePlatform/goEP-core/addons/web-app/resources"

// %sPage is the standalone fallback page for the module's dashboard.
templ %sPage() {
	<!DOCTYPE html>
	<html lang="en">
		<head>
			<meta charset="UTF-8"/>
			<meta name="viewport" content="width=device-width, initial-scale=1.0"/>
			<title>%s</title>
			<link href={ resources.StaticPath("css/app.css") } rel="stylesheet" type="text/css"/>
		</head>
		<body class="min-h-screen bg-white text-zinc-900 antialiased">
			<main class="mx-auto max-w-7xl px-6 py-10 lg:px-8">
				@%sContent("overview")
			</main>
		</body>
	</html>
}
`, identifier, identifier, title, identifier)
}

func domainTemplate(name string) string {
	return fmt.Sprintf(`// Package domain contains the business types and rules for the %s module.
package domain

const PView = %q
`, strings.ReplaceAll(name, "-", " "), name+".view")
}

func assetsManifestTemplate() string {
	return `{
  "version": 1,
  "scripts": [],
  "styles": []
}
`
}

func initialUpMigrationTemplate(name string) string {
	return fmt.Sprintf("-- Initial PostgreSQL migration for the %s module.\n-- Add this module's initial tables and indexes below.\n", strings.ReplaceAll(name, "-", " "))
}

func initialDownMigrationTemplate(name string) string {
	return fmt.Sprintf("-- Roll back the initial PostgreSQL migration for the %s module.\n-- Add DROP statements for objects created by 000001_initial.up.sql below.\n", strings.ReplaceAll(name, "-", " "))
}

# Internationalization

The Go UI uses `go-i18n` to translate text rendered by Templ. The locale is resolved from the `goep_locale` cookie, then from `Accept-Language`, and finally defaults to English. The language selector stores a persistent preference and returns to the current page. Datastar continues to receive HTML rendered by Go.

## Organization

- `internal/shared/i18n/` contains the bundle, HTTP middleware, and `T(ctx, messageID)` function available to Templ. It is generic infrastructure and does not register specific modules.
- Each module keeps its JSON catalogs in `addons/<module>/i18n/`.
- Module names and descriptions shown in the module list use the `module.<slug>.name` and `module.<slug>.summary` keys in those catalogs. Each addon therefore owns its translated metadata.
- `internal/modules/i18n/catalog_gen.go` gathers module catalogs and creates the manager used by the app. It is generated with the other module registries.
- The module creation CLI generates an English-only scaffold and does not create translation catalogs. To add translations to a module, create its locale catalogs under `addons/<module>/i18n/`, then run `go generate ./internal/modules/backend` to refresh the central registry.

Each file uses its locale code in the filename (`en.json`, `es.json`), and the keys must match across locales:

```json
{
  "catalog.general.title": { "other": "Catalog" }
}
```

In a template, import `internal/shared/i18n` and translate text by key:

```templ
<h1>{ i18n.T(ctx, "catalog.general.title") }</h1>
```

For sidebar links, set `TitleKey` on `navigation.Item`; keep `Title` as fallback text while the module translation is incomplete. Text without a key keeps its current content.

The `goi18n` CLI is optional; the app only needs the Go library and its message files.

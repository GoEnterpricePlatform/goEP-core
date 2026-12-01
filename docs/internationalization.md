# Internacionalización

La UI Go usa `go-i18n` para traducir textos renderizados por Templ. El idioma se
resuelve por cookie (`goep_locale`), luego por `Accept-Language`, y finalmente
usa inglés. El selector de idioma envía una preferencia persistente y vuelve a
la página actual. Datastar sigue recibiendo HTML ya renderizado por Go.

## Organización

- `internal/shared/i18n/` contiene el bundle, el middleware HTTP y la función
  `T(ctx, messageID)` disponible desde Templ. Es infraestructura genérica y no
  registra módulos concretos.
- Cada módulo mantiene sus catálogos en `addons/<módulo>/i18n/` como JSON.
- El nombre y la descripción que aparecen en la lista de módulos usan las
  claves `module.<slug>.name` y `module.<slug>.summary` de esos mismos
  catálogos. Así, cada addon mantiene sus propios metadatos traducidos.
- `internal/modules/i18n/catalog_gen.go` reúne los catálogos de los módulos y
  crea el manager que usa la app. Es código generado junto al resto de los
  registros de módulos.
- `go run ./cmd/goep create-module ...` genera `i18n/messages.go`, `en.json` y
  `es.json` dentro del nuevo módulo, con claves para las páginas de ejemplo y
  la navegación, además del nombre y la descripción del módulo en ambos
  idiomas. El CLI los solicita si no se pasan con `--name-en`, `--name-es`,
  `--summary-en` y `--summary-es`. Al final regenera el registro central. Si agregas o quitas
  catálogos manualmente, ejecuta `go generate ./internal/modules/backend` para
  actualizarlo y eliminar imports obsoletos.

Cada archivo usa el código de idioma en su nombre (`en.json`, `es.json`) y las
claves deben coincidir entre idiomas:

```json
{
  "catalog.general.title": { "other": "Catálogo" }
}
```

En una plantilla, importa `internal/shared/i18n` y traduce con la clave:

```templ
<h1>{ i18n.T(ctx, "catalog.general.title") }</h1>
```

Para los enlaces del sidebar, agrega `TitleKey` a `navigation.Item`; deja
`Title` como texto de respaldo mientras se completa la traducción del módulo.
Los textos que aún no tengan clave conservan su contenido actual.

El CLI `goi18n` es opcional; la app solo necesita la librería Go y sus archivos
de mensajes.

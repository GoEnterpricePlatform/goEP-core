# Roadmap: Web App Assets Owned by Each Module

## Proposed decision

This requires significant changes. Source files would move from the centralized `addons/web-app/src/ts` directory to the module that uses them, under `addons/<module>/static/`. Supporting this change requires updates to the TypeScript compiler, served output, production file inclusion, and template references.

This proposal covers only the GoEP backend Web App. **Next.js is out of scope.**

Phase 1 establishes the contract described here and makes `go run ./cmd/goep create-module` create its structure. Later phases connect the compiler, template URLs, and production build.

## Current behavior

TypeScript sources are currently in `addons/web-app/src/ts/modules/`. The compiler in [cmd/api/env/dev/ts-compiler/main.go](../cmd/api/env/dev/ts-compiler/main.go) has a manually maintained `entryMap` and generates JavaScript under `addons/web-app/resources/static/js/`.

The Web App serves `/static/` from `addons/web-app/resources/static/`. In development it uses the directory on disk; in production, [resources/static_prod.go](../addons/web-app/resources/static_prod.go) embeds `static/` in the executable with `go:embed`. Templates reference these paths with `resources.StaticPath(...)`.

The TypeScript compiler runs separately. The current `make run` target starts the Go server but does not run that compiler automatically.

## Proposed structure

Each module owns its source and original files:

```text
addons/
└── identity/
    ├── manifest.json
    ├── config/
    ├── domain/
    └── static/
        ├── assets.json       # Entries to compile
        ├── src/
        │   ├── ts/
        │   └── css/
        └── public/           # Images and files that do not need compilation
```

Global resources remain in `addons/web-app/resources/static/`: the favicon, base Web App CSS, and shared libraries. Generated files stay in the module, for example:

```text
addons/identity/static/
├── assets.json
├── src/
├── public/
└── dist/                     # Generated output; do not edit by hand
    ├── js/
    ├── css/
    └── public/

addons/web-app/resources/static/
├── assets/favicon.ico
├── css/app.css               # Base CSS for the entire Web App
└── js/libs/                  # Shared libraries
```

Each module keeps its sources, public resources, and compiled output. The server keeps URLs such as `/static/modules/identity/js/...`: in development it resolves the URL directly to `addons/identity/static/dist/`; in production each addon embeds its own `static/dist/`, and the generated registry in `internal/modules/backend/` gathers those filesystems. The `modules/<module>/` prefix prevents collisions between modules.

### `static/assets.json` contract

Phase 1 defines this initial format:

```json
{
  "version": 1,
  "scripts": [
    "src/ts/validations/index.ts"
  ],
  "styles": [
    "src/css/identity.css"
  ]
}
```

- `version` identifies the asset manifest format.
- `scripts` lists TypeScript entry points, not every file imported by those entry points.
- `styles` lists CSS entry points.
- Paths are relative to `addons/<name>/static/`, use `/`, and must stay within that directory.
- Both arrays can be empty, as they are in the module scaffold.
- Files under `static/public/` are public resources that need no compilation and are copied with their relative paths intact.

Output preserves the file's relative name under `static/dist/`. The URL adds a directory for each module. For example:

| Source | Generated output | Public URL |
| --- | --- | --- |
| `static/src/ts/validations/index.ts` | `addons/identity/static/dist/js/validations/index.js` | `/static/modules/identity/js/validations/index.js` |
| `static/src/css/identity.css` | `addons/identity/static/dist/css/identity.css` | `/static/modules/identity/css/identity.css` |
| `static/public/images/logo.svg` | `addons/identity/static/dist/public/images/logo.svg` | `/static/modules/identity/public/images/logo.svg` |

In the table, output paths are relative to the repository root. In production, `resources.StaticPath(...)` maps the URL to its hashed path.

## Proposed phases

### Phase 1: define the per-module asset contract — implemented

- Standard structure: `addons/<name>/static/{assets.json,src/ts,src/css,public}`.
- Version 1 `assets.json` format with `scripts` and `styles` lists.
- Generated output in `addons/<name>/static/dist/` and URLs under `modules/<name>/`.
- The favicon, base CSS, and shared libraries remain in `web-app/resources/static/`.
- `go run ./cmd/goep create-module` creates the directories, an empty `assets.json`, and an initial UI (simple or dashboard) for a new module. The CLI can place it in Identity's shared sidebar or use it as the module page.

**Result:** the contract and scaffold are defined. The compiler does not yet discover or process these manifests.

### Phase 2: discover and compile assets automatically — implemented

- Replace the manually maintained `entryMap` with TypeScript file discovery in the current legacy directory.
- Scan modules with `static/`, read `assets.json`, and validate its version, extensions, paths, and declared entry files.
- Compile declared TypeScript and CSS to `addons/<name>/static/dist/{js,css}/`.
- Copy `static/public/` to `addons/<name>/static/dist/public/`.
- Report which module or entry caused an error.
- Temporarily keep compiling TypeScript from `addons/web-app/src/ts/` to its current paths so pages keep working before phase 4.

**Result:** adding a module with assets no longer requires editing a global compiler list. Identity sources have not moved yet; that happens in phase 4.

### Phase 3: connect development and production — implemented

- `task run` starts the TypeScript compiler watcher and the development styles/templates process. The development server uses the `dev` build tag and serves generated files from disk.
- The compiler watches declared TypeScript/CSS entries and syncs changes, additions, and removals under `addons/*/static/public/`.
- `task build` prepares generated dependencies before compiling Go, because `go:embed` includes only files present at compile time.
- `task docker:build` prepares those same files before running `docker build`. The Dockerfile only compiles the application and packages the result.
- Keep production hash URLs generated by `hashfs` through `resources.StaticPath(...)`.
- Clean `addons/*/static/dist/` before each generation so files from removed modules or entries are not retained.

**Result:** the same assets and URLs work in development and in the production executable.

#### Comandos

```sh
# Start the development environment (includes the Taskfile watchers).
task run

# Generate Templ, CSS, and TypeScript assets, then build the production binary.
task build

# Generate assets, then build the Docker image.
task docker:build
```

`task docker:build` is the recommended Docker workflow because it generates files on the host before building the image. If you run `docker build` directly, first run `task deps` so `go:embed` can find generated output in the Docker context.

### Phase 4: migrate Identity and update its templates — implemented

- Move Identity's TypeScript validation files to `addons/identity/static/src/ts/validations/` and declare `index.ts` in `addons/identity/static/assets.json`.
- Update the admin sign-in and sign-up pages to use `resources.StaticPath("modules/identity/js/validations/index.js")`.
- Treat browser bundles and files under `static/public/` as public resources. They contain no secrets and do not replace API authorization.
- The static handler serves these files even if the module is disabled; the current lifecycle does not filter `/static/` by module state.

**Result:** editable sources and Identity's asset declaration live with the module, and its pages use the generated output under `modules/identity/`.

## What installing or uninstalling means

Placing sources in `addons/<module>/static/` organizes those files under the module that owns them. It does not make Go load or remove code at runtime.

- Adding or removing a module from the code requires regenerating the backend registry and rebuilding the application.
- Addon assets are included in the production build; the server exposes only files under `dist/`.
- The application lifecycle can enable or disable already compiled modules. Static files are public and are not filtered by that state.
- Asset files are not stored in MongoDB.

## Areas affected

The migration affects several parts of the repository:

| Area | Change |
| --- | --- |
| `cmd/api/env/dev/ts-compiler` | Discover asset manifests and compile each module's assets |
| `go run ./cmd/goep create-module` | Generate a static scaffold for new modules |
| `addons/web-app/resources` | Keep the shared service and embed generated output |
| Templ templates | Update module script, style, and image URLs |
| `Taskfile.yml` and build workflow | Compile assets before building the binary or image |
| Lifecycle | Static assets are public and not filtered by module state |

The Identity migration is an example of the contract for future modules.

## Out of scope

- Assets de Next.js.
- Changing the favicon or removing shared Web App resources.
- Guardar assets en MongoDB.
- Loading Go packages dynamically without rebuilding the executable.

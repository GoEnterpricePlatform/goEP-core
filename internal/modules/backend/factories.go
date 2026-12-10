package backend

// Regenerate module initializers, static assets, migrations, and translation catalogs after changing addons.
//go:generate go run -buildvcs=false ../../../cmd/goep generate-module-registry -addons ../../../addons -out factories_gen.go -assets-out ../assets/static_assets_gen.go -migrations-out ../migrations/migrations_gen.go -i18n-out ../i18n/catalog_gen.go

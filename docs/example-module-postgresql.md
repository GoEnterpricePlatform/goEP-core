# Example: PostgreSQL Module with Tables

This example creates an `inventory` module with a product table.

## 1. Create the module

From the repository root:

```sh
go run ./cmd/goep create-module inventory
```

The CLI asks which database the module will use. PostgreSQL is the first option and the default when you press Enter. You can also choose MongoDB, both databases, or neither. To skip the prompt, pass `--database`, for example `--database postgresql`.

When you choose PostgreSQL (or both databases), the CLI creates this migration directory:

```text
addons/inventory/database/postgresql/migrations/
├── 000001_initial.up.sql
└── 000001_initial.down.sql
```

The files include comments where you can add the initial tables and their rollback. The CLI regenerates the Go embeds and registries when it finishes.

## 2. Declare PostgreSQL

The manifest already declares PostgreSQL when that option is selected:

```json
{
  "name": "inventory",
  "version": "1.0.0",
  "summary": "Inventory management",
  "depends": [],
  "database_providers": ["postgresql"]
}
```

If the module also uses MongoDB, include both providers in the list.

## 3. Complete the initial migration

Edit `000001_initial.up.sql` and add the product table:

```sql
CREATE TABLE tb_inventory_product (
    id         UUID PRIMARY KEY,
    name       VARCHAR(150) NOT NULL,
    stock      INTEGER NOT NULL DEFAULT 0 CHECK (stock >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

In `000001_initial.down.sql`, add the rollback:

```sql
DROP TABLE IF EXISTS tb_inventory_product;
```

Do not edit migrations that have already been applied. To change the table later, add `000002_...up.sql` and its rollback.

## 4. Regenerate the registry

After adding the SQL files, run:

```sh
go generate ./internal/modules/backend
```

This generates the module embed in its `migrations/` directory and adds it to `internal/modules/migrations/migrations_gen.go`. The creation CLI cannot do this in advance because the migrations do not exist yet.

## 5. Apply the migration

Configure `PG_DB_URI` for the target database and run:

```sh
make migrate-up
```

The runner applies core migrations first, followed by `inventory` migrations according to their dependencies. PostgreSQL records progress in `schema_migrations_inventory`.

`go run ./cmd/goep schema` is not needed for this workflow: it only regenerates the reference `schema.sql` bundle and the development reset script; it does not run SQL against the database.

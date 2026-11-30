package postgresql

import (
	"context"
	"fmt"

	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/domain"
	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/port"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ port.PermissionRepo = (*Repository)(nil)

type Repository struct{ Pool *pgxpool.Pool }

func NewPermissionRepo(pool *pgxpool.Pool) *Repository { return &Repository{Pool: pool} }

func (r *Repository) FindAll(ctx context.Context) ([]*domain.Permission, error) {
	rows, err := r.Pool.Query(ctx, `SELECT id::text, name, type FROM tb_identity_permission ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("find all permissions: %w", err)
	}
	defer rows.Close()
	permissions := make([]*domain.Permission, 0)
	for rows.Next() {
		var permission domain.Permission
		if err := rows.Scan(&permission.ID, &permission.Name, &permission.Type); err != nil {
			return nil, fmt.Errorf("scan permission: %w", err)
		}
		permissions = append(permissions, &permission)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate permissions: %w", err)
	}
	return permissions, nil
}

package postgresql

import (
	"context"
	"fmt"

	shared "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/domain"
	"github.com/google/uuid"
)

func (r *Repository) SetPermissions(ctx context.Context, id string, permissionIDs []string) error {
	roleID, err := uuid.Parse(id)
	if err != nil {
		return fmt.Errorf("%w: invalid role ID: %w", shared.ErrIncorrectID, err)
	}
	parsedIDs := make([]uuid.UUID, 0, len(permissionIDs))
	for _, raw := range permissionIDs {
		permissionID, err := uuid.Parse(raw)
		if err != nil {
			return fmt.Errorf("%w: invalid permission ID %q: %w", shared.ErrIncorrectID, raw, err)
		}
		parsedIDs = append(parsedIDs, permissionID)
	}

	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin role permission update: %w", err)
	}
	defer tx.Rollback(ctx)

	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM tb_identity_role WHERE id=$1)`, roleID).Scan(&exists); err != nil {
		return fmt.Errorf("check role before permission update: %w", err)
	}
	if !exists {
		return fmt.Errorf("%w: role not found", shared.ErrNotFound)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM tb_identity_role_permission WHERE role_id=$1`, roleID); err != nil {
		return fmt.Errorf("clear role permissions: %w", err)
	}
	for _, permissionID := range parsedIDs {
		if _, err := tx.Exec(ctx, `INSERT INTO tb_identity_role_permission(role_id,permission_id) VALUES($1,$2)`, roleID, permissionID); err != nil {
			return fmt.Errorf("set role permission: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit role permission update: %w", err)
	}
	return nil
}

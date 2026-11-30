package postgresql

import (
	"context"
	"fmt"
	"time"

	shared "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/domain"
	"github.com/google/uuid"
)

func (r *Repository) UpdateRoles(ctx context.Context, userID string, roleIDs []string, updatedAt time.Time) error {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return fmt.Errorf("%w: invalid user ID: %w", shared.ErrIncorrectID, err)
	}
	parsedRoleIDs := make([]uuid.UUID, 0, len(roleIDs))
	for _, roleID := range roleIDs {
		rid, err := uuid.Parse(roleID)
		if err != nil {
			return fmt.Errorf("%w: invalid role ID: %w", shared.ErrIncorrectID, err)
		}
		parsedRoleIDs = append(parsedRoleIDs, rid)
	}

	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin user role update: %w", err)
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `UPDATE tb_identity_user SET updated_at=$2 WHERE id=$1`, uid, updatedAt)
	if err != nil {
		return fmt.Errorf("update user timestamp: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return shared.ErrNotFound
	}
	if _, err := tx.Exec(ctx, `DELETE FROM tb_identity_user_role WHERE user_id=$1`, uid); err != nil {
		return fmt.Errorf("remove existing user roles: %w", err)
	}
	for _, roleID := range parsedRoleIDs {
		if _, err := tx.Exec(ctx, `INSERT INTO tb_identity_user_role(user_id,role_id) VALUES($1,$2)`, uid, roleID); err != nil {
			return userError("assign user role", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit user role update: %w", err)
	}
	return nil
}

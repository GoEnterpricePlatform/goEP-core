package postgresql

import (
	"context"
	"fmt"
	"time"

	shared "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/domain"
	"github.com/google/uuid"
)

func (r *Repository) UpdateActive(ctx context.Context, userID string, active bool, updatedAt time.Time) error {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return fmt.Errorf("%w: invalid user ID: %w", shared.ErrIncorrectID, err)
	}
	tag, err := r.Pool.Exec(ctx, `UPDATE tb_identity_user SET is_active=$2,updated_at=$3 WHERE id=$1`, uid, active, updatedAt)
	if err != nil {
		return fmt.Errorf("update user active status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return shared.ErrNotFound
	}
	return nil
}

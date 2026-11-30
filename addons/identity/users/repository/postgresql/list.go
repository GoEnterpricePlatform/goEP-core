package postgresql

import (
	"context"
	"fmt"

	userDomain "github.com/GoEnterpricePlatform/goEP-core/addons/identity/users/domain"
	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/users/port"
	shared "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/domain"
	"github.com/google/uuid"
)

func (r *Repository) List(ctx context.Context, filter port.UserFilter) ([]*userDomain.User, int, error) {
	var active any
	if filter.Active != nil {
		active = *filter.Active
	}
	var roleID any
	if filter.RoleID != "" {
		parsed, err := uuid.Parse(filter.RoleID)
		if err != nil {
			return nil, 0, fmt.Errorf("%w: invalid role ID: %w", shared.ErrIncorrectID, err)
		}
		roleID = parsed
	}
	const where = `($1 = '' OR strpos(lower(u.email), lower($1)) > 0)
		AND ($2::boolean IS NULL OR u.is_active = $2)
		AND ($3::uuid IS NULL OR EXISTS (
			SELECT 1 FROM tb_identity_user_role filter_ur
			WHERE filter_ur.user_id = u.id AND filter_ur.role_id = $3
		))`
	var total int
	if err := r.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM tb_identity_user u WHERE `+where, filter.Query, active, roleID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count users: %w", err)
	}
	rows, err := r.Pool.Query(ctx, `SELECT u.id::text,u.email,u.email_verified,u.is_active,u.img_path,u.created_at,u.updated_at,
		COALESCE(array_agg(ur.role_id::text) FILTER (WHERE ur.role_id IS NOT NULL), ARRAY[]::text[])
		FROM tb_identity_user u LEFT JOIN tb_identity_user_role ur ON ur.user_id=u.id
		WHERE `+where+` GROUP BY u.id ORDER BY u.created_at DESC,u.id DESC LIMIT $4 OFFSET $5`, filter.Query, active, roleID, filter.Limit, filter.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()
	users := make([]*userDomain.User, 0)
	for rows.Next() {
		user := &userDomain.User{}
		if err := rows.Scan(&user.ID, &user.Email, &user.EmailVerified, &user.IsActive, &user.ImgPath, &user.CreatedAt, &user.UpdatedAt, &user.RoleIDs); err != nil {
			return nil, 0, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate users: %w", err)
	}
	return users, total, nil
}

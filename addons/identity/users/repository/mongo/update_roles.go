package mongo

import (
	"context"
	"fmt"
	"time"

	shared "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/domain"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func (r *Repository) UpdateRoles(ctx context.Context, userID string, roleIDs []string, updatedAt time.Time) error {
	userObjectID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return fmt.Errorf("%w: invalid user ID: %w", shared.ErrIncorrectID, err)
	}
	roleObjectIDs := make([]bson.ObjectID, 0, len(roleIDs))
	for _, roleID := range roleIDs {
		roleObjectID, err := bson.ObjectIDFromHex(roleID)
		if err != nil {
			return fmt.Errorf("%w: invalid role ID: %w", shared.ErrIncorrectID, err)
		}
		roleObjectIDs = append(roleObjectIDs, roleObjectID)
	}

	result, err := r.Collection.UpdateOne(ctx, bson.M{"_id": userObjectID}, bson.M{"$set": bson.M{"role_ids": roleObjectIDs, "updated_at": updatedAt}})
	if err != nil {
		return fmt.Errorf("update user roles: %w", err)
	}
	if result.MatchedCount == 0 {
		return shared.ErrNotFound
	}
	return nil
}

package mongo

import (
	"context"
	"fmt"
	"time"

	shared "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/domain"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func (r *Repository) UpdateActive(ctx context.Context, userID string, active bool, updatedAt time.Time) error {
	objectID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return fmt.Errorf("%w: invalid user ID: %w", shared.ErrIncorrectID, err)
	}
	result, err := r.Collection.UpdateOne(ctx, bson.M{"_id": objectID}, bson.M{"$set": bson.M{"is_active": active, "updated_at": updatedAt}})
	if err != nil {
		return fmt.Errorf("update user active status: %w", err)
	}
	if result.MatchedCount == 0 {
		return shared.ErrNotFound
	}
	return nil
}

package mongo

import (
	"context"
	"fmt"

	shared "github.com/GoEnterpricePlatform/goEP-core/internal/shared/back/domain"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func (r *Repository) SetPermissions(ctx context.Context, id string, permissionIDs []string) error {
	roleID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("%w: invalid role ID: %w", shared.ErrIncorrectID, err)
	}
	permissionObjectIDs := make([]bson.ObjectID, 0, len(permissionIDs))
	for _, raw := range permissionIDs {
		permissionID, err := bson.ObjectIDFromHex(raw)
		if err != nil {
			return fmt.Errorf("%w: invalid permission ID %q: %w", shared.ErrIncorrectID, raw, err)
		}
		permissionObjectIDs = append(permissionObjectIDs, permissionID)
	}
	result, err := r.Collection.UpdateOne(ctx, bson.M{"_id": roleID}, bson.M{"$set": bson.M{"permission_ids": permissionObjectIDs}})
	if err != nil {
		return fmt.Errorf("set role permissions: %w", err)
	}
	if result.MatchedCount == 0 {
		return shared.ErrNotFound
	}
	return nil
}

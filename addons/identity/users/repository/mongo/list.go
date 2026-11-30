package mongo

import (
	"context"
	"fmt"
	"regexp"

	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/users/domain"
	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/users/model"
	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/users/port"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func (r *Repository) List(ctx context.Context, filter port.UserFilter) ([]*domain.User, int, error) {
	query := bson.D{}
	if filter.Query != "" {
		query = append(query, bson.E{Key: "email", Value: bson.Regex{Pattern: regexp.QuoteMeta(filter.Query), Options: "i"}})
	}
	if filter.Active != nil {
		query = append(query, bson.E{Key: "is_active", Value: *filter.Active})
	}
	if filter.RoleID != "" {
		roleID, err := bson.ObjectIDFromHex(filter.RoleID)
		if err != nil {
			return nil, 0, fmt.Errorf("invalid role ID: %w", err)
		}
		query = append(query, bson.E{Key: "role_ids", Value: roleID})
	}
	total64, err := r.Collection.CountDocuments(ctx, query)
	if err != nil {
		return nil, 0, fmt.Errorf("count users: %w", err)
	}
	cursor, err := r.Collection.Find(ctx, query, options.Find().SetSkip(int64(filter.Offset)).SetLimit(int64(filter.Limit)).SetSort(bson.D{{Key: "created_at", Value: -1}, {Key: "_id", Value: -1}}))
	if err != nil {
		return nil, 0, fmt.Errorf("list users: %w", err)
	}
	defer cursor.Close(ctx)
	users := make([]*domain.User, 0)
	for cursor.Next(ctx) {
		var userModel model.UserNoSqlModel
		if err := cursor.Decode(&userModel); err != nil {
			return nil, 0, fmt.Errorf("decode user: %w", err)
		}
		user := &domain.User{}
		userModel.ToDomain(user)
		users = append(users, user)
	}
	if err := cursor.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate users: %w", err)
	}
	return users, int(total64), nil
}

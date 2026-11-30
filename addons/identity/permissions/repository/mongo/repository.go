package mongo

import (
	"context"
	"fmt"

	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/domain"
	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/model"
	"github.com/GoEnterpricePlatform/goEP-core/addons/identity/permissions/port"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var _ port.PermissionRepo = &Repository{}

type Repository struct {
	Client     *mongo.Client
	Collection *mongo.Collection
}

func NewPermissionRepo(client *mongo.Client, collection *mongo.Collection) *Repository {
	return &Repository{
		Client:     client,
		Collection: collection,
	}
}

func (r *Repository) FindAll(ctx context.Context) ([]*domain.Permission, error) {
	cursor, err := r.Collection.Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "name", Value: 1}}))
	if err != nil {
		return nil, fmt.Errorf("find all permissions: %w", err)
	}
	defer cursor.Close(ctx)
	var documents []*model.PermissionNoSqlModel
	if err := cursor.All(ctx, &documents); err != nil {
		return nil, fmt.Errorf("decode permissions: %w", err)
	}
	return model.ToDomainList(documents), nil
}

package repository

import (
	"context"
	"errors"
	"fmt"
	"github.com/saleh-ghazimoradi/gRPC/internal/domain"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type RocketRepository interface {
	GetRocketById(ctx context.Context, id string) (*domain.Rocket, error)
	CreateRocket(ctx context.Context, rocket *domain.Rocket) (*domain.Rocket, error)
	DeleteRocket(ctx context.Context, id string) error
}

type rocketRepository struct {
	collection *mongo.Collection
}

func (r *rocketRepository) GetRocketById(ctx context.Context, id string) (*domain.Rocket, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}
	var rocket *domain.Rocket
	if err := r.collection.FindOne(ctx, bson.M{"_id": oid}).Decode(&rocket); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, fmt.Errorf("get rocket by id: %w", err)
	}
	return rocket, nil
}

func (r *rocketRepository) CreateRocket(ctx context.Context, rocket *domain.Rocket) (*domain.Rocket, error) {
	result, err := r.collection.InsertOne(ctx, rocket)
	if err != nil {
		return nil, fmt.Errorf("create rocket: %w", err)
	}
	rocket.ID = result.InsertedID.(bson.ObjectID)
	return rocket, nil
}

func (r *rocketRepository) DeleteRocket(ctx context.Context, id string) error {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return err
	}
	if err := r.collection.FindOneAndDelete(ctx, bson.M{"_id": oid}).Err(); err != nil {
		return fmt.Errorf("delete rocket: %w", err)
	}
	return nil
}

func NewRocketRepository(database *mongo.Database, collectionName string) RocketRepository {
	return &rocketRepository{
		collection: database.Collection(collectionName),
	}
}

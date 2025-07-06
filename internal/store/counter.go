package store

import (
	"context"
	"fmt"
	"time"

	"github.com/kamil-koziol/goaturl/internal/model"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type CounterStore interface {
	Get(ctx context.Context, name string) (*model.Counter, error)
	GetAndInc(ctx context.Context, name string) (*model.Counter, error)
}

type MongoCounterStore struct {
	coll *mongo.Collection
}

func (s *MongoCounterStore) Get(ctx context.Context, name string) (*model.Counter, error) {
	filter := bson.D{{Key: "name", Value: name}}

	var result model.Counter
	if err := s.coll.FindOne(ctx, filter).Decode(&result); err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("%w: %w", ResourceNotFound, err)
		}
		return nil, fmt.Errorf("%w: %w", DatabaseError, err)
	}
	return &result, nil
}

func (s *MongoCounterStore) GetAndInc(ctx context.Context, name string) (*model.Counter, error) {
	filter := bson.D{{Key: "name", Value: name}}
	update := bson.D{{Key: "$inc", Value: bson.D{{Key: "count", Value: 1}}}}
	opts := options.FindOneAndUpdate().SetUpsert(true)

	var result model.Counter
	if err := s.coll.FindOneAndUpdate(ctx, filter, update, opts).Decode(&result); err != nil {
		if err == mongo.ErrNoDocuments {
			result = model.Counter{
				Name:  name,
				Count: 0,
			}
			if createErr := s.Create(ctx, &result); createErr != nil {
				return nil, fmt.Errorf("failed to create counter: %w, %w", err, createErr)
			}
		} else {
			return nil, fmt.Errorf("%w: %w", DatabaseError, err)
		}
	}
	return &result, nil
}

func (s *MongoCounterStore) Create(ctx context.Context, counter *model.Counter) error {
	counter.CreatedAt = time.Now().UTC()

	result, err := s.coll.InsertOne(ctx, counter)
	if err != nil {
		return fmt.Errorf("%w: %w", DatabaseError, err)
	}

	if oid, ok := result.InsertedID.(bson.ObjectID); ok {
		counter.ID = oid
	} else {
		return fmt.Errorf("%w: %w", DatabaseError, err)
	}

	return nil
}

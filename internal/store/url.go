package store

import (
	"context"
	"fmt"
	"time"

	"github.com/kamil-koziol/goaturl/internal/model"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type URLStore interface {
	Create(ctx context.Context, url *model.URL) error
	Get(ctx context.Context, source string) (*model.URL, error)
}

type MongoURLStore struct {
	coll *mongo.Collection
}

func (s *MongoURLStore) Create(ctx context.Context, url *model.URL) error {
	url.CreatedAt = time.Now().UTC()

	result, err := s.coll.InsertOne(ctx, url)
	if err != nil {
		return fmt.Errorf("%w: %w", DatabaseError, err)
	}

	if oid, ok := result.InsertedID.(bson.ObjectID); ok {
		url.ID = oid
	} else {
		return fmt.Errorf("%w: %w", DatabaseError, err)
	}

	return nil
}

func (s *MongoURLStore) Get(ctx context.Context, source string) (*model.URL, error) {
	filter := bson.D{{Key: "source", Value: source}}

	var result model.URL
	if err := s.coll.FindOne(ctx, filter).Decode(&result); err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("%w: %w", ResourceNotFound, err)
		}
		return nil, fmt.Errorf("%w: %w", DatabaseError, err)
	}

	return &result, nil
}

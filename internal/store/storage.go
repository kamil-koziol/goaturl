package store

import "go.mongodb.org/mongo-driver/v2/mongo"

type Storage struct {
	URL URLStore
}

func NewStorage(db *mongo.Database) *Storage {
	urlCollection := db.Collection("url")
	storage := Storage{
		URL: &MongoURLStore{
			coll: urlCollection,
		},
	}

	return &storage
}

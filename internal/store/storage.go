package store

import "go.mongodb.org/mongo-driver/v2/mongo"

type Storage struct {
	URL     URLStore
	Counter CounterStore
}

func NewStorage(db *mongo.Database) *Storage {
	urlCollection := db.Collection("url")
	counterCollection := db.Collection("counter")

	storage := Storage{
		URL: &MongoURLStore{
			coll: urlCollection,
		},
		Counter: &MongoCounterStore{
			coll: counterCollection,
		},
	}

	return &storage
}

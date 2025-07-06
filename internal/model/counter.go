package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Counter struct {
	ID    bson.ObjectID `json:"id" bson:"_id,omitempty"`
	Name  string        `bson:"name"`
	Count int           `bson:"count"`

	CreatedAt time.Time `json:"created_at" bson:"created_at"`
}

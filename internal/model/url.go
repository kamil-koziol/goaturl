package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type URL struct {
	ID     bson.ObjectID `json:"id" bson:"_id,omitempty"`
	Source string        `json:"source" bson:"source"`
	Target string        `json:"target" bson:"target"`

	CreatedAt time.Time `json:"created_at" bson:"created_at"`
}

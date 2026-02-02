package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Product struct {
	ID         bson.ObjectID `bson:"_id,omitempty" json:"_id,omitempty"`
	Name       string        `bson:"name" json:"name"`
	Price      float64       `bson:"price" json:"price"`
	Stock      int           `bson:"stock" json:"stock"`
	Created_at time.Time     `bson:"created_at" json:"created_at"`
	Updated_at time.Time     `bson:"updated_at" json:"updated_at"`
}

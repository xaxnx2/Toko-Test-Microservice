package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Orders struct {
	ID         bson.ObjectID `bson:"_id,omitempty" json:"_id,omitempty"`
	User_id    string        `bson:"user_id" json:"user_id"`
	Product_id string        `bson:"product_id" json:"product_id"`
	Quantity   int           `bson:"quantity" json:"quantity"`
	Total      float64       `bson:"total" json:"total"`
	Fufiled    string        `bson:"fufiled" json:"fufiled"`
	Created_at time.Time     `bson:"created_at" json:"created_at"`
	Updated_at time.Time     `bson:"updated_at" json:"updated_at"`
}

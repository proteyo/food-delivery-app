package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Food struct {
	ID         primitive.ObjectID `bson:"_id,omitempty"`
	Title      string             `bson:"title"`
	Price      float64            `bson:"price"`
	CategoryID primitive.ObjectID `bson:"category_id"`
	ImageURL   string             `bson:"image_url"`
}

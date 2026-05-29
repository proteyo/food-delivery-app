package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type CartItem struct {
	ID       primitive.ObjectID `bson:"_id,omitempty"`
	UserID   primitive.ObjectID `bson:"user_id"`
	FoodID   primitive.ObjectID `bson:"food_id"`
	Quantity int                `bson:"quantity"`
}

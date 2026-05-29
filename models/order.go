package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Order struct {
	ID     primitive.ObjectID `bson:"_id,omitempty"`
	UserID primitive.ObjectID `bson:"user_id"`
	Items  []OrderItem        `bson:"items"`
	Total  float64            `bson:"total"`
	Status string             `bson:"status"` // pending, on_the_way, delivered
}

type OrderItem struct {
	FoodID   primitive.ObjectID `bson:"food_id"`
	Title    string             `bson:"title"`
	Price    float64            `bson:"price"`
	Quantity int                `bson:"quantity"`
}

// models/message.go
package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Message struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	OrderID   string             `bson:"order_id"`
	Sender    string             `bson:"sender"` // user / courier
	Content   string             `bson:"content"`
	CreatedAt primitive.DateTime `bson:"created_at"`
}

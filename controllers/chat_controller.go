// controllers/chat_controller.go
package controllers

import (
	"context"
	"food-delivery-app/config"
	"food-delivery-app/models"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// GET /chat/:orderId — страница чата по заказу
func RenderChatPage(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	orderID := c.Params("orderId")
	collection := config.GetCollection("messages")

	cursor, err := collection.Find(ctx, bson.M{"order_id": orderID})
	if err != nil {
		return c.Status(500).SendString("Ошибка при загрузке сообщений")
	}

	var messages []models.Message
	if err := cursor.All(ctx, &messages); err != nil {
		return c.Status(500).SendString("Ошибка при обработке сообщений")
	}

	return c.Render("chat", fiber.Map{
		"OrderID":  orderID,
		"Messages": messages,
	})
}

// POST /chat/:orderId/send — отправка сообщения
func SendChatMessage(c *fiber.Ctx) error {
	orderID := c.Params("orderId")
	sender := c.FormValue("sender") // user / courier
	text := c.FormValue("content")

	if sender == "" || text == "" {
		return c.Status(400).SendString("Поля не могут быть пустыми")
	}

	collection := config.GetCollection("messages")
	msg := models.Message{
		ID:        primitive.NewObjectID(),
		OrderID:   orderID,
		Sender:    sender,
		Content:   text,
		CreatedAt: primitive.NewDateTimeFromTime(time.Now()),
	}

	_, err := collection.InsertOne(context.TODO(), msg)
	if err != nil {
		return c.Status(500).SendString("Не удалось отправить сообщение")
	}

	return c.Redirect("/chat/" + orderID)
}

package controllers

import (
	"context"
	"time"

	"food-delivery-app/config"
	"food-delivery-app/models"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// HTML страница со всеми заказами для курьера
func RenderCourierOrders(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := config.GetCollection("orders")
	cursor, err := collection.Find(ctx, bson.M{})
	if err != nil {
		return c.Status(500).SendString("Не удалось получить заказы")
	}

	var orders []models.Order
	if err := cursor.All(ctx, &orders); err != nil {
		return c.Status(500).SendString("Ошибка при обработке заказов")
	}

	return c.Render("courier_orders", fiber.Map{
		"Title":  "Заказы курьера",
		"Orders": orders,
	})
}

// POST: Обновление статуса заказа (в пути → доставлен)
func UpdateOrderStatus(c *fiber.Ctx) error {
	idStr := c.FormValue("id")
	newStatus := c.FormValue("status")

	if idStr == "" || newStatus == "" {
		return c.Status(400).SendString("Не хватает данных")
	}

	orderID, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		return c.Status(400).SendString("Неверный ID")
	}

	collection := config.GetCollection("orders")
	update := bson.M{"$set": bson.M{"status": newStatus}}
	_, err = collection.UpdateOne(context.TODO(), bson.M{"_id": orderID}, update)
	if err != nil {
		return c.Status(500).SendString("Не удалось обновить статус")
	}

	return c.Redirect("/courier/orders")
}

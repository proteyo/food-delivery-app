package controllers

import (
	"context"
	"time"

	"food-delivery-app/config"
	"food-delivery-app/models"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func RenderOrdersPage(c *fiber.Ctx) error {
	// Получаем JWT токен
	userToken := c.Locals("user")
	if userToken == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	// Преобразуем в *jwt.Token
	token := userToken.(*jwt.Token)
	claims := token.Claims.(jwt.MapClaims)

	userID, err := primitive.ObjectIDFromHex(claims["user_id"].(string))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid user ID")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := config.GetCollection("orders")
	cursor, err := collection.Find(ctx, bson.M{"user_id": userID})
	if err != nil {
		return c.Status(500).SendString("❌ Не удалось получить заказы")
	}

	var orders []models.Order
	if err := cursor.All(ctx, &orders); err != nil {
		return c.Status(500).SendString("❌ Ошибка при обработке заказов")
	}

	return c.Render("orders", fiber.Map{
		"Title":  "Мои заказы",
		"Orders": orders,
	})
}

package controllers

import (
	"context"
	"time"

	"food-delivery-app/config"
	"food-delivery-app/models"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
	"go.mongodb.org/mongo-driver/bson"
)

func RenderAdminPanel(c *fiber.Ctx) error {
	// 🔐 Проверка роли
	token := c.Locals("user")
	claims := token.(*jwt.Token).Claims.(jwt.MapClaims)
	if claims["role"] != "admin" {
		return c.Status(fiber.StatusUnauthorized).SendString("⛔ Доступ только для админа")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	categoryCol := config.GetCollection("categories")
	foodCol := config.GetCollection("foods")

	var categories []models.Category
	var foods []models.Food

	catCursor, err := categoryCol.Find(ctx, bson.M{})
	if err != nil {
		return c.Status(500).SendString("❌ Ошибка при получении категорий")
	}
	catCursor.All(ctx, &categories)

	foodCursor, err := foodCol.Find(ctx, bson.M{})
	if err != nil {
		return c.Status(500).SendString("❌ Ошибка при получении блюд")
	}
	foodCursor.All(ctx, &foods)

	return c.Render("admin_panel", fiber.Map{
		"Title":      "Админ-панель",
		"Categories": categories,
		"Foods":      foods,
	})
}

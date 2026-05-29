// controllers/food_controller.go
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

func GetAllFoods(c *fiber.Ctx) error {
	collection := config.GetCollection("foods")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := collection.Find(ctx, bson.M{})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Cannot fetch foods"})
	}

	var foods []models.Food
	if err := cursor.All(ctx, &foods); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Cannot parse foods"})
	}

	return c.JSON(foods)
}

func CreateFood(c *fiber.Ctx) error {
	var body models.Food
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	body.ID = primitive.NewObjectID()
	_, err := config.GetCollection("foods").InsertOne(context.TODO(), body)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Cannot create food"})
	}

	return c.JSON(fiber.Map{"message": "Food created"})
}

func UpdateFood(c *fiber.Ctx) error {
	id := c.Params("id")
	objID, _ := primitive.ObjectIDFromHex(id)

	var body models.Food
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	update := bson.M{"$set": bson.M{
		"title":       body.Title,
		"price":       body.Price,
		"image_url":   body.ImageURL,
		"category_id": body.CategoryID,
	}}

	_, err := config.GetCollection("foods").UpdateOne(context.TODO(), bson.M{"_id": objID}, update)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Update failed"})
	}

	return c.JSON(fiber.Map{"message": "Food updated"})
}

func DeleteFood(c *fiber.Ctx) error {
	id := c.Params("id")
	objID, _ := primitive.ObjectIDFromHex(id)
	_, err := config.GetCollection("foods").DeleteOne(context.TODO(), bson.M{"_id": objID})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Delete failed"})
	}
	return c.JSON(fiber.Map{"message": "Food deleted"})
}

func RenderFoodPage(c *fiber.Ctx) error {
	collection := config.GetCollection("foods")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := collection.Find(ctx, bson.M{})
	if err != nil {
		return c.Status(500).SendString("Cannot load foods")
	}

	var foods []models.Food
	if err := cursor.All(ctx, &foods); err != nil {
		return c.Status(500).SendString("Failed to parse foods")
	}

	return c.Render("foods", fiber.Map{
		"Title": "Foods",
		"Foods": foods,
	})
}

// HTML-редактирование: GET /foods/edit/:id
func RenderEditFoodPage(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	idParam := c.Params("id")
	foodID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		return c.Status(400).SendString("Неверный ID блюда")
	}

	foodCol := config.GetCollection("foods")
	catCol := config.GetCollection("categories")

	var food models.Food
	err = foodCol.FindOne(ctx, bson.M{"_id": foodID}).Decode(&food)
	if err != nil {
		return c.Status(404).SendString("Блюдо не найдено")
	}

	var categories []models.Category
	cursor, _ := catCol.Find(ctx, bson.M{})
	cursor.All(ctx, &categories)

	return c.Render("edit_food", fiber.Map{
		"Food":       food,
		"Categories": categories,
	})
}

// HTML-редактирование: POST /foods/edit/:id
func HandleFoodUpdate(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	idParam := c.Params("id")
	foodID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		return c.Status(400).SendString("Неверный ID блюда")
	}

	title := c.FormValue("title")
	price := c.FormValue("price")
	image := c.FormValue("image")
	category := c.FormValue("category")

	update := bson.M{
		"title":       title,
		"price":       price,
		"imageurl":    image,
		"category_id": category,
	}

	foodCol := config.GetCollection("foods")
	_, err = foodCol.UpdateOne(ctx, bson.M{"_id": foodID}, bson.M{"$set": update})
	if err != nil {
		return c.Status(500).SendString("Не удалось обновить блюдо")
	}

	return c.Redirect("/admin/panel")
}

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

func GetAllCategories(c *fiber.Ctx) error {
	collection := config.GetCollection("categories")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := collection.Find(ctx, bson.M{})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Cannot fetch categories"})
	}

	var categories []models.Category
	if err := cursor.All(ctx, &categories); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Cannot parse categories"})
	}

	return c.JSON(categories)
}

func CreateCategory(c *fiber.Ctx) error {
	var body models.Category
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	body.ID = primitive.NewObjectID()
	_, err := config.GetCollection("categories").InsertOne(context.TODO(), body)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Cannot create category"})
	}

	return c.JSON(fiber.Map{"message": "Category created"})
}

func UpdateCategory(c *fiber.Ctx) error {
	id := c.Params("id")
	objID, _ := primitive.ObjectIDFromHex(id)

	var body models.Category
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	update := bson.M{"$set": bson.M{"title": body.Title}}
	_, err := config.GetCollection("categories").UpdateOne(context.TODO(), bson.M{"_id": objID}, update)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Update failed"})
	}

	return c.JSON(fiber.Map{"message": "Category updated"})
}

func DeleteCategory(c *fiber.Ctx) error {
	id := c.Params("id")
	objID, _ := primitive.ObjectIDFromHex(id)
	_, err := config.GetCollection("categories").DeleteOne(context.TODO(), bson.M{"_id": objID})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Delete failed"})
	}
	return c.JSON(fiber.Map{"message": "Category deleted"})
}

func RenderCategoryPage(c *fiber.Ctx) error {
	collection := config.GetCollection("categories")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := collection.Find(ctx, bson.M{})
	if err != nil {
		return c.Status(500).SendString("Cannot load categories")
	}

	var categories []models.Category
	if err := cursor.All(ctx, &categories); err != nil {
		return c.Status(500).SendString("Failed to parse categories")
	}

	return c.Render("categories", fiber.Map{
		"Title":      "Categories",
		"Categories": categories,
	})
}

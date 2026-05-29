package controllers

import (
	"context"
	"food-delivery-app/config"
	"food-delivery-app/models"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func AddToCart(c *fiber.Ctx) error {
	user := c.Locals("user").(jwt.MapClaims)
	userID, _ := primitive.ObjectIDFromHex(user["user_id"].(string))

	var item models.CartItem
	if err := c.BodyParser(&item); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	item.ID = primitive.NewObjectID()
	item.UserID = userID
	collection := config.GetCollection("cart")
	_, err := collection.InsertOne(context.TODO(), item)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not add to cart"})
	}
	return c.JSON(fiber.Map{"message": "Added to cart"})
}

func ViewCart(c *fiber.Ctx) error {
	user := c.Locals("user").(jwt.MapClaims)
	userID, _ := primitive.ObjectIDFromHex(user["user_id"].(string))
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := config.GetCollection("cart")
	cursor, err := collection.Find(ctx, bson.M{"user_id": userID})
	if err != nil {
		return c.Status(500).SendString("Cart not found")
	}
	var items []models.CartItem
	if err := cursor.All(ctx, &items); err != nil {
		return c.Status(500).SendString("Cart parse error")
	}

	return c.Render("cart", fiber.Map{
		"Title": "Cart",
		"Items": items,
	})
}

func RemoveFromCart(c *fiber.Ctx) error {
	id := c.FormValue("id")
	objID, _ := primitive.ObjectIDFromHex(id)
	_, err := config.GetCollection("cart").DeleteOne(context.TODO(), bson.M{"_id": objID})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Delete failed"})
	}
	return c.JSON(fiber.Map{"message": "Removed from cart"})
}

func CheckoutOrder(c *fiber.Ctx) error {
	user := c.Locals("user").(jwt.MapClaims)
	userID, _ := primitive.ObjectIDFromHex(user["user_id"].(string))
	ctx := context.TODO()

	cartCollection := config.GetCollection("cart")
	foodCollection := config.GetCollection("foods")
	orderCollection := config.GetCollection("orders")

	cursor, _ := cartCollection.Find(ctx, bson.M{"user_id": userID})
	var cartItems []models.CartItem
	cursor.All(ctx, &cartItems)

	var orderItems []models.OrderItem
	total := 0.0
	for _, ci := range cartItems {
		var food models.Food
		foodCollection.FindOne(ctx, bson.M{"_id": ci.FoodID}).Decode(&food)
		orderItems = append(orderItems, models.OrderItem{
			FoodID:   food.ID,
			Title:    food.Title,
			Price:    food.Price,
			Quantity: ci.Quantity,
		})
		total += food.Price * float64(ci.Quantity)
	}

	order := models.Order{
		ID:     primitive.NewObjectID(),
		UserID: userID,
		Items:  orderItems,
		Total:  total,
		Status: "pending",
	}

	orderCollection.InsertOne(ctx, order)
	cartCollection.DeleteMany(ctx, bson.M{"user_id": userID})
	return c.JSON(fiber.Map{"message": "Order placed!"})
}

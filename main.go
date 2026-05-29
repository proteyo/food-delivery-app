// main.go
package main

import (
	"context"
	"log"
	"os"
	"time"

	"food-delivery-app/config"
	"food-delivery-app/models"
	"food-delivery-app/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/html/v2"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Fatal("❌ Не удалось загрузить .env файл")
	}

	config.ConnectDB()

	ensureAdminUser()

	engine := html.New("./views", ".html")
	engine.AddFunc("add", func(a, b int) int {
		return a + b
	})

	app := fiber.New(fiber.Config{
		Views: engine,
	})
	app.Static("/static", "./static")

	routes.AuthRoutes(app)
	routes.CategoryRoutes(app)
	routes.FoodRoutes(app)
	routes.CartRoutes(app)
	routes.OrderRoutes(app)
	routes.CourierRoutes(app)
	routes.AdminRoutes(app)

	app.Get("/", func(c *fiber.Ctx) error {
		return c.Redirect("/categories/view")
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	log.Println("🚀 Сервер запущен на порту " + port)
	log.Fatal(app.Listen(":" + port))
}

func ensureAdminUser() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	collection := config.GetCollection("users")

	email := "admin@site.com"
	err := collection.FindOne(ctx, bson.M{"email": email}).Err()
	if err == nil {
		log.Println("✅ Админ уже существует")
		return
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		log.Println("❌ Ошибка хэширования пароля:", err)
		return
	}

	admin := models.User{
		ID:        primitive.NewObjectID(),
		FirstName: "Admin",
		LastName:  "Master",
		Email:     email,
		Password:  string(hashed),
		Role:      "admin",
		CreatedAt: time.Now(),
	}

	_, err = collection.InsertOne(ctx, admin)
	if err != nil {
		log.Println("❌ Не удалось создать админа:", err)
	} else {
		log.Println("✅ Админ создан: admin@site.com / admin123 (bcrypt)")
	}
}

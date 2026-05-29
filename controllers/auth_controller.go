package controllers

import (
	"context"
	"os"
	"time"

	"food-delivery-app/config"
	"food-delivery-app/models"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

func RenderRegisterPage(c *fiber.Ctx) error {
	return c.Render("register", fiber.Map{})
}

func HandleRegister(c *fiber.Ctx) error {
	type RegInput struct {
		FirstName string `form:"first_name"`
		LastName  string `form:"last_name"`
		Email     string `form:"email"`
		Password  string `form:"password"`
		Role      string `form:"role"`
	}

	var input RegInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).SendString("Неверные данные формы")
	}

	if input.FirstName == "" || input.LastName == "" || input.Email == "" || input.Password == "" || input.Role == "" {
		return c.Status(400).SendString("Пожалуйста, заполните все поля")
	}

	if input.Role != "user" && input.Role != "courier" {
		return c.Status(400).SendString("Недопустимая роль")
	}

	collection := config.GetCollection("users")
	exists := collection.FindOne(context.TODO(), bson.M{"email": input.Email})
	if exists.Err() == nil {
		return c.Status(400).SendString("Пользователь с таким email уже существует")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(500).SendString("Ошибка шифрования пароля")
	}

	user := models.User{
		ID:        primitive.NewObjectID(),
		FirstName: input.FirstName,
		LastName:  input.LastName,
		Email:     input.Email,
		Password:  string(hashedPassword),
		Role:      input.Role,
		CreatedAt: time.Now(),
	}

	_, err = collection.InsertOne(context.TODO(), user)
	if err != nil {
		return c.Status(500).SendString("Ошибка при сохранении пользователя")
	}

	return c.Redirect("/auth/login")
}

func RenderLoginPage(c *fiber.Ctx) error {
	return c.Render("login", fiber.Map{})
}

func HandleLogin(c *fiber.Ctx) error {
	type LoginInput struct {
		Email    string `form:"email"`
		Password string `form:"password"`
	}

	var input LoginInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).SendString("Ошибка парсинга")
	}

	var user models.User
	err := config.GetCollection("users").FindOne(context.TODO(), bson.M{"email": input.Email}).Decode(&user)
	if err != nil {
		return c.Status(401).SendString("Неверный email или пароль")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password))
	if err != nil {
		return c.Status(401).SendString("Неверный email или пароль")
	}

	claims := jwt.MapClaims{
		"user_id": user.ID.Hex(),
		"email":   user.Email,
		"role":    user.Role,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		return c.Status(500).SendString("Ошибка генерации токена")
	}

	c.Cookie(&fiber.Cookie{
		Name:     "token",
		Value:    signedToken,
		Expires:  time.Now().Add(24 * time.Hour),
		HTTPOnly: true,
		Secure:   false,
		SameSite: "Lax",
	})

	switch user.Role {
	case "user":
		return c.Redirect("/foods/view")
	case "courier":
		return c.Redirect("/courier/orders")
	case "admin":
		return c.Redirect("/admin/panel")
	default:
		return c.Redirect("/")
	}
}

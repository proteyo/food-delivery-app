package routes

import (
	"food-delivery-app/controllers"
	"food-delivery-app/middleware"

	"github.com/gofiber/fiber/v2"
)

func CartRoutes(app *fiber.App) {
	route := app.Group("/cart", middleware.JWTProtected())

	route.Post("/add", controllers.AddToCart)
	route.Get("/view", controllers.ViewCart)
	route.Post("/remove", controllers.RemoveFromCart)
	route.Post("/checkout", controllers.CheckoutOrder)
}

package routes

import (
	"food-delivery-app/controllers"
	"food-delivery-app/middleware"

	"github.com/gofiber/fiber/v2"
)

func OrderRoutes(app *fiber.App) {
	route := app.Group("/orders", middleware.JWTProtected())
	route.Get("/view", controllers.RenderOrdersPage)
}

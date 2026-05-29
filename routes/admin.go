package routes

import (
	"food-delivery-app/controllers"
	"food-delivery-app/middleware"

	"github.com/gofiber/fiber/v2"
)

func AdminRoutes(app *fiber.App) {
	route := app.Group("/admin", middleware.JWTProtected())

	route.Get("/panel", controllers.RenderAdminPanel)
}

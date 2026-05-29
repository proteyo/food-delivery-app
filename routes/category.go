package routes

import (
	"food-delivery-app/controllers"
	"food-delivery-app/middleware"

	"github.com/gofiber/fiber/v2"
)

func CategoryRoutes(app *fiber.App) {
	route := app.Group("/categories")

	route.Get("/", controllers.GetAllCategories)
	route.Post("/", middleware.JWTProtected(), controllers.CreateCategory)
	route.Put("/:id", middleware.JWTProtected(), controllers.UpdateCategory)
	route.Delete("/:id", middleware.JWTProtected(), controllers.DeleteCategory)

	// HTML UI
	route.Get("/view", controllers.RenderCategoryPage)
}

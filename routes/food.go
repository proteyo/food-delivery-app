package routes

import (
	"food-delivery-app/controllers"
	"food-delivery-app/middleware"

	"github.com/gofiber/fiber/v2"
)

func FoodRoutes(app *fiber.App) {
	route := app.Group("/foods")

	route.Get("/", controllers.GetAllFoods)
	route.Post("/", middleware.JWTProtected(), controllers.CreateFood)
	route.Put("/:id", middleware.JWTProtected(), controllers.UpdateFood)
	route.Delete("/:id", middleware.JWTProtected(), controllers.DeleteFood)
	route.Get("/edit/:id", middleware.JWTProtected(), controllers.RenderEditFoodPage)
	route.Post("/edit/:id", middleware.JWTProtected(), controllers.HandleFoodUpdate)
	route.Get("/view", controllers.RenderFoodPage)
}

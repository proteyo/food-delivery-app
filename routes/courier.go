package routes

import (
	"food-delivery-app/controllers"
	"food-delivery-app/middleware"

	"github.com/gofiber/fiber/v2"
)

func CourierRoutes(app *fiber.App) {
	route := app.Group("/courier", middleware.JWTProtected())

	route.Get("/orders", controllers.RenderCourierOrders)
	route.Post("/orders/update", controllers.UpdateOrderStatus)
}

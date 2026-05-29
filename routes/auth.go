// routes/auth.go
package routes

import (
	"food-delivery-app/controllers"

	"github.com/gofiber/fiber/v2"
)

func AuthRoutes(app *fiber.App) {
	route := app.Group("/auth")

	route.Get("/register", controllers.RenderRegisterPage)
	route.Post("/register", controllers.HandleRegister)

	route.Get("/login", controllers.RenderLoginPage)
	route.Post("/login", controllers.HandleLogin)
}

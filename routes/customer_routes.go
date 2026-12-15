package routes

import (
	"pweb2-cpmk4-H1H024060-paket10/app/controllers"

	"github.com/gofiber/fiber/v3"
)

func CustomerRoutes(app *fiber.App) {
	api := app.Group("/api")

	api.Get("/customers", controllers.GetCustomers)
	api.Get("/customers/:id", controllers.GetCustomer)
	api.Post("/customers", controllers.CreateCustomer)
	api.Put("/customers/:id", controllers.UpdateCustomer)
	api.Delete("/customers/:id", controllers.DeleteCustomer)
}
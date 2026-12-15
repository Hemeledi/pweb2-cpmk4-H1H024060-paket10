package routes

import (
	"pweb2-cpmk4-H1H024060-paket10/app/controllers"

	"github.com/gofiber/fiber/v3"
)

func VehicleRoutes(app *fiber.App) {
	api := app.Group("/api")

	api.Get("/vehicles", controllers.GetVehicles)
	api.Get("/vehicles/:id", controllers.GetVehicle)
	api.Post("/vehicles", controllers.CreateVehicle)
	api.Put("/vehicles/:id", controllers.UpdateVehicle)
	api.Delete("/vehicles/:id", controllers.DeleteVehicle)
}
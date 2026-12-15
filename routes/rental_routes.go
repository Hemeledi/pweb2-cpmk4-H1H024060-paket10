package routes

import (
	"pweb2-cpmk4-H1H024060-paket10/app/controllers"

	"github.com/gofiber/fiber/v3"
)

func RentalRoutes(app *fiber.App) {
	api := app.Group("/api")

	api.Get("/rentals", controllers.GetRentals)
	api.Post("/rentals", controllers.CreateRental)
	api.Post("/rentals/:id/return", controllers.ReturnRental)

	// Laporan pendapatan
	api.Get("/reports/revenue", controllers.GetRevenueReport)
}
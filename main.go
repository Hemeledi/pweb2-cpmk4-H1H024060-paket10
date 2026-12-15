package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v3"
	"github.com/joho/godotenv"

	"pweb2-cpmk4-H1H024060-paket10/config"
	"pweb2-cpmk4-H1H024060-paket10/routes"
)

func main() {
	// Membaca konfigurasi dari file .env
	err := godotenv.Load()
	if err != nil {
		log.Println("File .env tidak ditemukan")
	}

	// Menghubungkan aplikasi ke database
	config.ConnectDatabase()

	// Membuat aplikasi Fiber
	app := fiber.New()
	routes.VehicleRoutes(app)
	routes.CustomerRoutes(app)
	routes.RentalRoutes(app)

	// Endpoint utama
	app.Get("/", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"success": true,
			"message": "API Rental Kendaraan berhasil dijalankan",
		})
	})

	// Menjalankan server
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "3000"
	}

	log.Println("Server berjalan pada port", port)
	log.Fatal(app.Listen(":" + port))
}
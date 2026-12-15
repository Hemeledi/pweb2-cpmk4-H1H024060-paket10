package controllers

import (
	"pweb2-cpmk4-H1H024060-paket10/app/models"
	"pweb2-cpmk4-H1H024060-paket10/config"

	"github.com/gofiber/fiber/v3"
)

func GetCustomers(c fiber.Ctx) error {
	var customers []models.Customer

	if err := config.DB.Find(&customers).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Gagal mengambil data pelanggan",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    customers,
	})
}

func GetCustomer(c fiber.Ctx) error {
	id := c.Params("id")

	var customer models.Customer

	if err := config.DB.First(&customer, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{
			"success": false,
			"message": "Pelanggan tidak ditemukan",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    customer,
	})
}

func CreateCustomer(c fiber.Ctx) error {
	var customer models.Customer

	if err := c.Bind().Body(&customer); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Format data tidak valid",
		})
	}

	if customer.Name == "" || customer.Email == "" ||
		customer.Phone == "" || customer.LicenseNumber == "" {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Semua data pelanggan wajib diisi",
		})
	}

	if err := config.DB.Create(&customer).Error; err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Gagal menambahkan pelanggan. Email atau nomor SIM mungkin sudah digunakan",
		})
	}

	return c.Status(201).JSON(fiber.Map{
		"success": true,
		"message": "Pelanggan berhasil ditambahkan",
		"data":    customer,
	})
}

func UpdateCustomer(c fiber.Ctx) error {
	id := c.Params("id")

	var customer models.Customer

	if err := config.DB.First(&customer, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{
			"success": false,
			"message": "Pelanggan tidak ditemukan",
		})
	}

	var input models.Customer

	if err := c.Bind().Body(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Format data tidak valid",
		})
	}

	if input.Name == "" || input.Email == "" ||
		input.Phone == "" || input.LicenseNumber == "" {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Semua data pelanggan wajib diisi",
		})
	}

	customer.Name = input.Name
	customer.Email = input.Email
	customer.Phone = input.Phone
	customer.LicenseNumber = input.LicenseNumber

	if err := config.DB.Save(&customer).Error; err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Gagal memperbarui pelanggan",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Pelanggan berhasil diperbarui",
		"data":    customer,
	})
}

func DeleteCustomer(c fiber.Ctx) error {
	id := c.Params("id")

	var customer models.Customer

	if err := config.DB.First(&customer, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{
			"success": false,
			"message": "Pelanggan tidak ditemukan",
		})
	}

	if err := config.DB.Delete(&customer).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Gagal menghapus pelanggan",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Pelanggan berhasil dihapus",
	})
}
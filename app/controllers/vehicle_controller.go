package controllers

import (
	"regexp"
	"strconv"
	"strings"

	"pweb2-cpmk4-H1H024060-paket10/app/models"
	"pweb2-cpmk4-H1H024060-paket10/config"

	"github.com/gofiber/fiber/v3"
)

// Memvalidasi format nomor polisi kendaraan Indonesia.
func isValidPlateNumber(plate string) bool {
	plate = strings.ToUpper(strings.TrimSpace(plate))

	pattern := `^[A-Z]{1,2}\s[0-9]{1,4}\s[A-Z]{1,3}$`

	matched, err := regexp.MatchString(pattern, plate)
	return err == nil && matched
}

// Mengambil seluruh kendaraan dengan filter opsional.
func GetVehicles(c fiber.Ctx) error {
	var vehicles []models.Vehicle

	query := config.DB.Model(&models.Vehicle{})

	// Filter berdasarkan tipe kendaraan.
	if tipe := c.Query("tipe"); tipe != "" {
		query = query.Where("type = ?", tipe)
	}

	// Filter berdasarkan status kendaraan.
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	// Filter berdasarkan tarif maksimal.
	if maxTarif := c.Query("max_tarif"); maxTarif != "" {
		tarif, err := strconv.ParseInt(maxTarif, 10, 64)

		if err != nil || tarif < 0 {
			return c.Status(400).JSON(fiber.Map{
				"success": false,
				"message": "Parameter max_tarif tidak valid",
			})
		}

		query = query.Where("daily_rate <= ?", tarif)
	}

	if err := query.Find(&vehicles).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Gagal mengambil data kendaraan",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    vehicles,
	})
}

// Mengambil detail satu kendaraan berdasarkan ID.
func GetVehicle(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))

	if err != nil || id <= 0 {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "ID kendaraan tidak valid",
		})
	}

	var vehicle models.Vehicle

	if result := config.DB.First(&vehicle, id); result.Error != nil {
		return c.Status(404).JSON(fiber.Map{
			"success": false,
			"message": "Kendaraan tidak ditemukan",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    vehicle,
	})
}

// Menambahkan kendaraan baru.
func CreateVehicle(c fiber.Ctx) error {
	var vehicle models.Vehicle

	if err := c.Bind().Body(&vehicle); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Format data tidak valid",
		})
	}

	vehicle.PlateNumber = strings.ToUpper(
		strings.TrimSpace(vehicle.PlateNumber),
	)

	if vehicle.Name == "" || vehicle.Type == "" ||
		vehicle.PlateNumber == "" || vehicle.DailyRate <= 0 {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Semua data kendaraan wajib diisi dan tarif harus lebih dari 0",
		})
	}

	if !isValidPlateNumber(vehicle.PlateNumber) {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Format nomor polisi tidak valid. Contoh: R 1234 AB",
		})
	}

	if vehicle.Status == "" {
		vehicle.Status = "available"
	}

	if result := config.DB.Create(&vehicle); result.Error != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Gagal menambahkan kendaraan. Nomor polisi mungkin sudah digunakan.",
		})
	}

	return c.Status(201).JSON(fiber.Map{
		"success": true,
		"message": "Kendaraan berhasil ditambahkan",
		"data":    vehicle,
	})
}

// Memperbarui data kendaraan.
func UpdateVehicle(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))

	if err != nil || id <= 0 {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "ID kendaraan tidak valid",
		})
	}

	var vehicle models.Vehicle

	if result := config.DB.First(&vehicle, id); result.Error != nil {
		return c.Status(404).JSON(fiber.Map{
			"success": false,
			"message": "Kendaraan tidak ditemukan",
		})
	}

	var input models.Vehicle

	if err := c.Bind().Body(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Format data tidak valid",
		})
	}

	input.PlateNumber = strings.ToUpper(
		strings.TrimSpace(input.PlateNumber),
	)

	if input.Name == "" || input.Type == "" ||
		input.PlateNumber == "" || input.DailyRate <= 0 {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Data kendaraan tidak lengkap",
		})
	}

	if !isValidPlateNumber(input.PlateNumber) {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Format nomor polisi tidak valid. Contoh: R 1234 AB",
		})
	}

	vehicle.Name = input.Name
	vehicle.Type = input.Type
	vehicle.PlateNumber = input.PlateNumber
	vehicle.DailyRate = input.DailyRate

	if input.Status != "" {
		vehicle.Status = input.Status
	}

	if result := config.DB.Save(&vehicle); result.Error != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Gagal memperbarui kendaraan. Nomor polisi mungkin sudah digunakan.",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Kendaraan berhasil diperbarui",
		"data":    vehicle,
	})
}

// Menghapus kendaraan.
func DeleteVehicle(c fiber.Ctx) error {
	id := c.Params("id")

	var vehicle models.Vehicle

	if result := config.DB.First(&vehicle, id); result.Error != nil {
		return c.Status(404).JSON(fiber.Map{
			"success": false,
			"message": "Kendaraan tidak ditemukan",
		})
	}

	if result := config.DB.Delete(&vehicle); result.Error != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Gagal menghapus kendaraan",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Kendaraan berhasil dihapus",
	})
}

package controllers

import (
	"time"

	"pweb2-cpmk4-H1H024060-paket10/app/models"
	"pweb2-cpmk4-H1H024060-paket10/config"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type RentalRequest struct {
	VehicleID  uint   `json:"vehicle_id"`
	CustomerID uint   `json:"customer_id"`
	StartDate  string `json:"start_date"`
	EndDate    string `json:"end_date"`
}

func GetRentals(c fiber.Ctx) error {
	var rentals []models.Rental

	query := config.DB.Preload("Vehicle").
		Preload("Customer")

	// Filter berdasarkan status rental.
	if status := strings.ToLower(strings.TrimSpace(c.Query("status"))); status != "" {
		if status != "active" && status != "completed" {
			return c.Status(400).JSON(fiber.Map{
				"success": false,
				"message": "Status rental tidak valid. Gunakan active atau completed",
			})
		}

		query = query.Where("status = ?", status)
	}

	if err := query.Find(&rentals).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Gagal mengambil data rental",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    rentals,
	})
}

func CreateRental(c fiber.Ctx) error {
	var input RentalRequest

	if err := c.Bind().Body(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Format data tidak valid",
		})
	}

	if input.VehicleID == 0 || input.CustomerID == 0 ||
		input.StartDate == "" || input.EndDate == "" {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Semua data rental wajib diisi",
		})
	}

	startDate, err := time.Parse("2006-01-02", input.StartDate)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Format tanggal mulai harus YYYY-MM-DD",
		})
	}

	endDate, err := time.Parse("2006-01-02", input.EndDate)
	if err != nil || !endDate.After(startDate) {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Tanggal selesai harus setelah tanggal mulai",
		})
	}

	var rental models.Rental

	err = config.DB.Transaction(func(tx *gorm.DB) error {
		var vehicle models.Vehicle

		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&vehicle, input.VehicleID).Error; err != nil {
			return err
		}

		if vehicle.Status != "available" {
			return gorm.ErrRecordNotFound
		}

		var customer models.Customer
		if err := tx.First(&customer, input.CustomerID).Error; err != nil {
			return err
		}

		// Memeriksa bentrok jadwal penyewaan.
		var count int64

		err := tx.Model(&models.Rental{}).
			Where(
				"vehicle_id = ? AND status = ? AND start_date < ? AND end_date > ?",
				input.VehicleID,
				"active",
				endDate,
				startDate,
			).
			Count(&count).Error

		if err != nil {
			return err
		}

		if count > 0 {
			return gorm.ErrDuplicatedKey
		}

		// Menghitung biaya berdasarkan durasi hari.
		days := int64(endDate.Sub(startDate).Hours() / 24)
		totalCost := days * vehicle.DailyRate

		rental = models.Rental{
			VehicleID:  vehicle.ID,
			CustomerID: customer.ID,
			StartDate:  startDate,
			EndDate:    endDate,
			TotalCost:  totalCost,
			Status:     "active",
		}

		if err := tx.Create(&rental).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Rental gagal dibuat. Periksa kendaraan, pelanggan, status, atau jadwal penyewaan.",
		})
	}

	// Memuat kembali data kendaraan dan pelanggan.
	config.DB.Preload("Vehicle").
		Preload("Customer").
		First(&rental, rental.ID)

	return c.Status(201).JSON(fiber.Map{
		"success": true,
		"message": "Rental berhasil dibuat",
		"data":    rental,
	})
}

func ReturnRental(c fiber.Ctx) error {
	id := c.Params("id")

	var rental models.Rental

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.First(&rental, id).Error; err != nil {
			return err
		}

		if rental.Status != "active" {
			return gorm.ErrRecordNotFound
		}

		// SIMULASI TANGGAL UNTUK PENGUJIAN DENDA
		now := time.Now()

		// Mengambil tanggal hari ini tanpa komponen jam.
		actualReturn := time.Date(
			now.Year(), now.Month(), now.Day(),
			0, 0, 0, 0, time.UTC,
		)

		// Memastikan kendaraan sudah memasuki masa sewa.
		rentalStart := time.Date(
			rental.StartDate.Year(),
			rental.StartDate.Month(),
			rental.StartDate.Day(),
			0, 0, 0, 0, time.UTC,
		)

		if actualReturn.Before(rentalStart) {
			return gorm.ErrInvalidData
		}

		var vehicle models.Vehicle

		if err := tx.First(&vehicle, rental.VehicleID).Error; err != nil {
			return err
		}

		// Menghitung keterlambatan dalam hari.
		var lateDays int64

		if actualReturn.After(rental.EndDate) {
			lateDays = int64(
				actualReturn.Sub(rental.EndDate).Hours() / 24,
			)
		}

		// Denda sebesar 150% tarif harian.
		lateFee := lateDays * vehicle.DailyRate * 150 / 100

		rental.ActualReturnDate = &actualReturn
		rental.LateFee = lateFee
		rental.Status = "completed"

		if err := tx.Save(&rental).Error; err != nil {
			return err
		}

		vehicle.Status = "available"

		if err := tx.Save(&vehicle).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Pengembalian gagal. Rental belum memasuki masa sewa, tidak ditemukan, atau sudah selesai.",
		})
	}

	config.DB.Preload("Vehicle").
		Preload("Customer").
		First(&rental, rental.ID)

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Kendaraan berhasil dikembalikan",
		"data":    rental,
	})
}

type RevenueReport struct {
	VehicleType  string `json:"vehicle_type"`
	TotalRentals int64  `json:"total_rentals"`
	TotalRevenue int64  `json:"total_revenue"`
}

func GetRevenueReport(c fiber.Ctx) error {
	var reports []RevenueReport

	query := config.DB.Table("rentals").
		Select(`
			vehicles.type AS vehicle_type,
			COUNT(rentals.id) AS total_rentals,
			COALESCE(SUM(rentals.total_cost + rentals.late_fee), 0) AS total_revenue
		`).
		Joins("JOIN vehicles ON vehicles.id = rentals.vehicle_id").
		Where("rentals.status = ?", "completed")

	dari := c.Query("dari")
	sampai := c.Query("sampai")

	if dari != "" {
		if _, err := time.Parse("2006-01-02", dari); err != nil {
			return c.Status(400).JSON(fiber.Map{
				"success": false,
				"message": "Format tanggal dari harus YYYY-MM-DD",
			})
		}
		query = query.Where("DATE(rentals.actual_return_date) >= ?", dari)
	}

	if sampai != "" {
		if _, err := time.Parse("2006-01-02", sampai); err != nil {
			return c.Status(400).JSON(fiber.Map{
				"success": false,
				"message": "Format tanggal sampai harus YYYY-MM-DD",
			})
		}
		query = query.Where("DATE(rentals.actual_return_date) <= ?", sampai)
	}

	if dari != "" && sampai != "" && sampai < dari {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Tanggal sampai tidak boleh sebelum tanggal dari",
		})
	}

	err := query.Group("vehicles.type").Scan(&reports).Error
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Gagal membuat laporan pendapatan",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Laporan pendapatan berhasil diambil",
		"data":    reports,
	})
}

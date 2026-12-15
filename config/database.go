package config

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"pweb2-cpmk4-H1H024060-paket10/app/models"
)

var DB *gorm.DB

func ConnectDatabase() {
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Koneksi database gagal:", err)
	}

	DB = database
	log.Println("Database MySQL berhasil terhubung!")

	// Migrasi tabel otomatis
	err = DB.AutoMigrate(
		&models.Vehicle{},
		&models.Customer{},
		&models.Rental{},
	)

	if err != nil {
		log.Fatal("Migrasi database gagal:", err)
	}

	log.Println("Migrasi tabel berhasil!")
}
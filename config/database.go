package config

import (
	"fmt"
	"log"
	"os"

	"digital-library-api/models"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	// 1. Load file .env
	err := godotenv.Load()
	if err != nil {
		log.Println("Peringatan: File .env tidak ditemukan, menggunakan environment variabel sistem")
	}

	// 2. Baca konfigurasi dari .env
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbName := os.Getenv("DB_NAME")

	// 3. Format DSN (Data Source Name) untuk MySQL
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		dbUser, dbPassword, dbHost, dbPort, dbName)

	// 4. Koneksi ke Database menggunakan GORM
	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Gagal terhubung ke database: ", err)
	}

	log.Println("Berhasil terhubung ke database MySQL!")

	// 5. Auto Migrate (Membuat tabel otomatis berdasarkan Struct di folder models)
	err = database.AutoMigrate(&models.User{}, &models.Book{}, &models.Loan{})
	if err != nil {
		log.Fatal("Gagal melakukan auto migration: ", err)
	}

	log.Println("Auto migration selesai. Tabel users, books, dan loans siap!")

	DB = database
}
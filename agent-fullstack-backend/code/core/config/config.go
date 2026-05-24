package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitConfig() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		dbName = "backend.db"
	}

	var errDB error
	DB, errDB = gorm.Open(sqlite.Open(dbName), &gorm.Config{})
	if errDB != nil {
		log.Fatal("Failed to connect to database: ", errDB)
	}

	log.Println("Database connection established")
}

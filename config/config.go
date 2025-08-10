package config

import (
	"cms-api/models"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitDB() *gorm.DB {
	// Load .env file if present (only in dev/test, for prod set env vars)
	_ = godotenv.Load()

	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	sslmode := os.Getenv("DB_SSLMODE")

	// Check for missing ENV
	missingEnv := false
	for k, v := range map[string]string{
		"DB_HOST":     host,
		"DB_PORT":     port,
		"DB_USER":     user,
		"DB_PASSWORD": password,
		"DB_NAME":     dbname,
		"DB_SSLMODE":  sslmode,
	} {
		if v == "" {
			log.Printf("Environment variable %s is not set", k)
			missingEnv = true
		}
	}
	if missingEnv {
		log.Fatal("Please set all required environment variables for database connection.")
	}

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		host, user, password, dbname, port, sslmode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Panic("failed to connect database: " + err.Error())
	}
	// Migrate
	if err := db.AutoMigrate(&models.User{}, &models.Article{}, &models.ArticleVersion{}, &models.Tag{}); err != nil {
		log.Panic("failed to migrate database: " + err.Error())
	}
	return db
}

package main

import (
	"cms-api/config"
	"cms-api/models"
	"fmt"
	"os"
)

func main() {
	db := config.InitDB()
	if err := db.AutoMigrate(
		&models.User{},
		&models.Tag{},
		&models.Article{},
		&models.ArticleVersion{},
	); err != nil {
		fmt.Println("Migration failed:", err)
		os.Exit(1)
	}
	fmt.Println("Migration completed successfully.")
}

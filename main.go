package main

import (
	"cms-api/config"
	"cms-api/routes"
)

func main() {
	db := config.InitDB()
	router := routes.SetupRouter(db)
	router.Run(":8080")
}

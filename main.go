package main

import (
	"api-assignment/config"
	"api-assignment/models"
	"api-assignment/routes"
	"api-assignment/seed"

	"github.com/gin-gonic/gin"
)

func main() {

	config.ConnectDatabase()
	seed.SeedDatabase()
	if err := config.DB.AutoMigrate(&models.Movie{}, &models.Credit{}, &models.Rating{}, &models.User{}); err != nil {
		panic("failed to migrate database")
	}

	// Keep sequence aligned when the database has been seeded with explicit IDs.
	config.DB.Exec(`SELECT setval(pg_get_serial_sequence('movies', 'id'), COALESCE((SELECT MAX(id) FROM movies), 0) + 1, false)`)

	r := gin.Default()
	routes.SetupRouter(r)

	r.Run(":8080")
}

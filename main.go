package main

import (
	"api-assignment/config"
	"api-assignment/models"
	"api-assignment/routes"
	"api-assignment/seed"
	"log"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Connect to database
	config.ConnectDatabase()

	// Seed database
	seed.SeedDatabase()


	// Migrate database
	if err := config.DB.AutoMigrate(&models.Movie{}, &models.Credit{}, &models.Rating{}, &models.User{}); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	// Fix sequences safely
	if err := config.DB.Exec(`SELECT setval(pg_get_serial_sequence('movies', 'id'), COALESCE((SELECT MAX(id) FROM movies), 0) + 1, false)`).Error; err != nil {
		log.Printf("warning: could not set movie sequence: %v", err)
	}

	// Start Gin
	r := gin.Default()
	routes.SetupRouter(r)

	log.Printf("Server starting on port %s...", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}

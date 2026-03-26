// @title Movie API
// @version 1.0
// @description This is my Movie API for the course 1DV027 at LNU.
// @host https://cu2145.camp.lnu.se
// @BasePath /

package main

import (
	"api-assignment/config"
	"api-assignment/models"
	"api-assignment/routes"
	"api-assignment/seed"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "api-assignment/docs"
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

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	routes.SetupRouter(r)

	log.Printf("Server starting on port %s...", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}

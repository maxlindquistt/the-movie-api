package main

import (
	"api-assignment/config"
	"api-assignment/models"
	"api-assignment/routes"

	"github.com/gin-gonic/gin"
)

func main() {

	config.ConnectDatabase()
	if err := config.DB.AutoMigrate(&models.User{}); err != nil {
		panic("failed to migrate users table")
	}

	r := gin.Default()
	routes.SetupRouter(r)

	r.Run(":8080")
}

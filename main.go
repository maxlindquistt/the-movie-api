package main

import (
	"api-assignment/config"
	"api-assignment/models"

	"github.com/gin-gonic/gin"
)

func main() {

	config.ConnectDatabase()
	config.DB.AutoMigrate(&models.Movie{})

	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	r.Run(":8080")
}

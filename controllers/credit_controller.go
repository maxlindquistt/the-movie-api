package controllers

import (
	"net/http"

	"api-assignment/config"
	"api-assignment/models"

	"github.com/gin-gonic/gin"
)

func GetCredits(c *gin.Context) {
	var credits []models.Credit
	config.DB.Limit(50).Find(&credits) // optional pagination
	c.JSON(http.StatusOK, credits)
}

func GetCreditsByMovieID(c *gin.Context) {
	movieID := c.Param("id")
	var credit models.Credit
	if err := config.DB.First(&credit, movieID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Credits not found"})
		return
	}
	c.JSON(http.StatusOK, credit)
}

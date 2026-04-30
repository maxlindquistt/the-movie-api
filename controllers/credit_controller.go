package controllers

import (
	"net/http"

	"api-assignment/config"
	"api-assignment/models"

	"github.com/gin-gonic/gin"
)

// GetCredits godoc
// @Summary List credits
// @Description Get a list of credits (limited to 50)
// @Tags credits
// @Produce json
// @Success 200 {array} models.Credit
// @Router /credits [get]
func GetCredits(c *gin.Context) {
	var credits []models.Credit
	config.DB.Limit(50).Find(&credits) // optional pagination
	c.JSON(http.StatusOK, credits)
}

// GetCreditsByMovieID godoc
// @Summary Get credits by movie ID
// @Description Get credits for a specific movie ID
// @Tags credits
// @Produce json
// @Param id path int true "Movie ID"
// @Success 200 {object} models.Credit
// @Failure 404 {object} map[string]interface{}
// @Router /credits/{id} [get]
func GetCreditsByMovieID(c *gin.Context) {
	movieID := c.Param("id")
	var credit models.Credit
	if err := config.DB.First(&credit, movieID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Credits not found"})
		return
	}
	c.JSON(http.StatusOK, credit)
}

package controllers

import (
	"net/http"
	"strconv"

	"api-assignment/config"
	"api-assignment/models"

	"github.com/gin-gonic/gin"
)

// GetRatings godoc
// @Summary List ratings
// @Description Get a paginated list of ratings with optional movieId/userId filters
// @Tags ratings
// @Produce json
// @Param movieId query int false "Filter by movie ID"
// @Param userId query int false "Filter by user ID"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(20)
// @Success 200 {array} models.Rating
// @Router /ratings [get]
func GetRatings(c *gin.Context) {
	var ratings []models.Rating
	db := config.DB

	// Optional filtering by movieId or userId
	if movieId := c.Query("movieId"); movieId != "" {
		db = db.Where("movie_id = ?", movieId)
	}
	if userId := c.Query("userId"); userId != "" {
		db = db.Where("user_id = ?", userId)
	}

	// Pagination
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset := (page - 1) * limit

	db.Limit(limit).Offset(offset).Find(&ratings)
	c.JSON(http.StatusOK, ratings)
}

// GetRatingByID godoc
// @Summary Get rating by ID
// @Description Get a single rating by ID
// @Tags ratings
// @Produce json
// @Param id path int true "Rating ID"
// @Success 200 {object} models.Rating
// @Failure 404 {object} map[string]interface{}
// @Router /ratings/{id} [get]
func GetRatingByID(c *gin.Context) {
	id := c.Param("id")
	var rating models.Rating
	if err := config.DB.First(&rating, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Rating not found"})
		return
	}
	c.JSON(http.StatusOK, rating)
}

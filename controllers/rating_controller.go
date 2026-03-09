package controllers

import (
	"net/http"
	"strconv"

	"api-assignment/config"
	"api-assignment/models"

	"github.com/gin-gonic/gin"
)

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

func GetRatingByID(c *gin.Context) {
	id := c.Param("id")
	var rating models.Rating
	if err := config.DB.First(&rating, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Rating not found"})
		return
	}
	c.JSON(http.StatusOK, rating)
}

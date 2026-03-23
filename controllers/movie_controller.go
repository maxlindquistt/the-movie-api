package controllers

import (
	"net/http"
	"strconv"

	"api-assignment/config"
	"api-assignment/models"

	"github.com/gin-gonic/gin"
)

func GetMovies(c *gin.Context) {
	var movies []models.Movie
	db := config.DB

	// Pagination
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset := (page - 1) * limit

	query := db.Limit(limit).Offset(offset)

	// Filtering
	if title := c.Query("title"); title != "" {
		query = query.Where("title ILIKE ?", "%"+title+"%")
	}

	query.Find(&movies)

	// Add HATEOAS links
	response := []gin.H{}
	for _, m := range movies {
		response = append(response, gin.H{
			"movie": m,
			"links": []gin.H{
				{"rel": "self", "href": "/movies/" + strconv.Itoa(m.ID)},
				{"rel": "ratings", "href": "/ratings?movieId=" + strconv.Itoa(m.ID)},
				{"rel": "credits", "href": "/credits/" + strconv.Itoa(m.ID)},
			},
		})
	}

	response = append(response, gin.H{
		"pages": []gin.H{
			{"rel": "next", "href": "/movies?page=" + strconv.Itoa(page+1) + "&limit=" + strconv.Itoa(limit)},
			{"rel": "prev", "href": "/movies?page=" + strconv.Itoa(page-1) + "&limit=" + strconv.Itoa(limit)},
		},
	})

	response = append(response, gin.H{
		"count": len(movies),
	})

	c.JSON(http.StatusOK, response)
}

func GetMovieByID(c *gin.Context) {
	id := c.Param("id")
	var movie models.Movie
	if err := config.DB.First(&movie, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Movie not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"movie": movie,
		"links": []gin.H{
			{"rel": "ratings", "href": "/ratings?movieId=" + id},
			{"rel": "credits", "href": "/credits/" + id},
		},
	})
}

func CreateMovie(c *gin.Context) {
	var movie models.Movie
	if err := c.ShouldBindJSON(&movie); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	config.DB.Create(&movie)
	c.JSON(http.StatusCreated, movie)
}

func UpdateMovie(c *gin.Context) {
	id := c.Param("id")
	var movie models.Movie
	if err := config.DB.First(&movie, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Movie not found"})
		return
	}
	if err := c.ShouldBindJSON(&movie); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	config.DB.Save(&movie)
	c.JSON(http.StatusOK, movie)
}

func DeleteMovie(c *gin.Context) {
	id := c.Param("id")
	if err := config.DB.Delete(&models.Movie{}, id).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Movie deleted"})
}

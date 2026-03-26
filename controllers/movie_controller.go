package controllers

import (
	"net/http"
	"strconv"
	"strings"

	"api-assignment/config"
	"api-assignment/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GetMovies godoc
// @Summary List movies
// @Description Get a paginated list of movies with optional filters
// @Tags movies
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(20)
// @Param title query string false "Filter by title"
// @Param genre query string false "Filter by genre"
// @Param language query string false "Filter by original language"
// @Param release_year query string false "Filter by release year (YYYY)"
// @Success 200 {array} map[string]interface{}
// @Router /movies [get]
func GetMovies(c *gin.Context) {
	var movies []models.Movie
	db := config.DB

	// Pagination
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset := (page - 1) * limit

	query := db.Limit(limit).Offset(offset)

	// Filtering
	type FilterRule struct {
		Apply func(*gorm.DB, string) *gorm.DB
	}

	var filterRules = map[string]FilterRule{
		"title": {
			Apply: func(db *gorm.DB, v string) *gorm.DB {
				return db.Where("title ILIKE ?", "%"+v+"%")
			},
		},
		"genre": {
			Apply: func(db *gorm.DB, v string) *gorm.DB {
				v = strings.ToLower(strings.TrimSpace(v))
				return db.Where(
					"LOWER(genres) LIKE ? OR LOWER(genres) LIKE ?",
					"%\"name\": \""+v+"\"%",
					"%'name': '"+v+"'%",
				)
			},
		},
		"language": {
			Apply: func(db *gorm.DB, v string) *gorm.DB {
				return db.Where("original_language = ?", v)
			},
		},
		"release_year": {
			Apply: func(db *gorm.DB, v string) *gorm.DB {
				return db.Where("release_date LIKE ?", v+"%")
			},
		},
	}

	for key, values := range c.Request.URL.Query() {
		if len(values) == 0 || values[0] == "" {
			continue
		}
		if rule, ok := filterRules[key]; ok {
			query = rule.Apply(query, values[0])
		}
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

// GetMovieByID godoc
// @Summary Get movie by ID
// @Description Get one movie and related links
// @Tags movies
// @Produce json
// @Param id path int true "Movie ID"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /movies/{id} [get]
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

// CreateMovie godoc
// @Summary Create movie
// @Description Create a new movie record (requires JWT)
// @Tags movies
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body models.Movie true "Movie payload"
// @Success 201 {object} models.Movie
// @Failure 400 {object} map[string]interface{}
// @Router /movies [post]
func CreateMovie(c *gin.Context) {
	var movie models.Movie
	if err := c.ShouldBindJSON(&movie); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Always let DB generate the primary key.
	movie.ID = 0
	if err := config.DB.Omit("ID").Create(&movie).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, movie)
}

// UpdateMovie godoc
// @Summary Update movie
// @Description Update an existing movie by ID (requires JWT)
// @Tags movies
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Movie ID"
// @Param payload body models.Movie true "Movie payload"
// @Success 200 {object} models.Movie
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /movies/{id} [put]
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

// DeleteMovie godoc
// @Summary Delete movie
// @Description Delete a movie by ID (requires JWT)
// @Tags movies
// @Produce json
// @Security BearerAuth
// @Param id path int true "Movie ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Router /movies/{id} [delete]
func DeleteMovie(c *gin.Context) {
	id := c.Param("id")
	if err := config.DB.Delete(&models.Movie{}, id).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Movie deleted"})
}

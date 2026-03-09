package routes

import (
	"api-assignment/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRouter(r *gin.Engine) {
	r.GET("/movies", controllers.GetMovies)
	r.GET("/movies/:id", controllers.GetMovieByID)
	r.POST("/movies", controllers.CreateMovie)
	r.PUT("/movies/:id", controllers.UpdateMovie)
	r.DELETE("/movies/:id", controllers.DeleteMovie)

	r.GET("/credits", controllers.GetCredits)
	r.GET("/credits/:id", controllers.GetCreditsByMovieID)

	r.GET("/ratings", controllers.GetRatings)
	r.GET("/ratings/:id", controllers.GetRatingByID)
}

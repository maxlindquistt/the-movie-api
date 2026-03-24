package routes

import (
	"api-assignment/controllers"
	"api-assignment/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter(r *gin.Engine) {
	r.POST("/users/register", controllers.RegisterUser)
	r.POST("/users/login", controllers.LoginUser)

	r.GET("/movies", controllers.GetMovies)
	r.GET("/movies/:id", controllers.GetMovieByID)

	r.GET("/credits", controllers.GetCredits)
	r.GET("/credits/:id", controllers.GetCreditsByMovieID)

	r.GET("/ratings", controllers.GetRatings)
	r.GET("/ratings/:id", controllers.GetRatingByID)

	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.POST("/movies", controllers.CreateMovie)
		protected.PUT("/movies/:id", controllers.UpdateMovie)
		protected.DELETE("/movies/:id", controllers.DeleteMovie)
	}
}

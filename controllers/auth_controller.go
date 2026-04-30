package controllers

import (
	"net/http"
	"os"
	"time"

	"api-assignment/config"
	"api-assignment/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type registerUserInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type loginUserInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func RegisterUser(c *gin.Context) {
	var input registerUserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})

		// RegisterUserInput represents the payload for user registration.
		type RegisterUserInput struct {
			Email    string `json:"email" example:"user@example.com"`
			Password string `json:"password" example:"secret123"`
		}

		// LoginUserInput represents the payload for user login.
		type LoginUserInput struct {
			Email    string `json:"email" example:"user@example.com"`
			Password string `json:"password" example:"secret123"`
		}

		// RegisterUser godoc
		// @Summary Register a new user
		// @Description Create a user account with email and password
		// @Tags auth
		// @Accept json
		// @Produce json
		// @Param payload body controllers.RegisterUserInput true "Registration payload"
		// @Success 201 {object} map[string]interface{}
		// @Failure 400 {object} map[string]interface{}
		// @Failure 500 {object} map[string]interface{}
		// @Router /users/register [post]
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
		return
	}

	user := models.User{
		Email:    input.Email,
		Password: string(hashedPassword),
	}

	if err := config.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "email already exists or invalid payload"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":    user.ID,
		"email": user.Email,
	})
}

func LoginUser(c *gin.Context) {
	var input loginUserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		// LoginUser godoc
		// @Summary Login a user
		// @Description Authenticate a user and return a JWT token
		// @Tags auth
		// @Accept json
		// @Produce json
		// @Param payload body controllers.LoginUserInput true "Login payload"
		// @Success 200 {object} map[string]interface{}
		// @Failure 400 {object} map[string]interface{}
		// @Failure 401 {object} map[string]interface{}
		// @Failure 500 {object} map[string]interface{}
		// @Router /users/login [post]
		return
	}

	var user models.User
	if err := config.DB.Where("email = ?", input.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":   user.ID,
		"email": user.Email,
		"exp":   time.Now().Add(24 * time.Hour).Unix(),
	})

	tokenString, err := token.SignedString([]byte(getJWTSecret()))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": tokenString,
	})
}

func getJWTSecret() string {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return "development-jwt-secret"
	}
	return secret
}

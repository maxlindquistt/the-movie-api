package main

import (
	"api-assignment/config"
	"api-assignment/routes"
	"github.com/gin-gonic/gin"
)

func main() {

	config.ConnectDatabase()

	r := gin.Default()
	routes.SetupRouter(r)

	r.Run(":8080")
}

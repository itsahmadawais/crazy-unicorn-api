package main

import (
	"unicorn-api/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	// Register routes
	routes.UnicornRoutes(router)

	router.Run(":8080")
}
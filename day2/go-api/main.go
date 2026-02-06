package main

import (
	"go-api/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Day 2 API Running!"})
	})

	// User routes
	routes.UserRoutes(r)

	r.Run(":8080")
}

package main

import (
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Server is running!",
		})
	})

	r.GET("/login", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Use POST /login to login",
		})
	})

	r.POST("/login", func(c *gin.Context) {
		var body map[string]string
		if err := c.BindJSON(&body); err != nil {
			c.JSON(400, gin.H{"error": "Invalid JSON"})
			return
		}

		username := body["username"]
		password := body["password"]

		c.JSON(200, gin.H{
			"status":   "success",
			"username": username,
			"password": password,
		})
	})

	r.Run(":8080")
}

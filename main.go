package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type helloRequest struct {
	Name string `json:"name" binding:"required"`
}

func main() {
	r := gin.Default()

	r.GET("/hello", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Hello, World!"})
	})

	r.POST("/hello", func(c *gin.Context) {
		var req helloRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Hello, " + req.Name + "!"})
	})

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	r.Run(":8080")
}

package main

import (
	"log"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy"})
	})
	
	r.POST("/v1/chat/completions", func(c *gin.Context) {
		c.JSON(501, gin.H{"error": "not implemented"})
	})
	
	log.Println("LLM Gateway on :8080")
	r.Run(":8080")
}

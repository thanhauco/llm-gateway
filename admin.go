package main

import "github.com/gin-gonic/gin"

type Admin struct {
	auth string
}

func (a *Admin) Stats(c *gin.Context) {
	c.JSON(200, gin.H{
		"requests": 1000,
		"errors": 10,
	})
}

func (a *Admin) Config(c *gin.Context) {
	c.JSON(200, gin.H{
		"providers": 3,
	})
}

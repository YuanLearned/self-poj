package handlers

import (
	"github.com/gin-gonic/gin"

	"gin-demo/internal/response"
)

func HelloWorld(c *gin.Context) {
	response.Success(c, gin.H{
		"message": "Hello, World!",
	})
}

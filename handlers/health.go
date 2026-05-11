package handlers

import (
	"github.com/gin-gonic/gin"

	"gin-demo/internal/response"
)

func HealthCheck(c *gin.Context) {
	response.Success(c, gin.H{
		"status": "healthy",
	})
}

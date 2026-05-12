package handlers

import (
	"github.com/gin-gonic/gin"

	"gin-demo/internal/response"
)

// HelloWorld godoc
// @Summary Hello World
// @Description 简单的Hello World接口
// @Tags system
// @Accept json
// @Produce json
// @Success 200 {object} response.Response "成功"
// @Router /api/v1/hello [get]
func HelloWorld(c *gin.Context) {
	response.Success(c, gin.H{
		"message": "Hello, World!",
	})
}

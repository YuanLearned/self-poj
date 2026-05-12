package handlers

import (
	"github.com/gin-gonic/gin"

	"gin-demo/internal/response"
)

// HealthCheck godoc
// @Summary 健康检查
// @Description 检查服务是否正常运行
// @Tags system
// @Accept json
// @Produce json
// @Success 200 {object} response.Response "成功"
// @Router /health [get]
func HealthCheck(c *gin.Context) {
	response.Success(c, gin.H{
		"status": "healthy",
	})
}

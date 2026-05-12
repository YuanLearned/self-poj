package handlers

import (
	"strings"

	"github.com/gin-gonic/gin"

	"gin-demo/internal/code"
	"gin-demo/internal/i18n"
	"gin-demo/internal/response"
)

// GetAllCodes godoc
// @Summary 获取所有错误码
// @Description 获取系统支持的所有错误码信息
// @Tags system
// @Accept json
// @Produce json
// @Success 200 {object} response.Response "成功"
// @Router /api/v1/codes [get]
func GetAllCodes(c *gin.Context) {
	acceptLang := c.GetHeader("Accept-Language")
	lang := i18n.ZhCN

	if acceptLang != "" {
		acceptLang = strings.ToLower(acceptLang)
		if strings.Contains(acceptLang, "zh") {
			lang = i18n.ZhCN
		} else if strings.Contains(acceptLang, "en") {
			lang = i18n.EnUS
		}
	}

	errorCodes := code.GetAllErrorCodes(lang)
	response.Success(c, errorCodes)
}

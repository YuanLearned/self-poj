package handlers

import (
	"strings"

	"github.com/gin-gonic/gin"

	"gin-demo/internal/code"
	"gin-demo/internal/i18n"
	"gin-demo/internal/response"
)

func GetErrorCodes(c *gin.Context) {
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

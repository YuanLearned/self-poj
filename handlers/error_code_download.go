package handlers

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"

	"gin-demo/internal/code"
	"gin-demo/internal/i18n"
)

func DownloadErrorCodes(c *gin.Context) {
	acceptLang := c.GetHeader("Accept-Language")
	lang := i18n.ZhCN
	filename := "error-codes-zh-CN.json"

	if acceptLang != "" {
		acceptLang = strings.ToLower(acceptLang)
		if strings.Contains(acceptLang, "zh") {
			lang = i18n.ZhCN
			filename = "error-codes-zh-CN.json"
		} else if strings.Contains(acceptLang, "en") {
			lang = i18n.EnUS
			filename = "error-codes-en-US.json"
		}
	}

	errorCodes := code.GetAllErrorCodes(lang)

	jsonData, err := json.MarshalIndent(errorCodes, "", "  ")
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to marshal error codes"})
		return
	}

	c.Header("Content-Type", "application/json")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Data(200, "application/json", jsonData)
}

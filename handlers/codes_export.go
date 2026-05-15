package handlers

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"

	"gin-demo/internal/code"
	"gin-demo/internal/i18n"
)

// ExportCodes godoc
// @Summary 导出错误码
// @Description 导出所有错误码为JSON文件
// @Tags system
// @Accept json
// @Produce json
// @Success 200 {file} file "错误码JSON文件"
// @Router /api/v1/codes/export [get]
func ExportCodes(c *gin.Context) {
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

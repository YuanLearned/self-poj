package response

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	apperrors "gin-demo/internal/errors"
	"gin-demo/internal/code"
	"gin-demo/internal/i18n"
)

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Fields  interface{} `json:"fields,omitempty"`
	Stack   string      `json:"stack,omitempty"`
}

func getLanguage(c *gin.Context) i18n.Language {
	acceptLang := c.GetHeader("Accept-Language")
	if acceptLang == "" {
		return i18n.ZhCN
	}

	acceptLang = strings.ToLower(acceptLang)
	if strings.Contains(acceptLang, "zh") {
		return i18n.ZhCN
	}
	if strings.Contains(acceptLang, "en") {
		return i18n.EnUS
	}

	return i18n.ZhCN
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    http.StatusOK,
		Message: i18n.Get("success", getLanguage(c)),
		Data:    data,
	})
}

func Created(c *gin.Context, data interface{}, message string) {
	c.JSON(http.StatusCreated, Response{
		Code:    http.StatusCreated,
		Message: message,
		Data:    data,
	})
}

func BadRequest(c *gin.Context, err error) {
	errMsg := ""
	if err != nil {
		errMsg = err.Error()
	}
	c.JSON(http.StatusBadRequest, Response{
		Code:    code.ValidationErrorCode,
		Message: i18n.Get("bad_request", getLanguage(c)),
		Error:   errMsg,
	})
}

func Error(c *gin.Context, errCode code.Codes) {
	c.JSON(http.StatusBadRequest, Response{
		Code:    errCode.Code(),
		Message: errCode.Localize(getLanguage(c)),
	})
}

func AppError(c *gin.Context, err error) {
	if err == nil {
		return
	}

	if appErr, ok := err.(*apperrors.AppError); ok {
		apperrors.LogError(err)

		status := appErr.HTTPStatus
		if status == 0 {
			status = http.StatusBadRequest
		}

		c.JSON(status, Response{
			Code:    appErr.Code,
			Message: appErr.Message,
			Error:   appErr.Message,
			Fields:  appErr.Fields,
			Stack:   appErr.Stack,
		})
		return
	}

	c.JSON(http.StatusInternalServerError, Response{
		Code:    http.StatusInternalServerError,
		Message: "internal server error",
		Error:   err.Error(),
	})
}

func NotFound(c *gin.Context, message string) {
	c.JSON(http.StatusNotFound, Response{
		Code:    http.StatusNotFound,
		Message: message,
	})
}

func NotFoundWithCode(c *gin.Context, errCode code.Codes) {
	c.JSON(http.StatusNotFound, Response{
		Code:    errCode.Code(),
		Message: errCode.Localize(getLanguage(c)),
	})
}

func InternalError(c *gin.Context, err error) {
	InternalServerError(c, err)
}

func InternalServerError(c *gin.Context, err error) {
	if err == nil {
		return
	}

	if appErr, ok := err.(*apperrors.AppError); ok {
		apperrors.LogError(err)

		status := appErr.HTTPStatus
		if status == 0 {
			status = http.StatusInternalServerError
		}

		c.JSON(status, Response{
			Code:    appErr.Code,
			Message: appErr.Message,
			Error:   appErr.Message,
			Fields:  appErr.Fields,
			Stack:   appErr.Stack,
		})
		return
	}

	c.JSON(http.StatusInternalServerError, Response{
		Code:    http.StatusInternalServerError,
		Message: "internal server error",
		Error:   err.Error(),
	})
}

func InternalErrorWithCode(c *gin.Context, errCode code.Codes) {
	c.JSON(http.StatusInternalServerError, Response{
		Code:    errCode.Code(),
		Message: errCode.Localize(getLanguage(c)),
	})
}

func SuccessWithMessage(c *gin.Context, message string) {
	c.JSON(http.StatusOK, Response{
		Code:    http.StatusOK,
		Message: message,
	})
}

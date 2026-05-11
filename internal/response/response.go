package response

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gin-demo/internal/code"
)

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    http.StatusOK,
		Message: "success",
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
		Code:    http.StatusBadRequest,
		Message: "bad request",
		Error:   errMsg,
	})
}

func Error(c *gin.Context, errCode code.Codes) {
	c.JSON(http.StatusBadRequest, Response{
		Code:    errCode.Code(),
		Message: errCode.Message(),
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
		Message: errCode.Message(),
	})
}

func InternalError(c *gin.Context, err error) {
	errMsg := ""
	if err != nil {
		errMsg = err.Error()
	}
	c.JSON(http.StatusInternalServerError, Response{
		Code:    http.StatusInternalServerError,
		Message: "internal server error",
		Error:   errMsg,
	})
}

func InternalErrorWithCode(c *gin.Context, errCode code.Codes) {
	c.JSON(http.StatusInternalServerError, Response{
		Code:    errCode.Code(),
		Message: errCode.Message(),
	})
}

func SuccessWithMessage(c *gin.Context, message string) {
	c.JSON(http.StatusOK, Response{
		Code:    http.StatusOK,
		Message: message,
	})
}

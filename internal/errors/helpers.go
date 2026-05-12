package errors

import (
	"gin-demo/internal/code"
)

func NewFromCode(errCode code.Codes) *AppError {
	return &AppError{
		Code:    errCode.Code(),
		Message: errCode.Message(),
		Stack:   getStackTrace(),
	}
}

func WrapFromCode(err error, errCode code.Codes) *AppError {
	if err == nil {
		return NewFromCode(errCode)
	}
	return &AppError{
		Code:     errCode.Code(),
		Message:  errCode.Message(),
		Stack:    getStackTrace(),
		CausedBy: err,
	}
}

// 保留部分辅助函数以保持兼容性，但这些函数现在内部使用新的错误码
func UserNotFound(id string) *AppError {
	return New(code.UserNotFoundCode, "用户不存在").WithField("user_id", id)
}

func ProductNotFound(id string) *AppError {
	return New(code.ProductNotFoundCode, "产品不存在").WithField("product_id", id)
}

func InvalidParameter(paramName string, reason string) *AppError {
	return New(code.InvalidParamCode, "参数错误").WithFields(Fields{
		"param":  paramName,
		"reason": reason,
	})
}

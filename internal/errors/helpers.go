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

func UserNotFound(id string) *AppError {
	return New(1001, "用户不存在").WithField("user_id", id)
}

func UserCreateFailed(err error) *AppError {
	return Wrap(err, 1002, "创建用户失败")
}

func UserUpdateFailed(err error) *AppError {
	return Wrap(err, 1003, "更新用户失败")
}

func UserDeleteFailed(err error) *AppError {
	return Wrap(err, 1004, "删除用户失败")
}

func UserAlreadyExists(email string) *AppError {
	return New(1005, "用户已存在").WithField("email", email)
}

func ProductNotFound(id string) *AppError {
	return New(2001, "产品不存在").WithField("product_id", id)
}

func ProductCreateFailed(err error) *AppError {
	return Wrap(err, 2002, "创建产品失败")
}

func ProductUpdateFailed(err error) *AppError {
	return Wrap(err, 2003, "更新产品失败")
}

func ProductDeleteFailed(err error) *AppError {
	return Wrap(err, 2004, "删除产品失败")
}

func ProductInsufficientStock(productID string, requested, available int) *AppError {
	return New(2005, "产品库存不足").WithFields(Fields{
		"product_id": productID,
		"requested":  requested,
		"available":  available,
	})
}

func InvalidParameter(paramName string, reason string) *AppError {
	return New(4001, "参数错误").WithFields(Fields{
		"param":  paramName,
		"reason": reason,
	})
}

func MissingParameter(paramName string) *AppError {
	return New(4002, "缺少必需参数").WithField("param", paramName)
}

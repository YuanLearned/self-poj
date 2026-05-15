package code

import (
	"gin-demo/internal/i18n"
)

type ErrorMessage struct {
	ZH         string
	EN         string
	HTTPStatus int
}

const (
	SuccessCode = 0

	// User 错误码 (1001-1999)
	UserNotFoundCode       = 1001
	UserCreateFailedCode   = 1002
	UserUpdateFailedCode   = 1003
	UserDeleteFailedCode   = 1004
	UserEmailDuplicateCode = 1005
	UserValidationFailedCode = 1006
	UserQueryFailedCode    = 1007
	UserQueryTimeoutCode   = 1008

	// Product 错误码 (2001-2999)
	ProductNotFoundCode           = 2001
	ProductCreateFailedCode      = 2002
	ProductUpdateFailedCode      = 2003
	ProductDeleteFailedCode      = 2004
	ProductInsufficientStockCode = 2005

	// 参数错误码 (4001-4999)
	InvalidParameterCode = 4001
	MissingParameterCode = 4002

	// 通用错误码 (5001-5999)
	InternalServerErrorCode = 5001
	DatabaseErrorCode       = 5002
	ValidationErrorCode     = 5003
	InvalidParamCode        = 5004
)

var errorMessages = map[int]ErrorMessage{
	SuccessCode: {ZH: "成功", EN: "Success", HTTPStatus: 200},

	UserNotFoundCode:           {ZH: "用户不存在", EN: "User not found", HTTPStatus: 404},
	UserCreateFailedCode:       {ZH: "创建用户失败", EN: "Failed to create user", HTTPStatus: 500},
	UserUpdateFailedCode:       {ZH: "更新用户失败", EN: "Failed to update user", HTTPStatus: 500},
	UserDeleteFailedCode:       {ZH: "删除用户失败", EN: "Failed to delete user", HTTPStatus: 500},
	UserEmailDuplicateCode:     {ZH: "邮箱已被注册", EN: "Email already exists", HTTPStatus: 409},
	UserValidationFailedCode:   {ZH: "用户数据验证失败", EN: "User validation failed", HTTPStatus: 400},
	UserQueryFailedCode:        {ZH: "查询用户失败", EN: "Failed to query user", HTTPStatus: 500},
	UserQueryTimeoutCode:       {ZH: "查询用户超时", EN: "User query timeout", HTTPStatus: 504},

	ProductNotFoundCode:           {ZH: "产品不存在", EN: "Product not found", HTTPStatus: 404},
	ProductCreateFailedCode:      {ZH: "创建产品失败", EN: "Failed to create product", HTTPStatus: 500},
	ProductUpdateFailedCode:      {ZH: "更新产品失败", EN: "Failed to update product", HTTPStatus: 500},
	ProductDeleteFailedCode:      {ZH: "删除产品失败", EN: "Failed to delete product", HTTPStatus: 500},
	ProductInsufficientStockCode: {ZH: "库存不足", EN: "Insufficient stock", HTTPStatus: 400},

	InvalidParameterCode: {ZH: "参数错误", EN: "Invalid parameter", HTTPStatus: 400},
	MissingParameterCode: {ZH: "缺少必需参数", EN: "Missing required parameter", HTTPStatus: 400},

	InternalServerErrorCode: {ZH: "内部服务器错误", EN: "Internal server error", HTTPStatus: 500},
	DatabaseErrorCode:       {ZH: "数据库错误", EN: "Database error", HTTPStatus: 500},
	ValidationErrorCode:     {ZH: "数据验证失败", EN: "Validation error", HTTPStatus: 400},
	InvalidParamCode:        {ZH: "参数无效", EN: "Invalid parameter", HTTPStatus: 400},
}

func GetMessage(code int) ErrorMessage {
	if msg, ok := errorMessages[code]; ok {
		return msg
	}
	return ErrorMessage{
		ZH:         "未知错误",
		EN:         "Unknown error",
		HTTPStatus: 500,
	}
}

func Localize(code int, lang i18n.Language) string {
	msg := GetMessage(code)
	switch lang {
	case i18n.ZhCN:
		return msg.ZH
	case i18n.EnUS:
		return msg.EN
	default:
		return msg.ZH
	}
}

func HTTPStatus(code int) int {
	return GetMessage(code).HTTPStatus
}

type Code struct {
	code    int
	message string
	key     string
}

func (c *Code) Code() int {
	return c.code
}

func (c *Code) Message() string {
	return c.message
}

func (c *Code) Key() string {
	return c.key
}

func (c *Code) Error() string {
	return c.message
}

func (c *Code) Localize(lang i18n.Language) string {
	if c.key != "" {
		return i18n.Get(c.key, lang)
	}
	return c.message
}

type Codes interface {
	Code() int
	Message() string
	Key() string
	Error() string
	Localize(lang i18n.Language) string
}

type baseCode struct {
	code    int
	message string
	key     string
}

func (b *baseCode) Code() int {
	return b.code
}

func (b *baseCode) Message() string {
	return b.message
}

func (b *baseCode) Key() string {
	return b.key
}

func (b *baseCode) Error() string {
	return b.message
}

func (b *baseCode) Localize(lang i18n.Language) string {
	if b.key != "" {
		return i18n.Get(b.key, lang)
	}
	return b.message
}

func New(code int, message string) Codes {
	return &baseCode{
		code:    code,
		message: message,
		key:     "",
	}
}

func NewWithKey(code int, message string, key string) Codes {
	return &baseCode{
		code:    code,
		message: message,
		key:     key,
	}
}

func WithMessage(code Codes, message string) Codes {
	return &baseCode{
		code:    code.Code(),
		message: message,
		key:     "",
	}
}

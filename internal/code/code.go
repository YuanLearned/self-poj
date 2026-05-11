package code

import (
	"gin-demo/internal/i18n"
)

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

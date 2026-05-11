package code

type Code struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (c *Code) Error() string {
	return c.Message
}

type Codes interface {
	Code() int
	Message() string
	Error() string
}

type baseCode struct {
	code    int
	message string
}

func (b *baseCode) Code() int {
	return b.code
}

func (b *baseCode) Message() string {
	return b.message
}

func (b *baseCode) Error() string {
	return b.message
}

func New(code int, message string) Codes {
	return &baseCode{
		code:    code,
		message: message,
	}
}

func WithMessage(code Codes, message string) Codes {
	return &baseCode{
		code:    code.Code(),
		message: message,
	}
}

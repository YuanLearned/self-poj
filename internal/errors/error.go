package errors

import (
	"fmt"
	"runtime"
	"strings"

	"gin-demo/internal/code"
)

type AppError struct {
	Code       int      `json:"code"`
	Message    string   `json:"message"`
	HTTPStatus int      `json:"-"`
	Stack      string   `json:"stack,omitempty"`
	CausedBy   error    `json:"-"`
	Fields     Fields   `json:"fields,omitempty"`
}

type Fields map[string]interface{}

func (e *AppError) Error() string {
	if e.CausedBy != nil {
		return fmt.Sprintf("[Code: %d] %s (caused by: %v)", e.Code, e.Message, e.CausedBy)
	}
	return fmt.Sprintf("[Code: %d] %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.CausedBy
}

func (e *AppError) WithField(key string, value interface{}) *AppError {
	if e.Fields == nil {
		e.Fields = make(Fields)
	}
	e.Fields[key] = value
	return e
}

func (e *AppError) WithFields(fields Fields) *AppError {
	e.Fields = fields
	return e
}

func (e *AppError) WithStatus(status int) *AppError {
	e.HTTPStatus = status
	return e
}

func (e *AppError) WithStack() *AppError {
	e.Stack = getStackTrace()
	return e
}

func (e *AppError) WithFieldsAndStack(fields Fields) *AppError {
	e.Fields = fields
	e.Stack = getStackTrace()
	return e
}

func FromCode(errCode int) *AppError {
	msg := code.GetMessage(errCode)
	return &AppError{
		Code:       errCode,
		Message:    msg.ZH,
		HTTPStatus: msg.HTTPStatus,
		Stack:      getStackTrace(),
	}
}

func FromCodeWithFields(errCode int, fields Fields) *AppError {
	msg := code.GetMessage(errCode)
	return &AppError{
		Code:       errCode,
		Message:    msg.ZH,
		HTTPStatus: msg.HTTPStatus,
		Fields:     fields,
		Stack:      getStackTrace(),
	}
}

func New(errCode int, message string) *AppError {
	return &AppError{
		Code:       errCode,
		Message:    message,
		HTTPStatus: code.HTTPStatus(errCode),
		Stack:      getStackTrace(),
	}
}

func Wrap(err error, errCode int, message string) *AppError {
	if err == nil {
		return New(errCode, message)
	}
	return &AppError{
		Code:       errCode,
		Message:    message,
		HTTPStatus: code.HTTPStatus(errCode),
		Stack:      getStackTrace(),
		CausedBy:   err,
	}
}

func WrapWithFields(err error, errCode int, message string, fields Fields) *AppError {
	if err == nil {
		return New(errCode, message).WithFields(fields)
	}
	return &AppError{
		Code:       errCode,
		Message:    message,
		HTTPStatus: code.HTTPStatus(errCode),
		Stack:      getStackTrace(),
		CausedBy:   err,
		Fields:     fields,
	}
}

func getStackTrace() string {
	var pcs [32]uintptr
	n := runtime.Callers(3, pcs[:])
	var sb strings.Builder

	var funcs []string
	for i := 0; i < n; i++ {
		f := runtime.FuncForPC(pcs[i])
		if f != nil {
			funcs = append(funcs, f.Name())
		}
	}

	for i := len(funcs) - 1; i >= 0; i-- {
		if !strings.Contains(funcs[i], "runtime.") {
			sb.WriteString(fmt.Sprintf("\n  at %s", funcs[i]))
		}
	}

	return sb.String()
}

func getDetailedStackTrace() string {
	var pcs [32]uintptr
	n := runtime.Callers(3, pcs[:])

	var sb strings.Builder
	sb.WriteString("\nStack trace:")

	for i := 0; i < n; i++ {
		f := runtime.FuncForPC(pcs[i])
		file, line := f.FileLine(pcs[i])

		if f != nil && !strings.Contains(f.Name(), "runtime.") {
			sb.WriteString(fmt.Sprintf("\n  %d. %s", i+1, f.Name()))
			sb.WriteString(fmt.Sprintf("\n     %s:%d", file, line))
		}
	}

	return sb.String()
}

func Is(err, target error) bool {
	if target == nil {
		return err == nil
	}

	errErr, ok := err.(*AppError)
	if !ok {
		return false
	}

	targetErr, ok := target.(*AppError)
	if !ok {
		return false
	}

	return errErr.Code == targetErr.Code
}

func Unwrap(err error) error {
	if appErr, ok := err.(*AppError); ok {
		return appErr.CausedBy
	}
	return nil
}

package logger

import (
	"time"
)

type LogLevel string

const (
	LevelDebug LogLevel = "DEBUG"
	LevelInfo  LogLevel = "INFO"
	LevelWarn  LogLevel = "WARN"
	LevelError LogLevel = "ERROR"
	LevelFatal LogLevel = "FATAL"
)

type HTTPLog struct {
	ID           string    `json:"id"`
	Timestamp    time.Time `json:"timestamp"`
	Level        LogLevel  `json:"level"`
	Method       string    `json:"method"`
	Path         string    `json:"path"`
	StatusCode   uint16    `json:"status_code"`
	Latency      float64   `json:"latency"`
	ClientIP     string    `json:"client_ip"`
	UserAgent    string    `json:"user_agent"`
	RequestID    string    `json:"request_id"`
	RequestBody  string    `json:"request_body,omitempty"`
	ResponseBody string    `json:"response_body,omitempty"`
	ErrorMessage string    `json:"error_message,omitempty"`
	UserID       string    `json:"user_id,omitempty"`
	ErrorCode    int32     `json:"error_code,omitempty"`
	TraceID      string    `json:"trace_id,omitempty"`
	SpanID       string    `json:"span_id,omitempty"`
	ServiceName  string    `json:"service_name"`
	Environment  string    `json:"environment"`
}

type AppLog struct {
	ID          string    `json:"id"`
	Timestamp   time.Time `json:"timestamp"`
	Level       LogLevel  `json:"level"`
	Message     string    `json:"message"`
	Caller      string    `json:"caller"`
	StackTrace  string    `json:"stack_trace,omitempty"`
	Fields      string    `json:"fields,omitempty"`
	ServiceName string    `json:"service_name"`
}

type ErrorLog struct {
	ID           string    `json:"id"`
	Timestamp    time.Time `json:"timestamp"`
	ErrorCode    int32     `json:"error_code"`
	ErrorMessage string    `json:"error_message"`
	StackTrace   string    `json:"stack_trace,omitempty"`
	Context      string    `json:"context,omitempty"`
	RequestID    string    `json:"request_id,omitempty"`
	TraceID      string    `json:"trace_id,omitempty"`
	ServiceName  string    `json:"service_name"`
}

type LogQuery struct {
	StartTime  time.Time `form:"start_time" time_format:"2006-01-02T15:04:05Z07:00"`
	EndTime    time.Time `form:"end_time" time_format:"2006-01-02T15:04:05Z07:00"`
	Level      string    `form:"level"`
	Path       string    `form:"path"`
	StatusCode uint16    `form:"status_code"`
	Method     string    `form:"method"`
	ClientIP   string    `form:"client_ip"`
	RequestID  string    `form:"request_id"`
	TraceID    string    `form:"trace_id"`
	ErrorCode  int32     `form:"error_code"`
	Keyword    string    `form:"keyword"`
	Limit      int       `form:"limit"`
	Offset     int       `form:"offset"`
}

type LogResponse struct {
	Total  int64       `json:"total"`
	Limit  int         `json:"limit"`
	Offset int         `json:"offset"`
	Items  interface{} `json:"items"`
}

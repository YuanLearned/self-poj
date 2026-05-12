package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"runtime"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"gin-demo/config"
	"gin-demo/internal/logger"
)

type bodyLogWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w bodyLogWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = uuid.New().String()
		}
		c.Set("request_id", requestID)
		c.Header("X-Request-ID", requestID)

		path := c.Request.URL.Path
		if shouldSkipLogging(path) {
			c.Next()
			return
		}

		var requestBody string
		if c.Request.Body != nil {
			bodyBytes, _ := io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
			if len(bodyBytes) > 0 && len(bodyBytes) < 1024 {
				requestBody = string(bodyBytes)
			}
		}

		blw := &bodyLogWriter{body: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = blw

		c.Next()

		latency := time.Since(start).Seconds()

		clientIP := c.ClientIP()
		userAgent := c.Request.UserAgent()
		method := c.Request.Method
		statusCode := c.Writer.Status()

		level := logger.LevelInfo
		if statusCode >= 500 {
			level = logger.LevelError
		} else if statusCode >= 400 {
			level = logger.LevelWarn
		}

		responseBody := blw.body.String()
		if len(responseBody) > 1024 {
			responseBody = responseBody[:1024] + "...[truncated]"
		}

		var errorMessage string
		var errorCode int32
		if len(c.Errors) > 0 {
			errorMessage = c.Errors.String()
		}

		logEntry := &logger.HTTPLog{
			ID:           uuid.New().String(),
			Timestamp:    start,
			Level:        level,
			Method:       method,
			Path:         path,
			StatusCode:   uint16(statusCode),
			Latency:      latency,
			ClientIP:     clientIP,
			UserAgent:    userAgent,
			RequestID:    requestID,
			RequestBody:  requestBody,
			ResponseBody: responseBody,
			ErrorMessage: errorMessage,
			ErrorCode:    errorCode,
			TraceID:      c.GetHeader("X-Trace-ID"),
			SpanID:       c.GetHeader("X-Span-ID"),
			ServiceName:  config.GlobalLogConfig.ServiceName,
			Environment:  config.GlobalLogConfig.Environment,
		}

		logToStdout(logEntry)

		svc := logger.GetLogService()
		if svc != nil {
			svc.AsyncWriteHTTP(logEntry)
		}

		if statusCode >= 500 {
			errLog := &logger.ErrorLog{
				ID:           uuid.New().String(),
				Timestamp:    start,
				ErrorCode:    errorCode,
				ErrorMessage: errorMessage,
				StackTrace:   getStackTrace(),
				RequestID:    requestID,
				TraceID:      c.GetHeader("X-Trace-ID"),
				ServiceName:  config.GlobalLogConfig.ServiceName,
			}
			if svc != nil {
				svc.AsyncWriteError(errLog)
			}
		}
	}
}

func shouldSkipLogging(path string) bool {
	for _, skipPath := range config.GlobalLogConfig.FilteredPaths {
		if path == skipPath {
			return true
		}
	}

	for _, prefix := range config.GlobalLogConfig.FilteredPrefix {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}

	return false
}

func logToStdout(log *logger.HTTPLog) {
	logJSON, _ := json.Marshal(map[string]interface{}{
		"timestamp":   log.Timestamp.Format(time.RFC3339Nano),
		"level":       log.Level,
		"method":      log.Method,
		"path":        log.Path,
		"status":      log.StatusCode,
		"latency_ms":  log.Latency * 1000,
		"client_ip":   log.ClientIP,
		"request_id":  log.RequestID,
		"error":       log.ErrorMessage,
		"service":     log.ServiceName,
		"environment": log.Environment,
	})

	fmt.Println(string(logJSON))
}

func getStackTrace() string {
	var pcs [32]uintptr
	n := runtime.Callers(3, pcs[:])
	var sb strings.Builder

	for i := 0; i < n; i++ {
		f := runtime.FuncForPC(pcs[i])
		if f != nil && !strings.Contains(f.Name(), "runtime.") {
			file, line := f.FileLine(pcs[i])
			sb.WriteString(fmt.Sprintf("\n  at %s (%s:%d)", f.Name(), file, line))
		}
	}

	return sb.String()
}

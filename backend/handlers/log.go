package handlers

import (
	"time"

	"github.com/gin-gonic/gin"

	"gin-demo/internal/logger"
	"gin-demo/internal/response"
)

// GetLogs godoc
// @Summary 获取HTTP日志
// @Description 查询HTTP请求日志
// @Tags logs
// @Accept json
// @Produce json
// @Param start_time query string false "开始时间 (RFC3339格式)"
// @Param end_time query string false "结束时间 (RFC3339格式)"
// @Param limit query int false "限制条数"
// @Param offset query int false "偏移量"
// @Success 200 {object} response.Response "成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/v1/logs [get]
func GetLogs(c *gin.Context) {
	var query logger.LogQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		response.BadRequest(c, err)
		return
	}

	if query.StartTime.IsZero() {
		query.StartTime = time.Now().Add(-24 * time.Hour)
	}
	if query.EndTime.IsZero() {
		query.EndTime = time.Now()
	}

	svc := logger.GetLogService()
	if svc == nil {
		response.InternalServerError(c, nil)
		return
	}

	result, err := svc.QueryHTTPLogs(c.Request.Context(), query)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	response.Success(c, result)
}

// GetLogByRequestID godoc
// @Summary 根据RequestID获取日志
// @Description 根据RequestID查询HTTP请求日志
// @Tags logs
// @Accept json
// @Produce json
// @Param request_id path string true "Request ID"
// @Success 200 {object} response.Response "成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/v1/logs/request/{request_id} [get]
func GetLogByRequestID(c *gin.Context) {
	requestID := c.Param("request_id")
	if requestID == "" {
		response.BadRequest(c, nil)
		return
	}

	query := logger.LogQuery{
		RequestID: requestID,
		Limit:     1,
	}

	svc := logger.GetLogService()
	if svc == nil {
		response.InternalServerError(c, nil)
		return
	}

	result, err := svc.QueryHTTPLogs(c.Request.Context(), query)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	response.Success(c, result)
}

// GetLogByTraceID godoc
// @Summary 根据TraceID获取日志
// @Description 根据TraceID查询HTTP请求日志
// @Tags logs
// @Accept json
// @Produce json
// @Param trace_id path string true "Trace ID"
// @Success 200 {object} response.Response "成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/v1/logs/trace/{trace_id} [get]
func GetLogByTraceID(c *gin.Context) {
	traceID := c.Param("trace_id")
	if traceID == "" {
		response.BadRequest(c, nil)
		return
	}

	query := logger.LogQuery{
		TraceID: traceID,
		Limit:   100,
	}

	svc := logger.GetLogService()
	if svc == nil {
		response.InternalServerError(c, nil)
		return
	}

	result, err := svc.QueryHTTPLogs(c.Request.Context(), query)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	response.Success(c, result)
}

// GetErrorLogs godoc
// @Summary 获取错误日志
// @Description 查询错误日志
// @Tags logs
// @Accept json
// @Produce json
// @Param start_time query string false "开始时间 (RFC3339格式)"
// @Param end_time query string false "结束时间 (RFC3339格式)"
// @Success 200 {object} response.Response "成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Router /api/v1/logs/errors [get]
func GetErrorLogs(c *gin.Context) {
	var query logger.LogQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		response.BadRequest(c, err)
		return
	}

	if query.StartTime.IsZero() {
		query.StartTime = time.Now().Add(-24 * time.Hour)
	}
	if query.EndTime.IsZero() {
		query.EndTime = time.Now()
	}

	response.Success(c, gin.H{
		"message": "Error logs query endpoint",
		"note":    "Configure clickhouse client to enable error log queries",
	})
}

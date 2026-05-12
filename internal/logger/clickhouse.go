package logger

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	_ "github.com/ClickHouse/clickhouse-go/v2"
	"gin-demo/config"
)

type ClickHouseClient struct {
	db             *sql.DB
	asyncChan      chan *HTTPLog
	appLogChan     chan *AppLog
	errorLogChan   chan *ErrorLog
	wg             sync.WaitGroup
	bufferSize     int
	flushInterval  time.Duration
}

var (
	chClient *ClickHouseClient
	chOnce   sync.Once
)

func NewClickHouseClient(cfg config.ClickHouseConfig, bufferSize int) (*ClickHouseClient, error) {
	host := os.Getenv("CLICKHOUSE_HOST")
	if host == "" {
		host = cfg.Host
	}
	port := os.Getenv("CLICKHOUSE_PORT")
	if port == "" {
		port = fmt.Sprintf("%d", cfg.Port)
	}
	user := os.Getenv("CLICKHOUSE_USER")
	if user == "" {
		user = cfg.User
	}
	password := os.Getenv("CLICKHOUSE_PASSWORD")
	if password == "" {
		password = cfg.Password
	}
	database := os.Getenv("CLICKHOUSE_DATABASE")
	if database == "" {
		database = cfg.Database
	}

	dsn := fmt.Sprintf("clickhouse://%s:%s@%s:%s/%s?debug=%v",
		user, password, host, port, database, cfg.Debug)

	db, err := sql.Open("clickhouse", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to ClickHouse: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(time.Hour)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping ClickHouse: %w", err)
	}

	client := &ClickHouseClient{
		db:            db,
		asyncChan:     make(chan *HTTPLog, bufferSize),
		appLogChan:    make(chan *AppLog, bufferSize),
		errorLogChan:  make(chan *ErrorLog, bufferSize),
		bufferSize:    bufferSize,
		flushInterval: 5 * time.Second,
	}

	chOnce.Do(func() {
		chClient = client
	})

	return client, nil
}

func GetClickHouseClient() *ClickHouseClient {
	return chClient
}

func (c *ClickHouseClient) Start() {
	c.wg.Add(3)
	go c.flushHTTPLogs()
	go c.flushAppLogs()
	go c.flushErrorLogs()
}

func (c *ClickHouseClient) Stop() {
	close(c.asyncChan)
	close(c.appLogChan)
	close(c.errorLogChan)
	c.wg.Wait()
	c.db.Close()
}

func (c *ClickHouseClient) AsyncWriteHTTP(log *HTTPLog) {
	select {
	case c.asyncChan <- log:
	default:
	}
}

func (c *ClickHouseClient) AsyncWriteApp(log *AppLog) {
	select {
	case c.appLogChan <- log:
	default:
	}
}

func (c *ClickHouseClient) AsyncWriteError(log *ErrorLog) {
	select {
	case c.errorLogChan <- log:
	default:
	}
}

func (c *ClickHouseClient) flushHTTPLogs() {
	defer c.wg.Done()
	ticker := time.NewTicker(c.flushInterval)
	defer ticker.Stop()

	var batch []*HTTPLog

	for {
		select {
		case log, ok := <-c.asyncChan:
			if !ok {
				c.writeHTTPLogs(batch)
				return
			}
			batch = append(batch, log)
			if len(batch) >= 100 {
				c.writeHTTPLogs(batch)
				batch = nil
			}
		case <-ticker.C:
			if len(batch) > 0 {
				c.writeHTTPLogs(batch)
				batch = nil
			}
		}
	}
}

func (c *ClickHouseClient) flushAppLogs() {
	defer c.wg.Done()
	ticker := time.NewTicker(c.flushInterval)
	defer ticker.Stop()

	var batch []*AppLog

	for {
		select {
		case log, ok := <-c.appLogChan:
			if !ok {
				c.writeAppLogs(batch)
				return
			}
			batch = append(batch, log)
			if len(batch) >= 100 {
				c.writeAppLogs(batch)
				batch = nil
			}
		case <-ticker.C:
			if len(batch) > 0 {
				c.writeAppLogs(batch)
				batch = nil
			}
		}
	}
}

func (c *ClickHouseClient) flushErrorLogs() {
	defer c.wg.Done()
	ticker := time.NewTicker(c.flushInterval)
	defer ticker.Stop()

	var batch []*ErrorLog

	for {
		select {
		case log, ok := <-c.errorLogChan:
			if !ok {
				c.writeErrorLogs(batch)
				return
			}
			batch = append(batch, log)
			if len(batch) >= 100 {
				c.writeErrorLogs(batch)
				batch = nil
			}
		case <-ticker.C:
			if len(batch) > 0 {
				c.writeErrorLogs(batch)
				batch = nil
			}
		}
	}
}

func (c *ClickHouseClient) writeHTTPLogs(logs []*HTTPLog) {
	if len(logs) == 0 {
		return
	}

	ctx := context.Background()
	tx, err := c.db.BeginTx(ctx, nil)
	if err != nil {
		fmt.Printf("Failed to begin transaction: %v\n", err)
		return
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx,
		`INSERT INTO gin_logs.http_logs (
			id, timestamp, level, method, path, status_code, latency,
			client_ip, user_agent, request_id, request_body, response_body,
			error_message, user_id, error_code, trace_id, span_id, service_name, environment
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		fmt.Printf("Failed to prepare statement: %v\n", err)
		return
	}
	defer stmt.Close()

	for _, log := range logs {
		level := string(log.Level)
		if level == "" {
			level = "INFO"
		}

		requestBody, _ := json.Marshal(log.RequestBody)
		responseBody, _ := json.Marshal(log.ResponseBody)

		_, err := stmt.ExecContext(ctx,
			log.ID,
			log.Timestamp,
			level,
			log.Method,
			log.Path,
			log.StatusCode,
			log.Latency,
			log.ClientIP,
			log.UserAgent,
			log.RequestID,
			string(requestBody),
			string(responseBody),
			log.ErrorMessage,
			log.UserID,
			log.ErrorCode,
			log.TraceID,
			log.SpanID,
			log.ServiceName,
			log.Environment,
		)
		if err != nil {
			fmt.Printf("Failed to insert log: %v\n", err)
		}
	}

	if err := tx.Commit(); err != nil {
		fmt.Printf("Failed to commit transaction: %v\n", err)
	}
}

func (c *ClickHouseClient) writeAppLogs(logs []*AppLog) {
	if len(logs) == 0 {
		return
	}

	ctx := context.Background()
	tx, err := c.db.BeginTx(ctx, nil)
	if err != nil {
		fmt.Printf("Failed to begin transaction: %v\n", err)
		return
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx,
		`INSERT INTO gin_logs.application_logs (
			id, timestamp, level, message, caller, stack_trace, fields, service_name
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		fmt.Printf("Failed to prepare statement: %v\n", err)
		return
	}
	defer stmt.Close()

	for _, log := range logs {
		level := string(log.Level)
		if level == "" {
			level = "INFO"
		}

		fields, _ := json.Marshal(log.Fields)

		_, err := stmt.ExecContext(ctx,
			log.ID,
			log.Timestamp,
			level,
			log.Message,
			log.Caller,
			log.StackTrace,
			string(fields),
			log.ServiceName,
		)
		if err != nil {
			fmt.Printf("Failed to insert log: %v\n", err)
		}
	}

	if err := tx.Commit(); err != nil {
		fmt.Printf("Failed to commit transaction: %v\n", err)
	}
}

func (c *ClickHouseClient) writeErrorLogs(logs []*ErrorLog) {
	if len(logs) == 0 {
		return
	}

	ctx := context.Background()
	tx, err := c.db.BeginTx(ctx, nil)
	if err != nil {
		fmt.Printf("Failed to begin transaction: %v\n", err)
		return
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx,
		`INSERT INTO gin_logs.error_logs (
			id, timestamp, error_code, error_message, stack_trace, context, request_id, trace_id, service_name
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		fmt.Printf("Failed to prepare statement: %v\n", err)
		return
	}
	defer stmt.Close()

	for _, log := range logs {
		contextJSON, _ := json.Marshal(log.Context)

		_, err := stmt.ExecContext(ctx,
			log.ID,
			log.Timestamp,
			log.ErrorCode,
			log.ErrorMessage,
			log.StackTrace,
			string(contextJSON),
			log.RequestID,
			log.TraceID,
			log.ServiceName,
		)
		if err != nil {
			fmt.Printf("Failed to insert log: %v\n", err)
		}
	}

	if err := tx.Commit(); err != nil {
		fmt.Printf("Failed to commit transaction: %v\n", err)
	}
}

func (c *ClickHouseClient) QueryHTTPLogs(ctx context.Context, query LogQuery) (*LogResponse, error) {
	var conditions []string

	if !query.StartTime.IsZero() {
		conditions = append(conditions, fmt.Sprintf("timestamp >= '%s'", query.StartTime.Format("2006-01-02 15:04:05")))
	}
	if !query.EndTime.IsZero() {
		conditions = append(conditions, fmt.Sprintf("timestamp <= '%s'", query.EndTime.Format("2006-01-02 15:04:05")))
	}
	if query.Level != "" {
		conditions = append(conditions, fmt.Sprintf("level = '%s'", escapeSQL(query.Level)))
	}
	if query.Path != "" {
		conditions = append(conditions, fmt.Sprintf("path LIKE '%%%s%%'", escapeSQL(query.Path)))
	}
	if query.StatusCode > 0 {
		conditions = append(conditions, fmt.Sprintf("status_code = %d", query.StatusCode))
	}
	if query.Method != "" {
		conditions = append(conditions, fmt.Sprintf("method = '%s'", escapeSQL(query.Method)))
	}
	if query.ClientIP != "" {
		conditions = append(conditions, fmt.Sprintf("client_ip = '%s'", escapeSQL(query.ClientIP)))
	}
	if query.RequestID != "" {
		conditions = append(conditions, fmt.Sprintf("request_id = '%s'", escapeSQL(query.RequestID)))
	}
	if query.TraceID != "" {
		conditions = append(conditions, fmt.Sprintf("trace_id = '%s'", escapeSQL(query.TraceID)))
	}
	if query.ErrorCode > 0 {
		conditions = append(conditions, fmt.Sprintf("error_code = %d", query.ErrorCode))
	}
	if query.Keyword != "" {
		conditions = append(conditions, fmt.Sprintf("(path LIKE '%%%s%%' OR error_message LIKE '%%%s%%')",
			escapeSQL(query.Keyword), escapeSQL(query.Keyword)))
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	limit := query.Limit
	if limit <= 0 || limit > 1000 {
		limit = 100
	}
	offset := query.Offset
	if offset < 0 {
		offset = 0
	}

	countQuery := fmt.Sprintf("SELECT count() FROM gin_logs.http_logs %s", whereClause)
	var total int64
	if err := c.db.QueryRowContext(ctx, countQuery).Scan(&total); err != nil {
		return nil, fmt.Errorf("failed to count logs: %w", err)
	}

	dataQuery := fmt.Sprintf(
		`SELECT id, timestamp, level, method, path, status_code, latency, client_ip, user_agent,
			request_id, request_body, response_body, error_message, user_id, error_code, trace_id, span_id, service_name, environment
		FROM gin_logs.http_logs %s ORDER BY timestamp DESC LIMIT %d OFFSET %d`,
		whereClause, limit, offset,
	)

	rows, err := c.db.QueryContext(ctx, dataQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to query logs: %w", err)
	}
	defer rows.Close()

	var logs []HTTPLog
	for rows.Next() {
		var log HTTPLog
		var requestBody, responseBody sql.NullString
		var errorMessage, userID sql.NullString

		err := rows.Scan(
			&log.ID, &log.Timestamp, &log.Level, &log.Method, &log.Path,
			&log.StatusCode, &log.Latency, &log.ClientIP, &log.UserAgent,
			&log.RequestID, &requestBody, &responseBody, &errorMessage,
			&userID, &log.ErrorCode, &log.TraceID, &log.SpanID,
			&log.ServiceName, &log.Environment,
		)
		if err != nil {
			continue
		}

		if requestBody.Valid {
			log.RequestBody = requestBody.String
		}
		if responseBody.Valid {
			log.ResponseBody = responseBody.String
		}
		if errorMessage.Valid {
			log.ErrorMessage = errorMessage.String
		}
		if userID.Valid {
			log.UserID = userID.String
		}

		logs = append(logs, log)
	}

	return &LogResponse{
		Total:  total,
		Limit:  limit,
		Offset: offset,
		Items:  logs,
	}, nil
}

func escapeSQL(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "'", "\\'")
	s = strings.ReplaceAll(s, "\n", "\\n")
	s = strings.ReplaceAll(s, "\r", "\\r")
	return s
}

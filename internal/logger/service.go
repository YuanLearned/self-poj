package logger

import (
	"context"
	"sync"
	"time"
)

type LogService struct {
	chClient      *ClickHouseClient
	asyncChan     chan *HTTPLog
	appLogChan    chan *AppLog
	errorChan     chan *ErrorLog
	wg            sync.WaitGroup
	bufferSize    int
	flushInterval time.Duration
}

var (
	logService *LogService
	logOnce    sync.Once
)

func NewLogService(chClient *ClickHouseClient, bufferSize int) (*LogService, error) {
	service := &LogService{
		chClient:      chClient,
		asyncChan:     make(chan *HTTPLog, bufferSize),
		appLogChan:    make(chan *AppLog, bufferSize),
		errorChan:     make(chan *ErrorLog, bufferSize),
		bufferSize:    bufferSize,
		flushInterval: 5 * time.Second,
	}

	logOnce.Do(func() {
		logService = service
	})

	return service, nil
}

func GetLogService() *LogService {
	return logService
}

func (s *LogService) Start() {
	s.wg.Add(3)
	go s.flushHTTPLogs()
	go s.flushAppLogs()
	go s.flushErrorLogs()
}

func (s *LogService) Stop() {
	close(s.asyncChan)
	close(s.appLogChan)
	close(s.errorChan)
	s.wg.Wait()
}

func (s *LogService) AsyncWriteHTTP(log *HTTPLog) {
	select {
	case s.asyncChan <- log:
	default:
	}
}

func (s *LogService) AsyncWriteApp(log *AppLog) {
	select {
	case s.appLogChan <- log:
	default:
	}
}

func (s *LogService) AsyncWriteError(log *ErrorLog) {
	select {
	case s.errorChan <- log:
	default:
	}
}

func (s *LogService) flushHTTPLogs() {
	defer s.wg.Done()
	ticker := time.NewTicker(s.flushInterval)
	defer ticker.Stop()

	var batch []*HTTPLog

	for {
		select {
		case log, ok := <-s.asyncChan:
			if !ok {
				s.chClient.writeHTTPLogs(batch)
				return
			}
			batch = append(batch, log)
			if len(batch) >= 100 {
				s.chClient.writeHTTPLogs(batch)
				batch = nil
			}
		case <-ticker.C:
			if len(batch) > 0 {
				s.chClient.writeHTTPLogs(batch)
				batch = nil
			}
		}
	}
}

func (s *LogService) flushAppLogs() {
	defer s.wg.Done()
	ticker := time.NewTicker(s.flushInterval)
	defer ticker.Stop()

	var batch []*AppLog

	for {
		select {
		case log, ok := <-s.appLogChan:
			if !ok {
				s.chClient.writeAppLogs(batch)
				return
			}
			batch = append(batch, log)
			if len(batch) >= 100 {
				s.chClient.writeAppLogs(batch)
				batch = nil
			}
		case <-ticker.C:
			if len(batch) > 0 {
				s.chClient.writeAppLogs(batch)
				batch = nil
			}
		}
	}
}

func (s *LogService) flushErrorLogs() {
	defer s.wg.Done()
	ticker := time.NewTicker(s.flushInterval)
	defer ticker.Stop()

	var batch []*ErrorLog

	for {
		select {
		case log, ok := <-s.errorChan:
			if !ok {
				s.chClient.writeErrorLogs(batch)
				return
			}
			batch = append(batch, log)
			if len(batch) >= 100 {
				s.chClient.writeErrorLogs(batch)
				batch = nil
			}
		case <-ticker.C:
			if len(batch) > 0 {
				s.chClient.writeErrorLogs(batch)
				batch = nil
			}
		}
	}
}

func (s *LogService) QueryHTTPLogs(ctx context.Context, query LogQuery) (*LogResponse, error) {
	return s.chClient.QueryHTTPLogs(ctx, query)
}

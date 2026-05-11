package errors

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
)

var (
	logger       = log.New(os.Stdout, "", log.LstdFlags)
	currentLevel = INFO
)

func SetLevel(level LogLevel) {
	currentLevel = level
}

func Debug(v ...interface{}) {
	if currentLevel <= DEBUG {
		logger.Println("[DEBUG]", fmt.Sprint(v...))
	}
}

func Info(v ...interface{}) {
	if currentLevel <= INFO {
		logger.Println("[INFO]", fmt.Sprint(v...))
	}
}

func Warn(v ...interface{}) {
	if currentLevel <= WARN {
		logger.Println("[WARN]", fmt.Sprint(v...))
	}
}

func Error(v ...interface{}) {
	if currentLevel <= ERROR {
		logger.Println("[ERROR]", fmt.Sprint(v...))
	}
}

func LogError(err error) {
	if err == nil {
		return
	}

	if appErr, ok := err.(*AppError); ok {
		Error("Error occurred:")
		Error("  Code:", appErr.Code)
		Error("  Message:", appErr.Message)
		if appErr.Stack != "" {
			Error("  Stack:", appErr.Stack)
		}
		if appErr.Fields != nil {
			fieldsJSON, _ := json.MarshalIndent(appErr.Fields, "  ", "  ")
			Error("  Fields:", string(fieldsJSON))
		}
		if appErr.CausedBy != nil {
			Error("  Caused by:", appErr.CausedBy)
		}
	} else {
		Error("Error:", err)
	}
}

func LogErrorWithContext(err error, context map[string]interface{}) {
	if err == nil {
		return
	}

	LogError(err)
	if context != nil {
		contextJSON, _ := json.MarshalIndent(context, "  ", "  ")
		Error("  Context:", string(contextJSON))
	}
}

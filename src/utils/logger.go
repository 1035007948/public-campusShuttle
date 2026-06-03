package logger

import (
	"fmt"
	"log"
	"os"
	"time"
)

type Level int

const (
	DEBUG Level = iota
	INFO
	WARN
	ERROR
	FATAL
)

var (
	logger       *log.Logger
	currentLevel = INFO
)

func Init(level string, output string) {
	switch level {
	case "debug":
		currentLevel = DEBUG
	case "info":
		currentLevel = INFO
	case "warn":
		currentLevel = WARN
	case "error":
		currentLevel = ERROR
	default:
		currentLevel = INFO
	}
	
	if output == "file" {
		file, err := os.OpenFile("./logs/app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			log.Fatal(err)
		}
		logger = log.New(file, "", log.LstdFlags)
	} else {
		logger = log.New(os.Stdout, "", log.LstdFlags)
	}
}

func Debug(format string, args ...interface{}) {
	if currentLevel <= DEBUG {
		logger.Printf("[DEBUG] "+format, args...)
	}
}

func Info(format string, args ...interface{}) {
	if currentLevel <= INFO {
		logger.Printf("[INFO] "+format, args...)
	}
}

func Warn(format string, args ...interface{}) {
	if currentLevel <= WARN {
		logger.Printf("[WARN] "+format, args...)
	}
}

func Error(format string, args ...interface{}) {
	if currentLevel <= ERROR {
		logger.Printf("[ERROR] "+format, args...)
	}
}

func Fatal(format string, args ...interface{}) {
	logger.Printf("[FATAL] "+format, args...)
	os.Exit(1)
}

func WithTime(format string) string {
	return fmt.Sprintf("[%s] %s", time.Now().Format("2006-01-02 15:04:05"), format)
}

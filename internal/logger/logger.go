package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"sync"
	"time"
)

// Level represents log level
type Level int

const (
	DEBUG Level = iota
	INFO
	WARN
	ERROR
	FATAL
)

var levelNames = map[Level]string{
	DEBUG: "DEBUG",
	INFO:  "INFO",
	WARN:  "WARN",
	ERROR: "ERROR",
	FATAL: "FATAL",
}

// Logger provides structured logging
type Logger struct {
	mu       sync.Mutex
	output   io.Writer
	level    Level
	prefix   string
	jsonMode bool
}

var defaultLogger *Logger

func init() {
	defaultLogger = &Logger{
		output:   os.Stdout,
		level:    INFO,
		jsonMode: false,
	}
}

// New creates a new logger
func New(output io.Writer, level Level, prefix string) *Logger {
	return &Logger{
		output:   output,
		level:    level,
		prefix:   prefix,
		jsonMode: os.Getenv("LOG_FORMAT") == "json",
	}
}

// SetLevel sets the minimum log level
func (l *Logger) SetLevel(level Level) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.level = level
}

// SetJSONMode enables JSON formatted logs
func (l *Logger) SetJSONMode(enabled bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.jsonMode = enabled
}

func (l *Logger) log(level Level, format string, v ...interface{}) {
	if level < l.level {
		return
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	timestamp := time.Now().UTC().Format(time.RFC3339)
	message := fmt.Sprintf(format, v...)

	var output string
	if l.jsonMode {
		// JSON format for production
		output = fmt.Sprintf(`{"time":"%s","level":"%s","prefix":"%s","msg":"%s"}`,
			timestamp, levelNames[level], l.prefix, message)
	} else {
		// Human-readable format for development
		output = fmt.Sprintf("[%s] %s %s: %s",
			timestamp, levelNames[level], l.prefix, message)
	}

	fmt.Fprintln(l.output, output)

	if level == FATAL {
		os.Exit(1)
	}
}

// Debug logs debug message
func (l *Logger) Debug(format string, v ...interface{}) {
	l.log(DEBUG, format, v...)
}

// Info logs info message
func (l *Logger) Info(format string, v ...interface{}) {
	l.log(INFO, format, v...)
}

// Warn logs warning message
func (l *Logger) Warn(format string, v ...interface{}) {
	l.log(WARN, format, v...)
}

// Error logs error message
func (l *Logger) Error(format string, v ...interface{}) {
	l.log(ERROR, format, v...)
}

// Fatal logs fatal message and exits
func (l *Logger) Fatal(format string, v ...interface{}) {
	l.log(FATAL, format, v...)
}

// Global logger functions
func Debug(format string, v ...interface{}) {
	defaultLogger.Debug(format, v...)
}

func Info(format string, v ...interface{}) {
	defaultLogger.Info(format, v...)
}

func Warn(format string, v ...interface{}) {
	defaultLogger.Warn(format, v...)
}

func Error(format string, v ...interface{}) {
	defaultLogger.Error(format, v...)
}

func Fatal(format string, v ...interface{}) {
	defaultLogger.Fatal(format, v...)
}

// SetLevel sets the default logger level
func SetLevel(level Level) {
	defaultLogger.SetLevel(level)
}

// SetJSONMode sets the default logger JSON mode
func SetJSONMode(enabled bool) {
	defaultLogger.SetJSONMode(enabled)
}

// InitFromEnv initializes logger from environment variables
func InitFromEnv() {
	// Set log level from env
	if levelStr := os.Getenv("LOG_LEVEL"); levelStr != "" {
		switch levelStr {
		case "DEBUG":
			defaultLogger.SetLevel(DEBUG)
		case "INFO":
			defaultLogger.SetLevel(INFO)
		case "WARN":
			defaultLogger.SetLevel(WARN)
		case "ERROR":
			defaultLogger.SetLevel(ERROR)
		}
	}

	// Set JSON mode from env
	if os.Getenv("LOG_FORMAT") == "json" {
		defaultLogger.SetJSONMode(true)
	}

	// Also set standard log to use our logger
	log.SetOutput(defaultLogger.output)
	log.SetFlags(0)
}

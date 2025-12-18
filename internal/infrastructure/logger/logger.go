package logger

import (
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

// LogLevel type
type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
	FATAL
)

var levelNames = []string{
	"DEBUG",
	"INFO",
	"WARN",
	"ERROR",
	"FATAL",
}

// Logger struct
type Logger struct {
	mu         sync.Mutex
	level      LogLevel
	writers    []io.Writer
	timeFormat string
}

// New creates a new logger instance
func New() *Logger {
	return &Logger{
		level:      INFO,
		writers:    []io.Writer{os.Stdout},
		timeFormat: "2006-01-02 15:04:05",
	}
}

// SetLevel sets the log level
func (l *Logger) SetLevel(level LogLevel) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.level = level
}

// AddWriter adds a new output writer
func (l *Logger) AddWriter(w io.Writer) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.writers = append(l.writers, w)
}

// log is the internal logging function
func (l *Logger) log(level LogLevel, format string, args ...interface{}) {
	if level < l.level {
		return
	}

	msg := fmt.Sprintf(format, args...)
	timestamp := time.Now().Format(l.timeFormat)
	logEntry := fmt.Sprintf("[%s] %s: %s\n", timestamp, levelNames[level], msg)

	l.mu.Lock()
	defer l.mu.Unlock()
	for _, writer := range l.writers {
		_, _ = fmt.Fprint(writer, logEntry)
	}

	if level == FATAL {
		os.Exit(1)
	}
}

// Debug logs a debug message
func (l *Logger) Debug(format string, args ...interface{}) {
	l.log(DEBUG, format, args...)
}

// Info logs an info message
func (l *Logger) Info(format string, args ...interface{}) {
	l.log(INFO, format, args...)
}

// Warn logs a warning message
func (l *Logger) Warn(format string, args ...interface{}) {
	l.log(WARN, format, args...)
}

// Error logs an error message
func (l *Logger) Error(format string, args ...interface{}) {
	l.log(ERROR, format, args...)
}

// Fatal logs a fatal message and exits
func (l *Logger) Fatal(format string, args ...interface{}) {
	l.log(FATAL, format, args...)
}

// Recover from panic if it occurs
func (l *Logger) HandlePanic() {
	if r := recover(); r != nil {
		l.log(ERROR, "Application panicked: %v", r)
	}
}

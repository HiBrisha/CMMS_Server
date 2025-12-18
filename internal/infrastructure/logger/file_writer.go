package logger

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// FileWriterConfig configures file writer
type FileWriterConfig struct {
	Directory  string
	MaxSize    int64 // in MB
	MaxBackups int
}

// NewFileWriter creates a new file writer with rotation
func NewFileWriter(config FileWriterConfig) (io.Writer, error) {
	// Ensure directory exists
	if err := os.MkdirAll(config.Directory, 0755); err != nil {
		return nil, err
	}

	// Generate log file name based on the current date
	currentDate := time.Now().Format("2006_01_02") // yyyy_MM_dd
	logFileName := fmt.Sprintf("%s.log", currentDate)
	logFilePath := filepath.Join(config.Directory, logFileName)

	// Open the log file for appending
	file, err := os.OpenFile(logFilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}

	// In a real implementation, you would add log rotation here
	return file, nil
}

package logger

// Config holds logger configuration
type Config struct {
	Level      string
	Output     string // "console", "file", or "both"
	FileConfig FileWriterConfig
}

// ParseLevel converts string level to LogLevel
func ParseLevel(level string) LogLevel {
	switch level {
	case "debug":
		return DEBUG
	case "info":
		return INFO
	case "warn":
		return WARN
	case "error":
		return ERROR
	case "fatal":
		return FATAL
	default:
		return INFO
	}
}

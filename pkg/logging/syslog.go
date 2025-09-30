package logging

import (
	"fmt"
	"log/syslog"
	"os"

	"clean-arch/pkg/config"
)

// SyslogLogger provides syslog logging functionality
type SyslogLogger struct {
	writer *syslog.Writer
	config *config.Config
}

// NewSyslogLogger creates a new syslog logger
func NewSyslogLogger(cfg *config.Config) (*SyslogLogger, error) {
	// Determine syslog facility and priority
	facility := syslog.LOG_LOCAL0
	priority := syslog.LOG_INFO

	// Set priority based on log level
	switch cfg.Logging.Level {
	case "debug":
		priority = syslog.LOG_DEBUG
	case "info":
		priority = syslog.LOG_INFO
	case "warn":
		priority = syslog.LOG_WARNING
	case "error":
		priority = syslog.LOG_ERR
	case "fatal":
		priority = syslog.LOG_CRIT
	case "panic":
		priority = syslog.LOG_EMERG
	}

	// Create syslog writer
	writer, err := syslog.New(priority|facility, cfg.App.Name)
	if err != nil {
		return nil, fmt.Errorf("failed to create syslog writer: %w", err)
	}

	return &SyslogLogger{
		writer: writer,
		config: cfg,
	}, nil
}

// Debug logs a debug message
func (l *SyslogLogger) Debug(msg string, args ...interface{}) {
	if l.config.Logging.Level == "debug" {
		l.writer.Debug(fmt.Sprintf(msg, args...))
	}
}

// Info logs an info message
func (l *SyslogLogger) Info(msg string, args ...interface{}) {
	l.writer.Info(fmt.Sprintf(msg, args...))
}

// Warn logs a warning message
func (l *SyslogLogger) Warn(msg string, args ...interface{}) {
	l.writer.Warning(fmt.Sprintf(msg, args...))
}

// Error logs an error message
func (l *SyslogLogger) Error(msg string, args ...interface{}) {
	l.writer.Err(fmt.Sprintf(msg, args...))
}

// Fatal logs a fatal message and exits
func (l *SyslogLogger) Fatal(msg string, args ...interface{}) {
	l.writer.Crit(fmt.Sprintf(msg, args...))
	os.Exit(1)
}

// Panic logs a panic message and panics
func (l *SyslogLogger) Panic(msg string, args ...interface{}) {
	l.writer.Emerg(fmt.Sprintf(msg, args...))
	panic(fmt.Sprintf(msg, args...))
}

// Close closes the syslog connection
func (l *SyslogLogger) Close() error {
	return l.writer.Close()
}

// Logger interface for dependency injection
type Logger interface {
	Debug(msg string, args ...interface{})
	Info(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	Fatal(msg string, args ...interface{})
	Panic(msg string, args ...interface{})
	Close() error
}

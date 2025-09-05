package process

import (
	"io"
	"time"
)

// LogEntry represents a single log entry
type LogEntry struct {
	Timestamp time.Time `json:"timestamp"`
	TaskName  string    `json:"task_name"`  // Task name from Procfile (e.g., "web")
	PID       int       `json:"pid"`        // Actual OS process ID
	Stream    string    `json:"stream"`     // "stdout" or "stderr"
	Message   string    `json:"message"`
}

// LogFilter defines filtering options for logs
type LogFilter struct {
	Stream    string    // "stdout", "stderr", or "all"
	Since     time.Time // Show logs since this time
	Until     time.Time // Show logs until this time
	Limit     int       // Maximum number of entries to return
	Follow    bool      // Follow log output in real-time
	TaskName  string    // Filter by specific task name
}

// ProcessLogger defines the interface for process loggers
type ProcessLogger interface {
	// StdoutPipe returns a writer for stdout
	StdoutPipe(process *Process) io.Writer
	
	// StderrPipe returns a writer for stderr
	StderrPipe(process *Process) io.Writer
	
	// WriteLog writes a log entry
	WriteLog(taskName string, pid int, stream, message string) error
	
	// ReadLogs reads logs according to the filter
	ReadLogs(filter LogFilter) ([]*LogEntry, error)
	
	// FollowLogs returns a channel for real-time log streaming
	FollowLogs(filter LogFilter) (<-chan *LogEntry, error)
	
	// ClearLogs clears all log entries
	ClearLogs() error
	
	// Close closes the logger
	Close() error
}
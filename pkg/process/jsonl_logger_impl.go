package process

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// JSONLLogger implements ProcessLogger interface using JSONL format
type JSONLLogger struct {
	mu         sync.Mutex
	processID  string
	logDir     string
	stdoutFile *os.File
	stderrFile *os.File
	stdoutBuf  *bufio.Writer
	stderrBuf  *bufio.Writer
	closed     bool
}

// NewJSONLLogger creates a new JSONL logger
func NewJSONLLogger(processID, logDir string) (*JSONLLogger, error) {
	// Create log directory if it doesn't exist
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create log directory: %w", err)
	}

	// Open stdout and stderr files
	stdoutPath := filepath.Join(logDir, fmt.Sprintf("%s.stdout.jsonl", processID))
	stderrPath := filepath.Join(logDir, fmt.Sprintf("%s.stderr.jsonl", processID))

	stdoutFile, err := os.OpenFile(stdoutPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open stdout log file: %w", err)
	}

	stderrFile, err := os.OpenFile(stderrPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		stdoutFile.Close()
		return nil, fmt.Errorf("failed to open stderr log file: %w", err)
	}

	logger := &JSONLLogger{
		processID:  processID,
		logDir:     logDir,
		stdoutFile: stdoutFile,
		stderrFile: stderrFile,
		stdoutBuf:  bufio.NewWriter(stdoutFile),
		stderrBuf:  bufio.NewWriter(stderrFile),
	}

	return logger, nil
}

// StdoutPipe returns a writer for stdout
func (jl *JSONLLogger) StdoutPipe() io.Writer {
	return &logWriter{
		logger: jl,
		stream: "stdout",
	}
}

// StderrPipe returns a writer for stderr
func (jl *JSONLLogger) StderrPipe() io.Writer {
	return &logWriter{
		logger: jl,
		stream: "stderr",
	}
}

// WriteLog writes a log entry
func (jl *JSONLLogger) WriteLog(stream, message string) error {
	jl.mu.Lock()
	defer jl.mu.Unlock()

	if jl.closed {
		return nil
	}

	entry := LogEntry{
		Timestamp: time.Now(),
		ProcessID: jl.processID,
		Stream:    stream,
		Message:   message,
	}

	var buf *bufio.Writer
	if stream == "stdout" {
		buf = jl.stdoutBuf
	} else {
		buf = jl.stderrBuf
	}

	// Encode and write the entry
	data, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("failed to marshal log entry: %w", err)
	}

	if _, err := buf.Write(append(data, '\n')); err != nil {
		return fmt.Errorf("failed to write log entry: %w", err)
	}

	// Flush immediately for real-time logging
	return buf.Flush()
}

// ReadLogs reads logs according to the filter
func (jl *JSONLLogger) ReadLogs(filter LogFilter) ([]*LogEntry, error) {
	var entries []*LogEntry

	// Read stdout entries
	if filter.Stream == "all" || filter.Stream == "stdout" {
		stdoutPath := filepath.Join(jl.logDir, fmt.Sprintf("%s.stdout.jsonl", jl.processID))
		if entriesFromStream, err := jl.readLogStream(stdoutPath, filter); err == nil {
			entries = append(entries, entriesFromStream...)
		}
	}

	// Read stderr entries
	if filter.Stream == "all" || filter.Stream == "stderr" {
		stderrPath := filepath.Join(jl.logDir, fmt.Sprintf("%s.stderr.jsonl", jl.processID))
		if entriesFromStream, err := jl.readLogStream(stderrPath, filter); err == nil {
			entries = append(entries, entriesFromStream...)
		}
	}

	// Sort by timestamp
	jl.sortEntries(entries)

	// Apply limit
	if filter.Limit > 0 && len(entries) > filter.Limit {
		entries = entries[len(entries)-filter.Limit:]
	}

	return entries, nil
}

// FollowLogs returns a channel for real-time log streaming
func (jl *JSONLLogger) FollowLogs(filter LogFilter) (<-chan *LogEntry, error) {
	ch := make(chan *LogEntry, 100)

	go func() {
		defer close(ch)

		// For now, just read existing entries
		// TODO: Implement real-time following using inotify
		entries, err := jl.ReadLogs(filter)
		if err != nil {
			return
		}

		for _, entry := range entries {
			ch <- entry
		}
	}()

	return ch, nil
}

// Close closes the logger
func (jl *JSONLLogger) Close() error {
	jl.mu.Lock()
	defer jl.mu.Unlock()

	if jl.closed {
		return nil
	}

	jl.closed = true

	var errs []error

	// Flush buffers
	if err := jl.stdoutBuf.Flush(); err != nil {
		errs = append(errs, fmt.Errorf("failed to flush stdout buffer: %w", err))
	}
	if err := jl.stderrBuf.Flush(); err != nil {
		errs = append(errs, fmt.Errorf("failed to flush stderr buffer: %w", err))
	}

	// Close files
	if err := jl.stdoutFile.Close(); err != nil {
		errs = append(errs, fmt.Errorf("failed to close stdout file: %w", err))
	}
	if err := jl.stderrFile.Close(); err != nil {
		errs = append(errs, fmt.Errorf("failed to close stderr file: %w", err))
	}

	if len(errs) > 0 {
		return fmt.Errorf("multiple errors occurred: %v", errs)
	}

	return nil
}

// readLogStream reads entries from a specific log stream file
func (jl *JSONLLogger) readLogStream(filePath string, filter LogFilter) ([]*LogEntry, error) {
	file, err := os.Open(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to open log file: %w", err)
	}
	defer file.Close()

	var entries []*LogEntry
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		entry := &LogEntry{}
		if err := json.Unmarshal(scanner.Bytes(), entry); err != nil {
			continue // Skip malformed entries
		}

		// Apply filters
		if !filter.Since.IsZero() && entry.Timestamp.Before(filter.Since) {
			continue
		}
		if !filter.Until.IsZero() && entry.Timestamp.After(filter.Until) {
			continue
		}

		entries = append(entries, entry)
	}

	return entries, nil
}

// sortEntries sorts log entries by timestamp
func (jl *JSONLLogger) sortEntries(entries []*LogEntry) {
	for i := 0; i < len(entries)-1; i++ {
		for j := i + 1; j < len(entries); j++ {
			if entries[i].Timestamp.After(entries[j].Timestamp) {
				entries[i], entries[j] = entries[j], entries[i]
			}
		}
	}
}

// logWriter is an io.Writer that captures output and writes it as JSONL
type logWriter struct {
	logger *JSONLLogger
	stream string
	buf    []byte
}

// Write implements io.Writer interface
func (lw *logWriter) Write(p []byte) (int, error) {
	// Buffer the data and split by newlines
	lw.buf = append(lw.buf, p...)

	// Process complete lines
	start := 0
	for i, b := range lw.buf {
		if b == '\n' {
			if i > start {
				line := string(lw.buf[start:i])
				if err := lw.logger.WriteLog(lw.stream, line); err != nil {
					return i + 1, err
				}
			}
			start = i + 1
		}
	}

	// Keep incomplete line in buffer
	if start < len(lw.buf) {
		copy(lw.buf, lw.buf[start:])
		lw.buf = lw.buf[:len(lw.buf)-start]
	} else {
		lw.buf = lw.buf[:0]
	}

	return len(p), nil
}
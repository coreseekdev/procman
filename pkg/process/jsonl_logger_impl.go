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
	logDir       string
	procfileName string
	logFile      *os.File
	logBuf       *bufio.Writer
	mu           sync.RWMutex
	closed       bool
}

// NewJSONLLogger creates a new JSONL logger
func NewJSONLLogger(procfileName, logDir string) (*JSONLLogger, error) {
	// Create log directory if it doesn't exist
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create log directory: %w", err)
	}

	// Open combined log file in new format: procfileName.logs.jsonl
	logPath := filepath.Join(logDir, fmt.Sprintf("%s.logs.jsonl", procfileName))

	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %w", err)
	}

	logger := &JSONLLogger{
		procfileName: procfileName,
		logDir:       logDir,
		logFile:      logFile,
		logBuf:       bufio.NewWriter(logFile),
	}

	return logger, nil
}


// StdoutPipe returns a writer for stdout
func (jl *JSONLLogger) StdoutPipe(process *Process) io.Writer {
	return &logWriter{
		logger:  jl,
		stream:  "stdout",
		process: process,
	}
}

// StderrPipe returns a writer for stderr
func (jl *JSONLLogger) StderrPipe(process *Process) io.Writer {
	return &logWriter{
		logger:  jl,
		stream:  "stderr",
		process: process,
	}
}

// WriteLog writes a log entry
func (jl *JSONLLogger) WriteLog(taskName string, pid int, stream, message string) error {
	jl.mu.Lock()
	defer jl.mu.Unlock()

	if jl.closed {
		return nil
	}

	entry := &LogEntry{
		Timestamp: time.Now(),
		TaskName:  taskName,
		PID:       pid,
		Stream:    stream,
		Message:   message,
	}

	// Encode and write the entry
	data, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("failed to marshal log entry: %w", err)
	}

	if _, err := jl.logBuf.Write(append(data, '\n')); err != nil {
		return fmt.Errorf("failed to write log entry: %w", err)
	}

	// Flush immediately for real-time logging
	return jl.logBuf.Flush()
}

// ReadLogs reads logs according to the filter
func (jl *JSONLLogger) ReadLogs(filter LogFilter) ([]*LogEntry, error) {
	// Read combined log file
	logPath := filepath.Join(jl.logDir, fmt.Sprintf("%s.logs.jsonl", jl.procfileName))
	entries, err := jl.readLogStream(logPath, filter)
	if err != nil {
		return nil, err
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
	ch := make(chan *LogEntry, 1000) // 增加缓冲区到1000

	go func() {
		defer close(ch)

		// Read existing entries first
		entries, err := jl.ReadLogs(filter)
		if err != nil {
			return
		}

		// Send existing entries
		for _, entry := range entries {
			select {
			case ch <- entry:
			default:
				// 如果通道满了，跳过旧条目
				continue
			}
		}

		// Get the current position for following new logs
		logPath := filepath.Join(jl.logDir, fmt.Sprintf("%s.logs.jsonl", jl.procfileName))
		lastPos, err := jl.getFileSize(logPath)
		if err != nil {
			lastPos = 0
		}

		// Poll for new entries with timeout and context
		ticker := time.NewTicker(200 * time.Millisecond) // 更频繁的轮询
		defer ticker.Stop()
		
		timeout := time.NewTimer(30 * time.Minute) // 30分钟超时
		defer timeout.Stop()

		for {
			select {
			case <-ticker.C:
				// 检查logger是否已关闭
				jl.mu.Lock()
				if jl.closed {
					jl.mu.Unlock()
					return
				}
				jl.mu.Unlock()
				
				// Check for new entries in the log file
				newEntries, newPos, err := jl.readNewEntriesFromStream(logPath, lastPos)
				if err == nil {
					lastPos = newPos
				}
				for _, entry := range newEntries {
					select {
					case ch <- entry:
					default:
						// 如果通道满了，丢弃最旧的条目并发送新的
						select {
						case <-ch:
						default:
						}
						select {
						case ch <- entry:
						default:
						}
					}
				}
			case <-timeout.C:
				// 超时退出，防止goroutine泄漏
				return
			}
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

	// Flush buffer
	if err := jl.logBuf.Flush(); err != nil {
		errs = append(errs, fmt.Errorf("failed to flush log buffer: %w", err))
	}

	// Close file
	if err := jl.logFile.Close(); err != nil {
		errs = append(errs, fmt.Errorf("failed to close log file: %w", err))
	}

	if len(errs) > 0 {
		return fmt.Errorf("multiple errors occurred: %v", errs)
	}

	return nil
}

// ClearLogs clears all log entries from the log file
func (jl *JSONLLogger) ClearLogs() error {
	jl.mu.Lock()
	defer jl.mu.Unlock()

	if jl.closed {
		return fmt.Errorf("logger is closed")
	}

	// Flush current buffer first
	if err := jl.logBuf.Flush(); err != nil {
		return fmt.Errorf("failed to flush buffer before clearing: %w", err)
	}

	// Close current file
	if err := jl.logFile.Close(); err != nil {
		return fmt.Errorf("failed to close log file: %w", err)
	}

	// Truncate the log file (clear contents)
	logPath := filepath.Join(jl.logDir, fmt.Sprintf("%s.logs.jsonl", jl.procfileName))
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("failed to truncate log file: %w", err)
	}

	// Update the logger with new file handle
	jl.logFile = logFile
	jl.logBuf = bufio.NewWriter(logFile)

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

// getFileSize gets the current size of a file
func (jl *JSONLLogger) getFileSize(filePath string) (int64, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return 0, err
	}

	return info.Size(), nil
}

// getNewEntries reads new entries from log file since the last position (deprecated - replaced by direct readNewEntriesFromStream call)
func (jl *JSONLLogger) getNewEntries(lastPos int64, filter LogFilter) ([]*LogEntry, int64, error) {
	logPath := filepath.Join(jl.logDir, fmt.Sprintf("%s.logs.jsonl", jl.procfileName))
	entries, newPos, err := jl.readNewEntriesFromStream(logPath, lastPos)
	if err != nil {
		return nil, lastPos, err
	}

	// Filter by stream if specified
	var filteredEntries []*LogEntry
	for _, entry := range entries {
		if filter.Stream == "all" || entry.Stream == filter.Stream {
			filteredEntries = append(filteredEntries, entry)
		}
	}

	// Sort by timestamp
	jl.sortEntries(filteredEntries)

	return filteredEntries, newPos, nil
}

// readNewEntriesFromStream reads new entries from a stream file since the last position
func (jl *JSONLLogger) readNewEntriesFromStream(filePath string, lastPos int64) ([]*LogEntry, int64, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, lastPos, err
	}
	defer file.Close()

	// Seek to the last position
	if _, err := file.Seek(lastPos, io.SeekStart); err != nil {
		return nil, lastPos, err
	}

	var entries []*LogEntry
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		entry := &LogEntry{}
		if err := json.Unmarshal(scanner.Bytes(), entry); err != nil {
			continue // Skip malformed entries
		}
		entries = append(entries, entry)
	}

	// Get current position
	currentPos, err := file.Seek(0, io.SeekCurrent)
	if err != nil {
		return entries, lastPos, err
	}

	return entries, currentPos, nil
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
	logger  *JSONLLogger
	stream  string
	process *Process // Reference to the process for dynamic info
	buf     []byte
}

// Write implements io.Writer interface
func (lw *logWriter) Write(p []byte) (int, error) {
	// Buffer the data and split by newlines
	lw.buf = append(lw.buf, p...)

	// Process complete lines
	start := 0
	for i, b := range lw.buf {
		if b == '\n' {
			line := string(lw.buf[start:i])
			if line != "" {
				// Get current process information dynamically
				lw.process.mu.RLock()
				taskName := lw.process.Name
				pid := lw.process.PID
				lw.process.mu.RUnlock()
				
				if err := lw.logger.WriteLog(taskName, pid, lw.stream, line); err != nil {
					return 0, err
				}
			}
			start = i + 1
		}
	}

	// Keep remaining incomplete line in buffer
	if start < len(lw.buf) {
		copy(lw.buf, lw.buf[start:])
		lw.buf = lw.buf[:len(lw.buf)-start]
	} else {
		lw.buf = lw.buf[:0]
	}

	return len(p), nil
}
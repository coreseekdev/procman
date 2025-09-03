package process

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"gopkg.in/natefinch/lumberjack.v2"
)

// ProcessLogger 进程日志记录器
type ProcessLogger struct {
	mu          sync.Mutex
	ProcessID   string
	OutputPath  string
	LogFile     *os.File
	RotatingLog *lumberjack.Logger
	writer      io.Writer
}

// NewProcessLogger 创建新的进程日志记录器
func NewProcessLogger(processID, logDir string) (*ProcessLogger, error) {
	// 创建日志目录
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create log directory: %w", err)
	}
	
	// 日志文件路径
	logPath := filepath.Join(logDir, fmt.Sprintf("%s.log", processID))
	
	pl := &ProcessLogger{
		ProcessID:  processID,
		OutputPath: logPath,
	}
	
	// 创建 rotating logger
	pl.RotatingLog = &lumberjack.Logger{
		Filename:   logPath,
		MaxSize:    100, // MB
		MaxBackups: 5,
		MaxAge:     30,  // days
		Compress:   true,
	}
	
	// 创建带时间戳的 writer
	pl.writer = &timestampWriter{
		writer: pl.RotatingLog,
		prefix: fmt.Sprintf("[%s] ", processID),
	}
	
	return pl, nil
}

// Writer 返回日志写入器
func (pl *ProcessLogger) Writer() io.Writer {
	return pl.writer
}

// Close 关闭日志记录器
func (pl *ProcessLogger) Close() error {
	pl.mu.Lock()
	defer pl.mu.Unlock()
	
	if pl.RotatingLog != nil {
		return pl.RotatingLog.Close()
	}
	return nil
}

// timestampWriter 带时间戳的写入器
type timestampWriter struct {
	writer io.Writer
	prefix string
	buf    []byte
}

// Write 实现写入接口，添加时间戳
func (tw *timestampWriter) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	
	// 为每一行添加时间戳前缀
	lines := splitLines(p)
	var written int
	
	for _, line := range lines {
		if len(line) == 0 {
			continue
		}
		
		// 构建带时间戳的行
		timestamp := time.Now().Format("2006-01-02 15:04:05.000")
		fullLine := fmt.Sprintf("%s%s %s\n", tw.prefix, timestamp, line)
		
		n, err := tw.writer.Write([]byte(fullLine))
		written += n
		if err != nil {
			return written, err
		}
	}
	
	return written, nil
}

// splitLines 按行分割数据
func splitLines(data []byte) [][]byte {
	var lines [][]byte
	start := 0
	
	for i, b := range data {
		if b == '\n' {
			lines = append(lines, data[start:i])
			start = i + 1
		}
	}
	
	// 添加最后一行
	if start < len(data) {
		lines = append(lines, data[start:])
	}
	
	return lines
}

// LogReader 日志读取器
type LogReader struct {
	file    *os.File
	process *Process
	offset  int64
}

// NewLogReader 创建新的日志读取器
func NewLogReader(process *Process) (*LogReader, error) {
	if process.Logs == nil || process.Logs.OutputPath == "" {
		return nil, fmt.Errorf("no log file configured for process %s", process.ID)
	}
	
	file, err := os.Open(process.Logs.OutputPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %w", err)
	}
	
	// 移动到文件末尾以读取新日志
	if _, err := file.Seek(0, io.SeekEnd); err != nil {
		file.Close()
		return nil, fmt.Errorf("failed to seek log file: %w", err)
	}
	
	return &LogReader{
		file:    file,
		process: process,
		offset:  0,
	}, nil
}

// ReadLines 读取新的日志行
func (lr *LogReader) ReadLines(lines int) ([]string, error) {
	// TODO: 实现日志行读取
	return nil, nil
}

// Close 关闭日志读取器
func (lr *LogReader) Close() error {
	if lr.file != nil {
		return lr.file.Close()
	}
	return nil
}
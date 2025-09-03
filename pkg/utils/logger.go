package utils

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
)

// LogLevel 日志级别
type LogLevel int

const (
	LevelDebug LogLevel = iota
	LevelInfo
	LevelWarn
	LevelError
	LevelFatal
)

var levelNames = map[LogLevel]string{
	LevelDebug: "DEBUG",
	LevelInfo:  "INFO",
	LevelWarn:  "WARN",
	LevelError: "ERROR",
	LevelFatal: "FATAL",
}

// Logger 日志记录器
type Logger struct {
	level   LogLevel
	output  io.Writer
	logger  *log.Logger
	service string
}

// NewLogger 创建新的日志记录器
func NewLogger(service string, level LogLevel, output io.Writer) *Logger {
	if output == nil {
		output = os.Stdout
	}

	prefix := fmt.Sprintf("[%s] ", service)
	logger := log.New(output, prefix, log.LstdFlags|log.Lmsgprefix)

	return &Logger{
		level:   level,
		output:  output,
		logger:  logger,
		service: service,
	}
}

// NewFileLogger 创建文件日志记录器
func NewFileLogger(service, logFile string, level LogLevel) (*Logger, error) {
	// 确保目录存在
	if err := os.MkdirAll(filepath.Dir(logFile), 0755); err != nil {
		return nil, fmt.Errorf("failed to create log directory: %w", err)
	}

	// 打开日志文件
	file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %w", err)
	}

	return NewLogger(service, level, file), nil
}

// log 记录日志的内部方法
func (l *Logger) log(level LogLevel, format string, args ...interface{}) {
	if level < l.level {
		return
	}

	// 获取调用者信息
	_, file, line, ok := runtime.Caller(2)
	if !ok {
		file = "???"
		line = 0
	}

	// 格式化消息
	msg := fmt.Sprintf(format, args...)
	
	// 添加级别前缀
	if level >= LevelWarn {
		msg = fmt.Sprintf("[%s] %s", levelNames[level], msg)
	}

	// 添加位置信息
	msg = fmt.Sprintf("%s (%s:%d)", msg, filepath.Base(file), line)

	// 输出日志
	l.logger.Println(msg)

	// 如果是致命错误，退出程序
	if level == LevelFatal {
		os.Exit(1)
	}
}

// Debug 记录调试日志
func (l *Logger) Debug(format string, args ...interface{}) {
	l.log(LevelDebug, format, args...)
}

// Info 记录信息日志
func (l *Logger) Info(format string, args ...interface{}) {
	l.log(LevelInfo, format, args...)
}

// Warn 记录警告日志
func (l *Logger) Warn(format string, args ...interface{}) {
	l.log(LevelWarn, format, args...)
}

// Error 记录错误日志
func (l *Logger) Error(format string, args ...interface{}) {
	l.log(LevelError, format, args...)
}

// Fatal 记录致命错误并退出
func (l *Logger) Fatal(format string, args ...interface{}) {
	l.log(LevelFatal, format, args...)
}

// WithService 创建带服务名称的日志记录器
func (l *Logger) WithService(service string) *Logger {
	return &Logger{
		level:   l.level,
		output:  l.output,
		logger:  l.logger,
		service: service,
	}
}

// SetLevel 设置日志级别
func (l *Logger) SetLevel(level LogLevel) {
	l.level = level
}

// ParseLevel 解析日志级别字符串
func ParseLevel(level string) (LogLevel, error) {
	switch level {
	case "DEBUG", "debug":
		return LevelDebug, nil
	case "INFO", "info":
		return LevelInfo, nil
	case "WARN", "warn":
		return LevelWarn, nil
	case "ERROR", "error":
		return LevelError, nil
	case "FATAL", "fatal":
		return LevelFatal, nil
	default:
		return LevelInfo, fmt.Errorf("invalid log level: %s", level)
	}
}

// DefaultLogger 创建默认日志记录器
func DefaultLogger() *Logger {
	return NewLogger("procman", LevelInfo, os.Stdout)
}
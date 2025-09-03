package logstream

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/coreseekdev/procman/pkg/events"
	"github.com/coreseekdev/procman/pkg/websocket"
	"github.com/sirupsen/logrus"
)

// LogEntry 日志条目
type LogEntry struct {
	ID        string    `json:"id"`
	ProcessID string    `json:"process_id"`
	Timestamp time.Time `json:"timestamp"`
	Stream    string    `json:"stream"` // stdout, stderr
	Content   string    `json:"content"`
	Level     string    `json:"level,omitempty"`
}

// LogStreamer 日志流服务
type LogStreamer struct {
	logDir      string
	subscribers map[string]map[string]bool // processID -> subscriberIDs
	eventBus    *events.EventBus
	wsHub       *websocket.Hub
	mu          sync.RWMutex
	logger      *logrus.Logger
	tailers     map[string]*io.PipeReader
}

// NewLogStreamer 创建新的日志流服务
func NewLogStreamer(logDir string, eventBus *events.EventBus, wsHub *websocket.Hub) *LogStreamer {
	return &LogStreamer{
		logDir:      logDir,
		subscribers: make(map[string]map[string]bool),
		eventBus:    eventBus,
		wsHub:       wsHub,
		tailers:     make(map[string]*io.PipeReader),
		logger:      logrus.New(),
	}
}

// Start 启动日志流服务
func (ls *LogStreamer) Start() error {
	// 确保日志目录存在
	if err := os.MkdirAll(ls.logDir, 0755); err != nil {
		return fmt.Errorf("failed to create log directory: %w", err)
	}

	// 订阅进程事件
	ls.eventBus.Subscribe(events.EventTypeProcessStarted, ls.handleProcessStarted)
	ls.eventBus.Subscribe(events.EventTypeProcessStopped, ls.handleProcessStopped)

	ls.logger.Info("Log streamer started")
	return nil
}

// Subscribe 订阅进程日志
func (ls *LogStreamer) Subscribe(processID string) {
	ls.mu.Lock()
	defer ls.mu.Unlock()

	if ls.subscribers[processID] == nil {
		ls.subscribers[processID] = make(map[string]bool)
		// 启动日志追踪
		go ls.tailLogFile(processID)
	}
	ls.subscribers[processID]["global"] = true
}

// Unsubscribe 取消订阅
func (ls *LogStreamer) Unsubscribe(processID string) {
	ls.mu.Lock()
	defer ls.mu.Unlock()

	delete(ls.subscribers, processID)
	// 停止日志追踪
	if tailer, ok := ls.tailers[processID]; ok {
		tailer.Close()
		delete(ls.tailers, processID)
	}
}

// tailLogFile 追踪日志文件
func (ls *LogStreamer) tailLogFile(processID string) {
	logPath := filepath.Join(ls.logDir, processID+".log")
	
	// 等待文件创建
	for {
		if _, err := os.Stat(logPath); err == nil {
			break
		}
		time.Sleep(1 * time.Second)
	}

	file, err := os.Open(logPath)
	if err != nil {
		ls.logger.Errorf("Failed to open log file %s: %v", logPath, err)
		return
	}
	defer file.Close()

	// 移动到文件末尾
	if _, err := file.Seek(0, io.SeekEnd); err != nil {
		ls.logger.Errorf("Failed to seek log file %s: %v", logPath, err)
		return
	}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		entry := ls.parseLogLine(processID, line)
		if entry != nil {
			ls.broadcastLogEntry(entry)
		}
	}

	if err := scanner.Err(); err != nil {
		ls.logger.Errorf("Error reading log file %s: %v", logPath, err)
	}
}

// parseLogLine 解析日志行
func (ls *LogStreamer) parseLogLine(processID, line string) *LogEntry {
	// 简单的日志解析，可以根据需要扩展
	entry := &LogEntry{
		ID:        generateLogID(),
		ProcessID: processID,
		Timestamp: time.Now(),
		Stream:    "stdout", // 默认
		Content:   line,
	}

	// 尝试解析日志级别
	if strings.Contains(line, "[ERROR]") || strings.Contains(line, "ERROR:") {
		entry.Level = "error"
		entry.Stream = "stderr"
	} else if strings.Contains(line, "[WARN]") || strings.Contains(line, "WARN:") {
		entry.Level = "warn"
	} else if strings.Contains(line, "[INFO]") || strings.Contains(line, "INFO:") {
		entry.Level = "info"
	} else if strings.Contains(line, "[DEBUG]") || strings.Contains(line, "DEBUG:") {
		entry.Level = "debug"
	}

	return entry
}

// broadcastLogEntry 广播日志条目
func (ls *LogStreamer) broadcastLogEntry(entry *LogEntry) {
	// 发送到 WebSocket
	message := &websocket.WebSocketMessage{
		Type:      websocket.MessageTypeLogEntry,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"process_id": entry.ProcessID,
			"entry":      entry,
		},
	}
	ls.wsHub.SendToTopic("logs:"+entry.ProcessID, message)

	// 发送到事件总线
	event := events.NewEvent(events.EventTypeLogEntry, "logstream")
	event.Data["process_id"] = entry.ProcessID
	event.Data["entry"] = entry
	ls.eventBus.Publish(event)
}

// toJSON 转换为 JSON
func (ls *LogStreamer) toJSON(entry *LogEntry) string {
	data, _ := json.Marshal(entry)
	return string(data)
}

// handleProcessStarted 处理进程启动事件
func (ls *LogStreamer) handleProcessStarted(event *events.Event) {
	processID, ok := event.Data["process_id"].(string)
	if !ok {
		return
	}
	
	// 如果有订阅者，开始追踪日志
	ls.mu.RLock()
	if _, ok := ls.subscribers[processID]; ok {
		go ls.tailLogFile(processID)
	}
	ls.mu.RUnlock()
}

// handleProcessStopped 处理进程停止事件
func (ls *LogStreamer) handleProcessStopped(event *events.Event) {
	processID, ok := event.Data["process_id"].(string)
	if !ok {
		return
	}
	
	// 停止追踪
	ls.mu.Lock()
	if tailer, ok := ls.tailers[processID]; ok {
		tailer.Close()
		delete(ls.tailers, processID)
	}
	ls.mu.Unlock()
}

// GetRecentLogs 获取最近的日志
func (ls *LogStreamer) GetRecentLogs(processID string, limit int) ([]*LogEntry, error) {
	logPath := filepath.Join(ls.logDir, processID+".log")
	file, err := os.Open(logPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var entries []*LogEntry
	scanner := bufio.NewScanner(file)
	lines := make([]string, 0)

	// 读取所有行
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	// 取最后 N 行
	start := 0
	if len(lines) > limit {
		start = len(lines) - limit
	}

	for i := start; i < len(lines); i++ {
		entry := ls.parseLogLine(processID, lines[i])
		if entry != nil {
			entries = append(entries, entry)
		}
	}

	return entries, scanner.Err()
}

// generateLogID 生成日志 ID
func generateLogID() string {
	return "log_" + time.Now().Format("20060102150405") + "_" + 
		time.Now().Format("000000")
}
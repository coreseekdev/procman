package terminal

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/creack/pty"
	"github.com/coreseekdev/procman/pkg/events"
	"github.com/coreseekdev/procman/pkg/websocket"
	"github.com/sirupsen/logrus"
)

// TerminalSession 终端会话
type TerminalSession struct {
	ID           string
	ProcessID    string
	WorkingDir   string
	Command      string
	Env          []string
	Rows         int
	Cols         int
	pty          *os.File
	cmd          *exec.Cmd
	outputChan   chan []byte
	inputChan    chan []byte
	resizeChan   chan TerminalSize
	doneChan     chan struct{}
	mu           sync.RWMutex
	logger       *logrus.Logger
	eventBus     *events.EventBus
	wsHub        *websocket.Hub
	isActive     bool
	createdTime  time.Time
	lastActivity time.Time
}

// TerminalSize 终端尺寸
type TerminalSize struct {
	Rows uint16 `json:"rows"`
	Cols uint16 `json:"cols"`
}

// TerminalMessage 终端消息
type TerminalMessage struct {
	Type      string      `json:"type"`
	Data      interface{} `json:"data"`
	Timestamp time.Time   `json:"timestamp"`
}

// NewTerminalSession 创建新的终端会话
func NewTerminalSession(processID, workingDir, command string, env []string, rows, cols int, eventBus *events.EventBus, wsHub *websocket.Hub) *TerminalSession {
	return &TerminalSession{
		ID:          generateSessionID(),
		ProcessID:   processID,
		WorkingDir:  workingDir,
		Command:     command,
		Env:         env,
		Rows:        rows,
		Cols:        cols,
		outputChan:  make(chan []byte, 1024),
		inputChan:   make(chan []byte, 1024),
		resizeChan:  make(chan TerminalSize, 10),
		doneChan:    make(chan struct{}),
		logger:      logrus.New(),
		eventBus:    eventBus,
		wsHub:       wsHub,
		isActive:    false,
		createdTime: time.Now(),
	}
}

// Start 启动终端会话
func (ts *TerminalSession) Start() error {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	if ts.isActive {
		return fmt.Errorf("terminal session is already active")
	}

	// 创建命令
	ts.cmd = exec.Command("sh", "-c", ts.Command)
	ts.cmd.Dir = ts.WorkingDir
	ts.cmd.Env = append(os.Environ(), ts.Env...)

	// 创建 PTY
	ptyFile, err := pty.Start(ts.cmd)
	if err != nil {
		return fmt.Errorf("failed to start pty: %w", err)
	}
	ts.pty = ptyFile

	// 设置初始大小
	if err := pty.Setsize(ts.pty, &pty.Winsize{
		Rows: uint16(ts.Rows),
		Cols: uint16(ts.Cols),
	}); err != nil {
		ts.logger.Errorf("Failed to set initial pty size: %v", err)
	}

	ts.isActive = true
	ts.lastActivity = time.Now()

	// 启动 goroutines
	go ts.readOutput()
	go ts.processInput()
	go ts.monitorProcess()

	// 发送启动事件
	ts.sendEvent("session_started", map[string]interface{}{
		"session_id":   ts.ID,
		"process_id":   ts.ProcessID,
		"command":      ts.Command,
		"working_dir":  ts.WorkingDir,
		"rows":         ts.Rows,
		"cols":         ts.Cols,
		"created_time": ts.createdTime.Format(time.RFC3339),
	})

	ts.logger.Infof("Terminal session %s started for process %s", ts.ID, ts.ProcessID)
	return nil
}

// Stop 停止终端会话
func (ts *TerminalSession) Stop() error {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	if !ts.isActive {
		return nil
	}

	// 发送停止信号
	close(ts.doneChan)

	// 关闭 PTY
	if ts.pty != nil {
		ts.pty.Close()
	}

	// 终止进程
	if ts.cmd != nil && ts.cmd.Process != nil {
		ts.cmd.Process.Kill()
	}

	ts.isActive = false

	// 发送停止事件
	ts.sendEvent("session_stopped", map[string]interface{}{
		"session_id":   ts.ID,
		"process_id":   ts.ProcessID,
		"duration":    time.Since(ts.createdTime).String(),
	})

	ts.logger.Infof("Terminal session %s stopped", ts.ID)
	return nil
}

// Resize 调整终端大小
func (ts *TerminalSession) Resize(rows, cols int) error {
	ts.mu.RLock()
	if !ts.isActive {
		ts.mu.RUnlock()
		return fmt.Errorf("terminal session is not active")
	}
	ts.mu.RUnlock()

	ts.resizeChan <- TerminalSize{
		Rows: uint16(rows),
		Cols: uint16(cols),
	}

	ts.mu.Lock()
	ts.Rows = rows
	ts.Cols = cols
	ts.mu.Unlock()

	return nil
}

// WriteInput 写入输入到终端
func (ts *TerminalSession) WriteInput(data []byte) error {
	ts.mu.RLock()
	if !ts.isActive {
		ts.mu.RUnlock()
		return fmt.Errorf("terminal session is not active")
	}
	ts.mu.RUnlock()

	ts.inputChan <- data
	ts.lastActivity = time.Now()
	return nil
}

// IsActive 检查会话是否活跃
func (ts *TerminalSession) IsActive() bool {
	ts.mu.RLock()
	defer ts.mu.RUnlock()
	return ts.isActive
}

// GetInfo 获取会话信息
func (ts *TerminalSession) GetInfo() map[string]interface{} {
	ts.mu.RLock()
	defer ts.mu.RUnlock()

	return map[string]interface{}{
		"id":            ts.ID,
		"process_id":    ts.ProcessID,
		"command":       ts.Command,
		"working_dir":   ts.WorkingDir,
		"rows":          ts.Rows,
		"cols":          ts.Cols,
		"is_active":     ts.isActive,
		"created_time":  ts.createdTime.Format(time.RFC3339),
		"last_activity": ts.lastActivity.Format(time.RFC3339),
		"uptime":        time.Since(ts.createdTime).String(),
	}
}

// readOutput 读取终端输出
func (ts *TerminalSession) readOutput() {
	defer close(ts.outputChan)

	reader := bufio.NewReader(ts.pty)
	buffer := make([]byte, 4096)

	for {
		select {
		case <-ts.doneChan:
			return
		default:
			n, err := reader.Read(buffer)
			if err != nil {
				if err != io.EOF {
					ts.logger.Errorf("Error reading from pty: %v", err)
				}
				return
			}

			data := make([]byte, n)
			copy(data, buffer[:n])

			// 发送到输出通道
			select {
			case ts.outputChan <- data:
			case <-ts.doneChan:
				return
			}

			// 发送到 WebSocket
			ts.sendOutput(data)
		}
	}
}

// processInput 处理输入
func (ts *TerminalSession) processInput() {
	for {
		select {
		case data := <-ts.inputChan:
			if _, err := ts.pty.Write(data); err != nil {
				ts.logger.Errorf("Error writing to pty: %v", err)
				return
			}

		case size := <-ts.resizeChan:
			if err := pty.Setsize(ts.pty, &pty.Winsize{
				Rows: size.Rows,
				Cols: size.Cols,
			}); err != nil {
				ts.logger.Errorf("Failed to resize pty: %v", err)
			}

		case <-ts.doneChan:
			return
		}
	}
}

// monitorProcess 监控进程状态
func (ts *TerminalSession) monitorProcess() {
	if ts.cmd == nil || ts.cmd.Process == nil {
		return
	}

	err := ts.cmd.Wait()
	if err != nil {
		ts.logger.Errorf("Process exited with error: %v", err)
	} else {
		ts.logger.Infof("Process exited normally")
	}

	// 发送退出事件
	ts.sendEvent("process_exited", map[string]interface{}{
		"session_id": ts.ID,
		"process_id": ts.ProcessID,
		"exit_code":  ts.cmd.ProcessState.ExitCode(),
	})

	// 停止会话
	ts.Stop()
}

// sendOutput 发送输出到 WebSocket
func (ts *TerminalSession) sendOutput(data []byte) {
	// 确保数据是有效的 UTF-8
	if !utf8.Valid(data) {
		// 尝试修复无效的 UTF-8
		valid := make([]byte, 0, len(data))
		for i := 0; i < len(data); {
			r, size := utf8.DecodeRune(data[i:])
			if r != utf8.RuneError {
				valid = append(valid, data[i:i+size]...)
			}
			i += size
		}
		data = valid
	}

	message := &websocket.WebSocketMessage{
		Type:      websocket.MessageTypeTerminal,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"session_id": ts.ID,
			"process_id": ts.ProcessID,
			"type":       "output",
			"data":       string(data),
		},
	}

	ts.wsHub.SendToTopic("terminal:"+ts.ID, message)
}

// sendEvent 发送事件
func (ts *TerminalSession) sendEvent(eventType string, data map[string]interface{}) {
	event := events.NewEvent(events.EventTypeTerminal, "terminal")
	event.Data["session_id"] = ts.ID
	event.Data["event_type"] = eventType
	event.Data["process_id"] = ts.ProcessID
	
	for k, v := range data {
		event.Data[k] = v
	}

	ts.eventBus.Publish(event)
}

// generateSessionID 生成会话 ID
func generateSessionID() string {
	return "term_" + time.Now().Format("20060102150405") + "_" + 
		time.Now().Format("000000")
}

// TerminalManager 终端管理器
type TerminalManager struct {
	sessions   map[string]*TerminalSession
	mu         sync.RWMutex
	logger     *logrus.Logger
	eventBus   *events.EventBus
	wsHub      *websocket.Hub
	workingDir string
}

// NewTerminalManager 创建新的终端管理器
func NewTerminalManager(workingDir string, eventBus *events.EventBus, wsHub *websocket.Hub) *TerminalManager {
	return &TerminalManager{
		sessions:   make(map[string]*TerminalSession),
		logger:     logrus.New(),
		eventBus:   eventBus,
		wsHub:      wsHub,
		workingDir: workingDir,
	}
}

// CreateSession 创建新的终端会话
func (tm *TerminalManager) CreateSession(processID, command string, env []string, rows, cols int) (*TerminalSession, error) {
	session := NewTerminalSession(
		processID,
		tm.workingDir,
		command,
		env,
		rows,
		cols,
		tm.eventBus,
		tm.wsHub,
	)

	if err := session.Start(); err != nil {
		return nil, err
	}

	tm.mu.Lock()
	tm.sessions[session.ID] = session
	tm.mu.Unlock()

	tm.logger.Infof("Created terminal session %s for process %s", session.ID, processID)
	return session, nil
}

// GetSession 获取终端会话
func (tm *TerminalManager) GetSession(sessionID string) (*TerminalSession, error) {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	session, exists := tm.sessions[sessionID]
	if !exists {
		return nil, fmt.Errorf("session not found: %s", sessionID)
	}

	return session, nil
}

// GetSessionsByProcess 获取进程的所有会话
func (tm *TerminalManager) GetSessionsByProcess(processID string) []*TerminalSession {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	var sessions []*TerminalSession
	for _, session := range tm.sessions {
		if session.ProcessID == processID && session.IsActive() {
			sessions = append(sessions, session)
		}
	}

	return sessions
}

// GetAllSessions 获取所有会话
func (tm *TerminalManager) GetAllSessions() []map[string]interface{} {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	var sessions []map[string]interface{}
	for _, session := range tm.sessions {
		sessions = append(sessions, session.GetInfo())
	}

	return sessions
}

// CloseSession 关闭会话
func (tm *TerminalManager) CloseSession(sessionID string) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	session, exists := tm.sessions[sessionID]
	if !exists {
		return fmt.Errorf("session not found: %s", sessionID)
	}

	if err := session.Stop(); err != nil {
		return err
	}

	delete(tm.sessions, sessionID)
	tm.logger.Infof("Closed terminal session %s", sessionID)
	return nil
}

// CloseAllSessions 关闭所有会话
func (tm *TerminalManager) CloseAllSessions() {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	for _, session := range tm.sessions {
		session.Stop()
	}

	tm.sessions = make(map[string]*TerminalSession)
	tm.logger.Info("Closed all terminal sessions")
}

// HandleTerminalMessage 处理终端消息
func (tm *TerminalManager) HandleTerminalMessage(sessionID string, message []byte) error {
	var msg map[string]interface{}
	if err := json.Unmarshal(message, &msg); err != nil {
		return fmt.Errorf("failed to parse message: %w", err)
	}

	msgType, ok := msg["type"].(string)
	if !ok {
		return fmt.Errorf("message type not specified")
	}

	session, err := tm.GetSession(sessionID)
	if err != nil {
		return err
	}

	switch msgType {
	case "input":
		data, ok := msg["data"].(string)
		if !ok {
			return fmt.Errorf("invalid input data")
		}
		return session.WriteInput([]byte(data))

	case "resize":
		data, ok := msg["data"].(map[string]interface{})
		if !ok {
			return fmt.Errorf("invalid resize data")
		}
		rows, _ := data["rows"].(float64)
		cols, _ := data["cols"].(float64)
		return session.Resize(int(rows), int(cols))

	default:
		return fmt.Errorf("unknown message type: %s", msgType)
	}
}
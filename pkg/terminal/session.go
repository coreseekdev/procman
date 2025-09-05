package terminal

import (
	"bufio"
	"container/list"
	"context"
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
	SessionKey   string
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
	outputBuffer *OutputBuffer
	inputCtx     context.Context
	inputCancel  context.CancelFunc
	inputActive  bool  // 跟踪输入处理goroutine是否活跃
}

// OutputBuffer 输出缓冲区
type OutputBuffer struct {
	mu     sync.Mutex
	buffer *list.List
	limit  int
}

// NewOutputBuffer 创建新的输出缓冲区
func NewOutputBuffer(limit int) *OutputBuffer {
	return &OutputBuffer{
		buffer: list.New(),
		limit:  limit,
	}
}

// Write 写入数据到缓冲区
func (ob *OutputBuffer) Write(data []byte) {
	ob.mu.Lock()
	defer ob.mu.Unlock()

	// 添加新数据
	ob.buffer.PushBack(data)

	// 如果超过限制，移除最旧的数据
	for ob.buffer.Len() > 0 && ob.buffer.Len() > ob.limit {
		ob.buffer.Remove(ob.buffer.Front())
	}
}

// ReadAll 读取所有数据
func (ob *OutputBuffer) ReadAll() [][]byte {
	ob.mu.Lock()
	defer ob.mu.Unlock()

	var result [][]byte
	for elem := ob.buffer.Front(); elem != nil; elem = elem.Next() {
		result = append(result, elem.Value.([]byte))
	}
	return result
}

// Clear 清空缓冲区
func (ob *OutputBuffer) Clear() {
	ob.mu.Lock()
	defer ob.mu.Unlock()
	ob.buffer.Init()
}

// Len 获取缓冲区长度
func (ob *OutputBuffer) Len() int {
	ob.mu.Lock()
	defer ob.mu.Unlock()
	return ob.buffer.Len()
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
func NewTerminalSession(processID, workingDir, command string, env []string, rows, cols int, eventBus *events.EventBus, wsHub *websocket.Hub, sessionKey string) *TerminalSession {
	inputCtx, inputCancel := context.WithCancel(context.Background())
	
	return &TerminalSession{
		ID:           generateSessionID(),
		SessionKey:   sessionKey,
		ProcessID:    processID,
		WorkingDir:   workingDir,
		Command:      command,
		Env:          env,
		Rows:         rows,
		Cols:         cols,
		outputChan:   make(chan []byte, 1024),
		inputChan:    make(chan []byte, 1024),
		resizeChan:   make(chan TerminalSize, 10),
		doneChan:     make(chan struct{}),
		logger:       logrus.New(),
		eventBus:     eventBus,
		wsHub:        wsHub,
		isActive:     false,
		createdTime:  time.Now(),
		outputBuffer: NewOutputBuffer(128 * 1024), // 128K buffer
		inputCtx:     inputCtx,
		inputCancel:  inputCancel,
		inputActive:  false,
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
	go ts.startInputProcessor()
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

	// 取消输入处理goroutine
	if ts.inputCancel != nil {
		ts.logger.Infof("Cancelling input processor for session %s (stop)", ts.ID)
		ts.inputCancel()
		ts.inputCancel = nil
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

	// Generate a title based on command or use a default
	title := "Terminal"
	if ts.Command != "" {
		if len(ts.Command) > 20 {
			title = ts.Command[:20] + "..."
		} else {
			title = ts.Command
		}
	}

	return map[string]interface{}{
		"id":            ts.ID,
		"session_key":   ts.SessionKey,
		"process_id":    ts.ProcessID,
		"command":       ts.Command,
		"title":         title,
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

			// 写入输出缓冲区
			ts.outputBuffer.Write(data)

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

// startInputProcessor 启动输入处理器
func (ts *TerminalSession) startInputProcessor() {
	ts.mu.Lock()
	if ts.inputActive {
		ts.mu.Unlock()
		ts.logger.Warnf("Input processor already active for session %s", ts.ID)
		return
	}
	ts.inputActive = true
	ts.mu.Unlock()

	defer func() {
		ts.mu.Lock()
		ts.inputActive = false
		ts.mu.Unlock()
		ts.logger.Infof("Input processor stopped for session %s", ts.ID)
	}()

	ts.processInputWithContext()
}

// processInputWithContext 使用上下文处理输入
func (ts *TerminalSession) processInputWithContext() {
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

		case <-ts.inputCtx.Done():
			ts.logger.Infof("Input processor cancelled for session %s", ts.ID)
			return
		case <-ts.doneChan:
			ts.logger.Infof("Input processor stopped by doneChan for session %s", ts.ID)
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
	// 确保数据是有效的 UTF-8，但不要破坏中文字符
	// 中文字符在 UTF-8 中占用 3-4 个字节，我们需要正确处理
	if !utf8.Valid(data) {
		// 如果数据不是有效的 UTF-8，尝试修复但不破坏多字节字符
		valid := make([]byte, 0, len(data))
		i := 0
		for i < len(data) {
			r, size := utf8.DecodeRune(data[i:])
			if r != utf8.RuneError {
				// 有效字符，直接添加
				valid = append(valid, data[i:i+size]...)
				i += size
			} else {
				// 无效字符，跳过或替换
				valid = append(valid, '?')
				i += 1
			}
		}
		data = valid
	}

	// 直接使用原始字节数据，避免在转换过程中丢失信息
	// 前端会通过 WebSocket 协议处理器接收数据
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

// DetachWebSocket 分离WebSocket连接但保持PTY运行
func (ts *TerminalSession) DetachWebSocket() {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	
	// 取消输入处理goroutine
	if ts.inputCancel != nil {
		ts.logger.Infof("Cancelling input processor for session %s", ts.ID)
		ts.inputCancel()
		ts.inputCancel = nil
	}
	
	// 等待输入处理goroutine退出
	if ts.inputActive {
		ts.logger.Infof("Waiting for input processor to stop for session %s", ts.ID)
		// 给一些时间让goroutine退出
		timeout := time.After(500 * time.Millisecond)
		ticker := time.NewTicker(50 * time.Millisecond)
		defer ticker.Stop()
		
	waitLoop:
		for {
			select {
			case <-ticker.C:
				if !ts.inputActive {
					break waitLoop
				}
			case <-timeout:
				ts.logger.Debugf("Timeout waiting for input processor to stop for session %s", ts.ID)
				break waitLoop
			}
		}
	}
	
	ts.logger.Infof("Terminal session %s detached from WebSocket", ts.ID)
}

// ReattachWebSocket 重新附加WebSocket连接
func (ts *TerminalSession) ReattachWebSocket() {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	
	// 创建新的上下文
	inputCtx, inputCancel := context.WithCancel(context.Background())
	ts.inputCtx = inputCtx
	ts.inputCancel = inputCancel
	
	// 启动输入处理goroutine
	go ts.startInputProcessor()
	
	ts.logger.Infof("Terminal session %s reattached to WebSocket", ts.ID)
}

// GetBufferedOutput 获取缓冲的输出
func (ts *TerminalSession) GetBufferedOutput() [][]byte {
	return ts.outputBuffer.ReadAll()
}

// IsAlive 检查会话是否存活
func (ts *TerminalSession) IsAlive() bool {
	ts.mu.RLock()
	defer ts.mu.RUnlock()
	
	return ts.isActive && ts.cmd != nil && ts.cmd.Process != nil
}

// generateSessionID 生成会话 ID
func generateSessionID() string {
	return "term_" + time.Now().Format("20060102150405") + "_" + 
		time.Now().Format("000000")
}

// TerminalManager 终端管理器
type TerminalManager struct {
	sessions     map[string]*TerminalSession
	sessionsByKey map[string]*TerminalSession
	mu           sync.RWMutex
	logger       *logrus.Logger
	eventBus     *events.EventBus
	wsHub        *websocket.Hub
	workingDir   string
}

// NewTerminalManager 创建新的终端管理器
func NewTerminalManager(workingDir string, eventBus *events.EventBus, wsHub *websocket.Hub) *TerminalManager {
	return &TerminalManager{
		sessions:     make(map[string]*TerminalSession),
		sessionsByKey: make(map[string]*TerminalSession),
		logger:       logrus.New(),
		eventBus:     eventBus,
		wsHub:        wsHub,
		workingDir:   workingDir,
	}
}

// CreateSession 创建新的终端会话
func (tm *TerminalManager) CreateSession(processID, command string, env []string, rows, cols int) (*TerminalSession, error) {
	return tm.CreateSessionWithKey(processID, command, env, rows, cols, "")
}

// CreateSessionWithKey 创建带有session key的终端会话
func (tm *TerminalManager) CreateSessionWithKey(processID, command string, env []string, rows, cols int, sessionKey string) (*TerminalSession, error) {
	session := NewTerminalSession(
		processID,
		tm.workingDir,
		command,
		env,
		rows,
		cols,
		tm.eventBus,
		tm.wsHub,
		sessionKey,
	)

	if err := session.Start(); err != nil {
		return nil, err
	}

	tm.mu.Lock()
	tm.sessions[session.ID] = session
	if sessionKey != "" {
		tm.sessionsByKey[sessionKey] = session
	}
	tm.mu.Unlock()

	tm.logger.Infof("Created terminal session %s with key %s for process %s", session.ID, sessionKey, processID)
	return session, nil
}

// GetSessionByKey 根据session key获取会话
func (tm *TerminalManager) GetSessionByKey(sessionKey string) (*TerminalSession, error) {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	session, exists := tm.sessionsByKey[sessionKey]
	if !exists {
		return nil, fmt.Errorf("session not found for key: %s", sessionKey)
	}

	return session, nil
}

// DetachSession 分离会话的WebSocket连接
func (tm *TerminalManager) DetachSession(sessionID string) error {
	tm.mu.RLock()
	session, exists := tm.sessions[sessionID]
	tm.mu.RUnlock()

	if !exists {
		return fmt.Errorf("session not found: %s", sessionID)
	}

	session.DetachWebSocket()
	return nil
}

// ReattachSession 重新附加会话的WebSocket连接
func (tm *TerminalManager) ReattachSession(sessionID string) error {
	tm.mu.RLock()
	session, exists := tm.sessions[sessionID]
	tm.mu.RUnlock()

	if !exists {
		return fmt.Errorf("session not found: %s", sessionID)
	}

	session.ReattachWebSocket()
	return nil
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
	if session.SessionKey != "" {
		delete(tm.sessionsByKey, session.SessionKey)
	}
	tm.logger.Infof("Closed terminal session %s with key %s", sessionID, session.SessionKey)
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
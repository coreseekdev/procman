package terminal

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync"

	wslib "github.com/gorilla/websocket"
	"github.com/sirupsen/logrus"
)

// Protocol message types
const (
	// Client to Server messages
	MsgInput  = '1' // User input
	MsgPing   = '2' // Ping
	MsgResize = '3' // Terminal resize
	
	// Server to Client messages
	MsgOutput        = '1' // Terminal output
	MsgPong          = '2' // Pong response
	MsgSetWindowTitle = '3' // Set window title
)

// TerminalProtocol 终端协议处理器
type TerminalProtocol struct {
	session      *TerminalSession
	conn         *wslib.Conn
	logger       *logrus.Logger
	bufferSize   int
	writeMutex   sync.Mutex
	connClosed   bool
	connMutex    sync.RWMutex
	readDoneChan chan struct{}
}

// ProtocolMessage 协议消息
type ProtocolMessage struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

// ResizeMessage 调整大小消息
type ResizeMessage struct {
	Rows uint16 `json:"rows"`
	Cols uint16 `json:"cols"`
}

// InputMessage 输入消息
type InputMessage struct {
	Data string `json:"data"`
}

// NewTerminalProtocol 创建新的终端协议处理器
func NewTerminalProtocol(session *TerminalSession, conn *wslib.Conn) *TerminalProtocol {
	return &TerminalProtocol{
		session:      session,
		conn:         conn,
		logger:       logrus.New(),
		bufferSize:   1024,
		connClosed:   false,
		readDoneChan: make(chan struct{}),
	}
}

// HandleConnection 处理WebSocket连接
func (tp *TerminalProtocol) HandleConnection() {
	defer func() {
		tp.conn.Close()
		// 停止读取goroutine
		close(tp.readDoneChan)
		// 不停止session，只分离WebSocket连接
		tp.session.DetachWebSocket()
	}()

	// 发送初始化消息
	tp.sendInitializeMessage()

	// 发送缓冲的输出
	tp.sendBufferedOutput()

	// 启动读取goroutine
	go tp.readFromTerminal()
	
	// 处理WebSocket消息
	tp.handleWebSocketMessages()
}

// sendInitializeMessage 发送初始化消息
func (tp *TerminalProtocol) sendInitializeMessage() {
	// 发送窗口标题
	tp.sendSetTitle("Procman Terminal")
	
	// 发送终端大小
	tp.sendResize(tp.session.Rows, tp.session.Cols)
}

// sendBufferedOutput 发送缓冲的输出
func (tp *TerminalProtocol) sendBufferedOutput() {
	bufferedOutput := tp.session.GetBufferedOutput()
	for _, data := range bufferedOutput {
		tp.sendOutput(data)
	}
}

// readFromTerminal 从终端读取数据并发送到WebSocket
func (tp *TerminalProtocol) readFromTerminal() {
	defer func() {
		tp.logger.Infof("readFromTerminal goroutine stopped for session %s", tp.session.ID)
	}()

	for {
		select {
		case <-tp.readDoneChan:
			tp.logger.Infof("readFromTerminal received done signal for session %s", tp.session.ID)
			return
		case <-tp.session.doneChan:
			tp.logger.Infof("readFromTerminal received session done signal for session %s", tp.session.ID)
			return
		case data := <-tp.session.outputChan:
			tp.sendOutput(data)
		}
	}
}

// handleWebSocketMessages 处理WebSocket消息
func (tp *TerminalProtocol) handleWebSocketMessages() {
	for {
		_, message, err := tp.conn.ReadMessage()
		if err != nil {
			if wslib.IsUnexpectedCloseError(err, wslib.CloseGoingAway, wslib.CloseNormalClosure) {
				tp.logger.Printf("WebSocket error: %v", err)
			}
			return
		}

		tp.handleMessage(message)
	}
}

// handleMessage 处理接收到的消息
func (tp *TerminalProtocol) handleMessage(data []byte) {
	if len(data) == 0 {
		return
	}

	switch data[0] {
	case MsgInput:
		tp.handleInput(data[1:])
	case MsgPing:
		tp.handlePing()
	case MsgResize:
		tp.handleResize(data[1:])
	default:
		tp.logger.Printf("Unknown message type: %c", data[0])
	}
}

// handleInput 处理输入消息
func (tp *TerminalProtocol) handleInput(data []byte) {
	if len(data) == 0 {
		return
	}

	// 尝试解析为JSON格式
	var msg InputMessage
	if err := json.Unmarshal(data, &msg); err == nil {
		// JSON格式，解码base64数据
		if decoded, err := base64.StdEncoding.DecodeString(msg.Data); err == nil {
			tp.session.inputChan <- decoded
		}
	} else {
		// 尝试直接解析为base64
		if decoded, err := base64.StdEncoding.DecodeString(string(data)); err == nil {
			tp.session.inputChan <- decoded
		} else {
			// 直接发送原始数据
			tp.session.inputChan <- data
		}
	}
}

// handlePing 处理ping消息
func (tp *TerminalProtocol) handlePing() {
	tp.sendPong()
}

// handleResize 处理调整大小消息
func (tp *TerminalProtocol) handleResize(data []byte) {
	var resizeMsg ResizeMessage
	if err := json.Unmarshal(data, &resizeMsg); err == nil {
		tp.session.resizeChan <- TerminalSize{
			Rows: resizeMsg.Rows,
			Cols: resizeMsg.Cols,
		}
	}
}

// sendOutput 发送输出数据
func (tp *TerminalProtocol) sendOutput(data []byte) {
	tp.connMutex.RLock()
	if tp.connClosed {
		tp.connMutex.RUnlock()
		return
	}
	tp.connMutex.RUnlock()

	encoded := base64.StdEncoding.EncodeToString(data)
	tp.writeMessage(MsgOutput, encoded)
}

// sendPong 发送pong响应
func (tp *TerminalProtocol) sendPong() {
	tp.writeMessage(MsgPong, "")
}

// sendSetTitle 发送窗口标题
func (tp *TerminalProtocol) sendSetTitle(title string) {
	tp.writeMessage(MsgSetWindowTitle, title)
}

// sendResize 发送调整大小消息
func (tp *TerminalProtocol) sendResize(rows, cols int) {
	resizeMsg := ResizeMessage{
		Rows: uint16(rows),
		Cols: uint16(cols),
	}
	data, _ := json.Marshal(resizeMsg)
	tp.writeMessage(MsgResize, string(data))
}

// writeMessage 写入消息
func (tp *TerminalProtocol) writeMessage(msgType byte, data string) {
	tp.writeMutex.Lock()
	defer tp.writeMutex.Unlock()

	tp.connMutex.RLock()
	if tp.connClosed {
		tp.connMutex.RUnlock()
		return
	}
	tp.connMutex.RUnlock()

	message := make([]byte, 0, len(data)+1)
	message = append(message, msgType)
	message = append(message, data...)

	err := tp.conn.WriteMessage(wslib.TextMessage, message)
	if err != nil {
		tp.logger.Debugf("Failed to write message: %v", err)
		// 如果连接关闭，标记连接状态
		if wslib.IsUnexpectedCloseError(err, wslib.CloseGoingAway, wslib.CloseNormalClosure) {
			tp.connMutex.Lock()
			tp.connClosed = true
			tp.connMutex.Unlock()
		}
	}
}

// WebSocketTerminalHandler WebSocket终端处理器
type WebSocketTerminalHandler struct {
	terminalMgr *TerminalManager
	upgrader    *wslib.Upgrader
	logger      *logrus.Logger
}

// NewWebSocketTerminalHandler 创建新的WebSocket终端处理器
func NewWebSocketTerminalHandler(tm *TerminalManager) *WebSocketTerminalHandler {
	return &WebSocketTerminalHandler{
		terminalMgr: tm,
		upgrader: &wslib.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				return true // 允许所有来源，生产环境中应该限制
			},
		},
		logger: logrus.New(),
	}
}

// HandleWebSocket 处理WebSocket连接
func (h *WebSocketTerminalHandler) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	// 从WebSocket子协议中获取认证token
	var token string
	subprotocols := r.Header.Get("Sec-WebSocket-Protocol")
	if subprotocols != "" {
		// 解析子协议: "token, actual_token_value"
		parts := strings.Split(subprotocols, ", ")
		if len(parts) == 2 && parts[0] == "token" {
			token = parts[1]
		}
	}
	
	// 如果子协议中没有token，尝试从Authorization头获取
	if token == "" {
		auth := r.Header.Get("Authorization")
		if strings.HasPrefix(auth, "Bearer ") {
			token = auth[7:]
		}
	}

	// 验证token是否存在
	if token == "" {
		h.logger.Printf("No token provided for WebSocket connection")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// 升级为WebSocket连接，设置响应头以确认子协议
	responseHeader := http.Header{}
	if subprotocols != "" {
		responseHeader.Set("Sec-WebSocket-Protocol", "token")
	}
	conn, err := h.upgrader.Upgrade(w, r, responseHeader)
	if err != nil {
		h.logger.Printf("Failed to upgrade to WebSocket: %v", err)
		return
	}
	defer conn.Close()

	// 从URL参数中获取终端配置
	query := r.URL.Query()
	
	// 获取终端大小
	rows, _ := strconv.Atoi(query.Get("rows"))
	if rows == 0 {
		rows = 24
	}
	cols, _ := strconv.Atoi(query.Get("cols"))
	if cols == 0 {
		cols = 80
	}

	// 获取工作目录和命令
	workingDir := query.Get("dir")
	if workingDir == "" {
		workingDir = "."
	}
	command := query.Get("command")
	if command == "" {
		command = "bash" // 默认使用bash
	}

	// 获取session key
	sessionKey := query.Get("session_key")
	
	var session *TerminalSession

	// 如果有session key，尝试恢复现有会话
	if sessionKey != "" {
		var sessionErr error
		session, sessionErr = h.terminalMgr.GetSessionByKey(sessionKey)
		if sessionErr == nil && session.IsAlive() {
			// 恢复现有会话
			h.logger.Printf("Restoring existing session with key: %s", sessionKey)
			session.ReattachWebSocket()
		} else {
			// 创建新会话
			session, sessionErr = h.terminalMgr.CreateSessionWithKey(
				"websocket-"+conn.RemoteAddr().String(),
				command,
				[]string{},
				rows,
				cols,
				sessionKey,
			)
			if sessionErr != nil {
				h.logger.Printf("Failed to create terminal session: %v", sessionErr)
				return
			}
		}
	} else {
		// 没有session key，创建普通会话
		var sessionErr error
		session, sessionErr = h.terminalMgr.CreateSession(
			"websocket-"+conn.RemoteAddr().String(),
			command,
			[]string{},
			rows,
			cols,
		)
		if sessionErr != nil {
			h.logger.Printf("Failed to create terminal session: %v", sessionErr)
			return
		}
	}

	// 创建协议处理器
	protocol := NewTerminalProtocol(session, conn)

	// 处理连接
	protocol.HandleConnection()

	// 只有在没有session key的情况下才关闭会话
	if sessionKey == "" {
		h.terminalMgr.CloseSession(session.ID)
		h.logger.Printf("WebSocket terminal session closed: %s", session.ID)
	} else {
		h.logger.Printf("WebSocket terminal session detached (session preserved): %s", session.ID)
	}
}
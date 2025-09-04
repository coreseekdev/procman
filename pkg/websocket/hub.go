package websocket

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coreseekdev/procman/pkg/auth"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins in development
	},
}

// MessageType 定义 WebSocket 消息类型
type MessageType string

const (
	MessageTypeProcessUpdate MessageType = "process_update"
	MessageTypeLogEntry     MessageType = "log_entry"
	MessageTypeTerminal     MessageType = "terminal"
	MessageTypeTerminalInput MessageType = "terminal_input"
	MessageTypeTerminalResize MessageType = "terminal_resize"
	MessageTypeError        MessageType = "error"
	MessageTypePong         MessageType = "pong"
)

// WebSocketMessage WebSocket 消息结构
type WebSocketMessage struct {
	Type      MessageType             `json:"type"`
	Timestamp time.Time              `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
}

// Client WebSocket 客户端
type Client struct {
	ID        string
	Conn      *websocket.Conn
	Send      chan []byte
	manager   *Hub
	subscribe map[string]bool // 订阅的主题
	terminalManager interface{} // 终端管理器接口
}

// Hub WebSocket 中心
type Hub struct {
	clients    map[*Client]bool
	register   chan *Client
	unregister chan *Client
	broadcast  chan *WebSocketMessage
	topics     map[string]map[*Client]bool // 主题订阅
	mu         sync.RWMutex
	terminalManager interface{} // 终端管理器接口
}

// NewHub 创建新的 WebSocket 中心
func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan *WebSocketMessage, 256),
		topics:     make(map[string]map[*Client]bool),
	}
}

// Run 运行 WebSocket 中心
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()
			log.Printf("Client %s connected", client.ID)

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.Send)
				// 从所有主题中移除
				for topic := range client.subscribe {
					if subs, ok := h.topics[topic]; ok {
						delete(subs, client)
					}
				}
			}
			h.mu.Unlock()
			log.Printf("Client %s disconnected", client.ID)

		case message := <-h.broadcast:
			h.mu.RLock()
			// 广播给订阅了相关主题的客户端
			if topic, ok := message.Data["topic"].(string); ok {
				if subs, ok := h.topics[topic]; ok {
					for client := range subs {
						select {
						case client.Send <- message.Serialize():
						default:
							close(client.Send)
							delete(h.clients, client)
						}
					}
				}
			} else {
				// 广播给所有客户端
				for client := range h.clients {
					select {
					case client.Send <- message.Serialize():
					default:
						close(client.Send)
						delete(h.clients, client)
					}
				}
			}
			h.mu.RUnlock()
		}
	}
}

// Subscribe 订阅主题
func (h *Hub) Subscribe(client *Client, topic string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	
	if h.topics[topic] == nil {
		h.topics[topic] = make(map[*Client]bool)
	}
	h.topics[topic][client] = true
	client.subscribe[topic] = true
}

// Unsubscribe 取消订阅主题
func (h *Hub) Unsubscribe(client *Client, topic string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	
	if subs, ok := h.topics[topic]; ok {
		delete(subs, client)
	}
	delete(client.subscribe, topic)
}

// Broadcast 广播消息
func (h *Hub) Broadcast(message *WebSocketMessage) {
	h.broadcast <- message
}

// SendToTopic 发送消息到特定主题
func (h *Hub) SendToTopic(topic string, message *WebSocketMessage) {
	// 添加主题信息
	if message.Data == nil {
		message.Data = make(map[string]interface{})
	}
	message.Data["topic"] = topic
	h.broadcast <- message
}

// SetTerminalManager 设置终端管理器
func (h *Hub) SetTerminalManager(tm interface{}) {
	h.terminalManager = tm
}

// Serialize 序列化消息
func (m *WebSocketMessage) Serialize() []byte {
	data, _ := json.Marshal(m)
	return data
}

// NewClient 创建新的 WebSocket 客户端
func NewClient(conn *websocket.Conn, manager *Hub) *Client {
	return &Client{
		ID:        generateClientID(),
		Conn:      conn,
		Send:      make(chan []byte, 256),
		manager:   manager,
		subscribe: make(map[string]bool),
		terminalManager: manager.terminalManager,
	}
}

// ReadPump 读取 pump
func (c *Client) ReadPump() {
	defer func() {
		c.manager.unregister <- c
		c.Conn.Close()
	}()

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("error: %v", err)
			}
			break
		}

		// 处理客户端消息
		c.handleClientMessage(message)
	}
}

// WritePump 写入 pump
func (c *Client) WritePump() {
	ticker := time.NewTicker(50 * time.Second)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			err := c.Conn.WriteMessage(websocket.TextMessage, message)
			if err != nil {
				log.Printf("error: %v", err)
				return
			}

		case <-ticker.C:
			// 发送 ping
			c.Conn.WriteMessage(websocket.PingMessage, []byte{})
		}
	}
}

// handleClientMessage 处理客户端消息
func (c *Client) handleClientMessage(message []byte) {
	var msg map[string]interface{}
	if err := json.Unmarshal(message, &msg); err != nil {
		log.Printf("error parsing message: %v", err)
		return
	}

	switch msg["type"] {
	case "subscribe":
		if topic, ok := msg["topic"].(string); ok {
			c.manager.Subscribe(c, topic)
		}
	case "unsubscribe":
		if topic, ok := msg["topic"].(string); ok {
			c.manager.Unsubscribe(c, topic)
		}
	case "ping":
		// 响应 pong
		pong := &WebSocketMessage{
			Type:      MessageTypePong,
			Timestamp: time.Now(),
			Data:      map[string]interface{}{"timestamp": time.Now().Format(time.RFC3339)},
		}
		c.Send <- pong.Serialize()
	case "terminal_input":
		c.handleTerminalInput(msg)
	case "terminal_resize":
		c.handleTerminalResize(msg)
	}
}

// handleTerminalInput 处理终端输入
func (c *Client) handleTerminalInput(msg map[string]interface{}) {
	if c.terminalManager == nil {
		return
	}

	sessionID, ok := msg["session_id"].(string)
	if !ok {
		log.Printf("terminal_input: missing session_id")
		return
	}

	data, ok := msg["data"].(string)
	if !ok {
		log.Printf("terminal_input: missing data")
		return
	}

	// 使用类型断言调用终端管理器的方法
	if tm, ok := c.terminalManager.(interface {
		HandleTerminalMessage(string, []byte) error
	}); ok {
		inputMsg := map[string]interface{}{
			"type": "input",
			"data": data,
		}
		msgBytes, _ := json.Marshal(inputMsg)
		if err := tm.HandleTerminalMessage(sessionID, msgBytes); err != nil {
			log.Printf("Error handling terminal input: %v", err)
		}
	}
}

// handleTerminalResize 处理终端尺寸调整
func (c *Client) handleTerminalResize(msg map[string]interface{}) {
	if c.terminalManager == nil {
		return
	}

	sessionID, ok := msg["session_id"].(string)
	if !ok {
		log.Printf("terminal_resize: missing session_id")
		return
	}

	rows, rowsOk := msg["rows"].(float64)
	cols, colsOk := msg["cols"].(float64)
	if !rowsOk || !colsOk {
		log.Printf("terminal_resize: missing rows or cols")
		return
	}

	// 使用类型断言调用终端管理器的方法
	if tm, ok := c.terminalManager.(interface {
		HandleTerminalMessage(string, []byte) error
	}); ok {
		resizeMsg := map[string]interface{}{
			"type": "resize",
			"data": map[string]interface{}{
				"rows": int(rows),
				"cols": int(cols),
			},
		}
		msgBytes, _ := json.Marshal(resizeMsg)
		if err := tm.HandleTerminalMessage(sessionID, msgBytes); err != nil {
			log.Printf("Error handling terminal resize: %v", err)
		}
	}
}

// generateClientID 生成客户端 ID
func generateClientID() string {
	return "client_" + time.Now().Format("20060102150405") + "_" + 
		time.Now().Format("000000")
}

// HandleWebSocket 处理 WebSocket 连接
func HandleWebSocket(hub *Hub, w http.ResponseWriter, r *http.Request) {
	// 从查询参数中获取 token
	token := r.URL.Query().Get("token")
	if token == "" {
		// 也可以从 Authorization header 获取
		authHeader := r.Header.Get("Authorization")
		if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
			token = authHeader[7:]
		}
	}

	// 验证 token
	if token != "" {
		jwtManager := auth.NewJWTManager()
		claims, err := jwtManager.Verify(token)
		if err != nil {
			log.Printf("WebSocket authentication failed: %v", err)
			// 返回 401 并关闭连接
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		log.Printf("WebSocket authenticated user: %s", claims.Username)
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

	client := NewClient(conn, hub)
	hub.register <- client

	// 启动读写 pump
	go client.WritePump()
	go client.ReadPump()
}
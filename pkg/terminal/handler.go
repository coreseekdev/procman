package terminal

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"

	"github.com/coreseekdev/procman/pkg/websocket"
	"github.com/gin-gonic/gin"
)

// HTTPHandler 终端 HTTP 处理器
type HTTPHandler struct {
	terminalMgr   *TerminalManager
	wsHub         *websocket.Hub
}

// NewHTTPHandler 创建新的 HTTP 处理器
func NewHTTPHandler(tm *TerminalManager, wsHub *websocket.Hub) *HTTPHandler {
	return &HTTPHandler{
		terminalMgr: tm,
		wsHub:       wsHub,
	}
}

// SetupRoutes 设置路由
func (h *HTTPHandler) SetupRoutes(router *gin.RouterGroup) {
	term := router.Group("/terminal")
	{
		term.POST("/sessions", h.createSession)
		term.POST("/sessions/new", h.createNewTerminal)
		term.GET("/sessions", h.listSessions)
		term.GET("/sessions/:id", h.getSession)
		term.DELETE("/sessions/:id", h.closeSession)
		term.POST("/sessions/:id/resize", h.resizeSession)
		term.POST("/sessions/:id/input", h.sendInput)
	}
}

// createSession 创建终端会话
func (h *HTTPHandler) createSession(c *gin.Context) {
	var req struct {
		ProcessID  string   `json:"process_id"`
		Command    string   `json:"command"`
		Env        []string `json:"env"`
		Rows       int      `json:"rows"`
		Cols       int      `json:"cols"`
		WorkingDir string   `json:"working_dir"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 设置默认值
	if req.Rows == 0 {
		req.Rows = 24
	}
	if req.Cols == 0 {
		req.Cols = 80
	}
	if req.WorkingDir == "" {
		req.WorkingDir = "."
	}

	session, err := h.terminalMgr.CreateSession(
		req.ProcessID,
		req.Command,
		req.Env,
		req.Rows,
		req.Cols,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"session_id": session.ID,
		"info":       session.GetInfo(),
	})
}

// createNewTerminal 创建新的终端会话（带随机session_key）
func (h *HTTPHandler) createNewTerminal(c *gin.Context) {
	var req struct {
		Rows int `json:"rows"`
		Cols int `json:"cols"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 设置默认值
	if req.Rows == 0 {
		req.Rows = 24
	}
	if req.Cols == 0 {
		req.Cols = 80
	}

	// 生成随机session_key
	sessionKey := generateRandomSessionKey()

	session, err := h.terminalMgr.CreateSessionWithKey(
		"terminal", // processID
		"bash",     // command
		[]string{}, // env
		req.Rows,
		req.Cols,
		sessionKey,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"session_id":  session.ID,
		"session_key": sessionKey,
		"info":        session.GetInfo(),
	})
}

// generateRandomSessionKey 生成随机session key
func generateRandomSessionKey() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// listSessions 列出所有会话
func (h *HTTPHandler) listSessions(c *gin.Context) {
	sessions := h.terminalMgr.GetAllSessions()
	c.JSON(http.StatusOK, gin.H{
		"sessions": sessions,
		"count":    len(sessions),
	})
}

// getSession 获取会话信息
func (h *HTTPHandler) getSession(c *gin.Context) {
	sessionID := c.Param("id")
	
	session, err := h.terminalMgr.GetSession(sessionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"session": session.GetInfo(),
	})
}

// closeSession 关闭会话
func (h *HTTPHandler) closeSession(c *gin.Context) {
	sessionID := c.Param("id")
	
	if err := h.terminalMgr.CloseSession(sessionID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Session closed successfully",
	})
}

// resizeSession 调整终端大小
func (h *HTTPHandler) resizeSession(c *gin.Context) {
	sessionID := c.Param("id")
	
	var req struct {
		Rows int `json:"rows"`
		Cols int `json:"cols"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	session, err := h.terminalMgr.GetSession(sessionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	if err := session.Resize(req.Rows, req.Cols); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Terminal resized successfully",
	})
}

// sendInput 发送输入到终端
func (h *HTTPHandler) sendInput(c *gin.Context) {
	sessionID := c.Param("id")
	
	var req struct {
		Data string `json:"data"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	session, err := h.terminalMgr.GetSession(sessionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	if err := session.WriteInput([]byte(req.Data)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Input sent successfully",
	})
}

// HandleTerminalWebSocket 处理终端 WebSocket 连接
func (h *HTTPHandler) HandleTerminalWebSocket(w http.ResponseWriter, r *http.Request) {
	// 从 URL 参数获取会话 ID
	sessionID := r.URL.Query().Get("session_id")
	if sessionID == "" {
		http.Error(w, "session_id required", http.StatusBadRequest)
		return
	}

	// 检查会话是否存在
	_, err := h.terminalMgr.GetSession(sessionID)
	if err != nil {
		http.Error(w, "Session not found", http.StatusNotFound)
		return
	}

	// 创建 WebSocket 处理器包装器
	wsHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 使用通用的 WebSocket 处理器
		websocket.HandleWebSocket(h.wsHub, w, r)
	})

	// 设置 WebSocket 子协议处理
	wsHandler.ServeHTTP(w, r)
}

// TerminalConfig 终端配置
type TerminalConfig struct {
	DefaultRows int `json:"default_rows"`
	DefaultCols int `json:"default_cols"`
	MaxSessions int `json:"max_sessions"`
	Timeout     int `json:"timeout"` // 超时时间（秒）
}

// DefaultTerminalConfig 默认终端配置
var DefaultTerminalConfig = TerminalConfig{
	DefaultRows: 24,
	DefaultCols: 80,
	MaxSessions: 100,
	Timeout:     3600, // 1小时
}
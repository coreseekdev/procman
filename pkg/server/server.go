package server

import (
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/coreseekdev/procman/pkg/auth"
	"github.com/coreseekdev/procman/pkg/events"
	"github.com/coreseekdev/procman/pkg/logstream"
	"github.com/coreseekdev/procman/pkg/process"
	"github.com/coreseekdev/procman/pkg/terminal"
	"github.com/coreseekdev/procman/pkg/websocket"
	"github.com/gin-gonic/gin"
)

type ServerConfig struct {
	Port           int
	DataDir        string
	ProcessManager *process.ProcessManager
	EventBus       *events.EventBus
	WebSocketHub   *websocket.Hub
	LogStreamer    *logstream.LogStreamer
	TerminalMgr    *terminal.TerminalManager
	AdminToken     string
}

type Server struct {
	config *ServerConfig
	engine *gin.Engine
	server *http.Server
}

func New(cfg *ServerConfig) *Server {
	// 创建 gin 引擎
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()
	engine.Use(gin.Logger(), gin.Recovery())
	
	s := &Server{
		config: cfg,
		engine: engine,
	}
	
	// 设置路由
	s.setupRoutes()
	
	return s
}


// setupRoutes 设置所有路由
func (s *Server) setupRoutes() {
	// 创建认证处理器
	authHandler := auth.NewAuthHandler(auth.NewAuthConfig(s.config.DataDir))
	
	// 静态文件服务（用于前端）- 放在最前面，无需认证
	s.engine.Static("/assets", "./web/dist/assets")
	s.engine.StaticFile("/manifest.json", "./web/dist/manifest.json")
	s.engine.StaticFile("/", "./web/dist/index.html")
	
	// 认证路由（公开）- 使用完全不同的路径避免中间件冲突
	s.engine.POST("/auth/login", authHandler.Login)
	s.engine.POST("/auth/refresh", authHandler.Refresh)
	
	// 受保护的 API 路由
	api := s.engine.Group("/api/v1")
	api.Use(auth.AuthMiddleware(s.config.AdminToken))
	{
		// 进程管理 API
		api.GET("/processes", s.handleGetProcesses)
		api.GET("/processes/:id", s.handleGetProcess)
		api.POST("/processes/:id/start", s.handleStartProcess)
		api.POST("/processes/:id/stop", s.handleStopProcess)
		api.POST("/processes/:id/restart", s.handleRestartProcess)
		api.GET("/processes/:id/logs", s.handleGetLogs)
		api.DELETE("/processes/:id/logs", s.handleClearLogs)
		api.POST("/auth/logout", authHandler.Logout)
		
		// 用户管理路由（仅管理员可访问）
		admin := api.Group("/admin")
		admin.Use(auth.RequireRole("admin"))
		{
			admin.GET("/users", authHandler.GetUsers)
			admin.POST("/users", authHandler.CreateUser)
			admin.GET("/users/:id", authHandler.GetUser)
			admin.PUT("/users/:id", authHandler.UpdateUser)
			admin.DELETE("/users/:id", authHandler.DeleteUser)
		}
		
		
		// 用户密码修改（用户可修改自己的密码）
		api.POST("/users/:id/password", authHandler.ChangePassword)
		
		// 环境变量文件管理
		api.GET("/env", s.handleGetEnvFile)
		api.POST("/env", s.handleSaveEnvFile)
		
		// 终端路由
		if s.config.TerminalMgr != nil {
			terminalHandler := terminal.NewHTTPHandler(s.config.TerminalMgr, s.config.WebSocketHub)
			terminalHandler.SetupRoutes(api)
		}
	}
	
	// WebSocket 路由
	s.engine.GET("/ws", s.handleWebSocket)
	
	// WebSocket 终端路由（无需认证，直接使用admin token）
	if s.config.TerminalMgr != nil {
		s.engine.GET("/terminal/ws", s.handleTerminalWebSocket)
		s.engine.StaticFile("/terminal/", "./web/terminal-test.html")
	}
	
	// API 路由和健康检查
	s.engine.GET("/api/hello", s.handleHello)
	s.engine.GET("/health", s.handleHealth)
	
	// 只对非API路径返回HTML，避免影响JavaScript模块
	s.engine.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		// 如果是API路径或静态资源，返回404
		if strings.HasPrefix(path, "/api/") || 
		   strings.HasPrefix(path, "/assets/") || 
		   strings.HasPrefix(path, "/ws") ||
		   strings.Contains(path, ".js") ||
		   strings.Contains(path, ".css") ||
		   strings.Contains(path, ".map") {
			c.Status(http.StatusNotFound)
			return
		}
		// 其他路径返回index.html用于SPA路由
		c.File("./web/dist/index.html")
	})
}

func (s *Server) Start() error {
	log.Printf("Starting server on port %d", s.config.Port)
	
	// 创建主服务器，使用 gin 引擎
	s.server = &http.Server{
		Addr:    fmt.Sprintf(":%d", s.config.Port),
		Handler: s.engine,
	}
	
	// 启动 WebSocket Hub
	go s.config.WebSocketHub.Run()
	
	// 启动日志流服务
	if s.config.LogStreamer != nil {
		if err := s.config.LogStreamer.Start(); err != nil {
			return fmt.Errorf("failed to start log streamer: %w", err)
		}
	}
	
	return s.server.ListenAndServe()
}

func (s *Server) Stop() error {
	if s.server != nil {
		log.Println("Stopping server...")
		return s.server.Close()
	}
	return nil
}

func (s *Server) handleHello(c *gin.Context) {
	c.String(http.StatusOK, "Hello World")
}

func (s *Server) handleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "healthy"})
}

// handleGetProcesses 获取所有进程状态
func (s *Server) handleGetProcesses(c *gin.Context) {
	if s.config.ProcessManager == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Process manager not initialized"})
		return
	}
	
	statuses := s.config.ProcessManager.GetAllStatus()
	c.JSON(http.StatusOK, gin.H{
		"processes": statuses,
		"count":     len(statuses),
	})
}

// handleGetProcess 获取单个进程状态
func (s *Server) handleGetProcess(c *gin.Context) {
	processID := c.Param("id")
	if s.config.ProcessManager == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Process manager not initialized"})
		return
	}
	
	status, err := s.config.ProcessManager.GetProcessStatus(processID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, status)
}

// handleStartProcess 启动进程
func (s *Server) handleStartProcess(c *gin.Context) {
	processID := c.Param("id")
	if s.config.ProcessManager == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Process manager not initialized"})
		return
	}
	
	if err := s.config.ProcessManager.StartProcess(processID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "Process started successfully"})
}

// handleStopProcess 停止进程
func (s *Server) handleStopProcess(c *gin.Context) {
	processID := c.Param("id")
	if s.config.ProcessManager == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Process manager not initialized"})
		return
	}
	
	if err := s.config.ProcessManager.StopProcess(processID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "Process stopped successfully"})
}

// handleRestartProcess 重启进程
func (s *Server) handleRestartProcess(c *gin.Context) {
	processID := c.Param("id")
	if s.config.ProcessManager == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Process manager not initialized"})
		return
	}
	
	if err := s.config.ProcessManager.RestartProcess(processID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "Process restarted successfully"})
}

// handleGetLogs 获取进程日志
func (s *Server) handleGetLogs(c *gin.Context) {
	processID := c.Param("id")
	
	if s.config.ProcessManager == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Process manager not initialized"})
		return
	}
	
	// 获取进程
	proc, err := s.config.ProcessManager.GetProcess(processID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Process not found"})
		return
	}
	
	// 解析查询参数
	var filter process.LogFilter
	filter.Stream = c.DefaultQuery("stream", "all")
	filter.TaskName = processID
	
	// 解析 limit
	if limitStr := c.Query("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil && limit > 0 {
			filter.Limit = limit
		}
	}
	
	// 解析 since
	if sinceStr := c.Query("since"); sinceStr != "" {
		// TODO: 解析时间格式
	}
	
	// 解析 follow
	filter.Follow = c.Query("follow") == "true"
	
	// 获取日志
	entries, err := proc.Logger.ReadLogs(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to get logs: %v", err)})
		return
	}
	
	// 如果是 follow 模式，使用 SSE
	if filter.Follow {
		c.Header("Content-Type", "text/event-stream")
		c.Header("Cache-Control", "no-cache")
		c.Header("Connection", "keep-alive")
		
		// 获取日志流
		logChan, err := proc.Logger.FollowLogs(filter)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to follow logs: %v", err)})
			return
		}
		
		// 发送现有日志
		for _, entry := range entries {
			c.SSEvent("log", entry)
		}
		
		// 实时发送新日志并保持连接打开
		c.Stream(func(w io.Writer) bool {
			select {
			case entry, ok := <-logChan:
				if !ok {
					return false
				}
				c.SSEvent("log", entry)
				return true
			case <-c.Request.Context().Done():
				return false
			}
		})
		
		return
	}
	
	// 转换为字符串格式
	var logLines []string
	for _, entry := range entries {
		timestamp := entry.Timestamp.Format("2006-01-02 15:04:05.000")
		logLine := fmt.Sprintf("[%s] %s", timestamp, entry.Message)
		logLines = append(logLines, logLine)
	}
	
	logContent := strings.Join(logLines, "\n")
	
	c.JSON(http.StatusOK, gin.H{
		"message":     "Logs retrieved successfully",
		"process":    processID,
		"logs":        logContent,
		"log_entries": entries,
	})
}

// handleClearLogs 清空所有日志（整个Procfile的日志）
func (s *Server) handleClearLogs(c *gin.Context) {
	processID := c.Param("id")
	
	if s.config.ProcessManager == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Process manager not initialized"})
		return
	}
	
	// 验证进程存在（但清空的是整个Procfile的日志）
	_, err := s.config.ProcessManager.GetProcess(processID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Process not found"})
		return
	}
	
	// 清空整个Procfile的日志
	if err := s.config.ProcessManager.ClearAllLogs(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to clear logs: %v", err)})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"message": "All logs cleared successfully",
		"note": "Cleared logs for entire Procfile",
	})
}

// handleWebSocket 处理 WebSocket 连接
func (s *Server) handleWebSocket(c *gin.Context) {
	websocket.HandleWebSocket(s.config.WebSocketHub, c.Writer, c.Request)
}

// handleTerminalWebSocket 处理终端 WebSocket 连接
func (s *Server) handleTerminalWebSocket(c *gin.Context) {
	if s.config.TerminalMgr == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Terminal manager not initialized"})
		return
	}
	
	wsTerminalHandler := terminal.NewWebSocketTerminalHandler(s.config.TerminalMgr)
	wsTerminalHandler.HandleWebSocket(c.Writer, c.Request)
}

// handleGetEnvFile 获取环境变量文件内容
func (s *Server) handleGetEnvFile(c *gin.Context) {
	if s.config.ProcessManager == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Process manager not initialized"})
		return
	}
	
	// 获取 Procfile 目录
	procfileDir := s.config.ProcessManager.GetProcfileDir()
	if procfileDir == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Procfile directory not found"})
		return
	}
	
	// 环境变量文件路径
	envFilePath := filepath.Join(procfileDir, "Procfile.env")
	
	// 读取文件内容
	content, err := ioutil.ReadFile(envFilePath)
	if err != nil {
		if os.IsNotExist(err) {
			// 文件不存在，返回空内容
			c.JSON(http.StatusOK, gin.H{"content": ""})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to read env file: %v", err)})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"content": string(content)})
}

// handleSaveEnvFile 保存环境变量文件内容
func (s *Server) handleSaveEnvFile(c *gin.Context) {
	if s.config.ProcessManager == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Process manager not initialized"})
		return
	}
	
	// 解析请求体
	var req struct {
		Content string `json:"content"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	
	// 获取 Procfile 目录
	procfileDir := s.config.ProcessManager.GetProcfileDir()
	if procfileDir == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Procfile directory not found"})
		return
	}
	
	// 环境变量文件路径
	envFilePath := filepath.Join(procfileDir, "Procfile.env")
	
	// 写入文件
	err := ioutil.WriteFile(envFilePath, []byte(req.Content), 0644)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to write env file: %v", err)})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "Environment file saved successfully"})
}
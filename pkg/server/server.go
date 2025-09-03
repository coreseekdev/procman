package server

import (
	"fmt"
	"log"
	"net/http"
	"os"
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
	
	// 认证路由（公开）
	authGroup := s.engine.Group("/api/v1/auth")
	{
		authGroup.POST("/login", authHandler.Login)
		authGroup.POST("/refresh", authHandler.Refresh)
	}
	
	// 受保护的 API 路由
	api := s.engine.Group("/api/v1")
	api.Use(auth.AuthMiddleware(s.config.AdminToken))
	{
		api.GET("/processes", s.handleGetProcesses)
		api.GET("/processes/:id", s.handleGetProcess)
		api.POST("/processes/:id/start", s.handleStartProcess)
		api.POST("/processes/:id/stop", s.handleStopProcess)
		api.POST("/processes/:id/restart", s.handleRestartProcess)
		api.GET("/processes/:id/logs", s.handleGetLogs)
		
		// 用户信息路由
		api.GET("/auth/me", authHandler.Me)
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
		
		// 终端路由
		if s.config.TerminalMgr != nil {
			terminalHandler := terminal.NewHTTPHandler(s.config.TerminalMgr, s.config.WebSocketHub)
			terminalHandler.SetupRoutes(api)
		}
	}
	
	// WebSocket 路由
	s.engine.GET("/ws", s.handleWebSocket)
	
	// API 路由和健康检查
	s.engine.GET("/api/hello", s.handleHello)
	s.engine.GET("/health", s.handleHealth)
	
	// 静态文件服务（用于前端）
	s.engine.Static("/static", "./web/dist/static")
	s.engine.StaticFile("/", "./web/dist/index.html")
	s.engine.NoRoute(func(c *gin.Context) {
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
	
	// 获取进程状态以找到日志文件路径
	_, err := s.config.ProcessManager.GetProcessStatus(processID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Process not found"})
		return
	}
	
	// 如果有日志流服务，使用它获取日志
	if s.config.LogStreamer != nil {
		entries, err := s.config.LogStreamer.GetRecentLogs(processID, 50)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to get logs: %v", err)})
			return
		}
		
		// 转换为字符串
		var logLines []string
		for _, entry := range entries {
			logLines = append(logLines, entry.Content)
		}
		
		recentLogs := strings.Join(logLines, "\n")
		
		c.JSON(http.StatusOK, gin.H{
			"message":    "Logs retrieved successfully",
			"process":   processID,
			"logs":      recentLogs,
			"totalLines": len(logLines),
			"entries":   entries,
		})
		return
	}
	
	// 构建日志文件路径
	logPath := fmt.Sprintf("./logs/%s.log", processID)
	
	// 读取日志文件
	logData, err := os.ReadFile(logPath)
	if err != nil {
		if os.IsNotExist(err) {
			c.JSON(http.StatusOK, gin.H{
				"message":  "No log file found",
				"process":  processID,
				"logs":     "",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to read log file: %v", err)})
		return
	}
	
	// 获取查询参数
	lines := 50 // 默认显示最后50行
	if l := c.Query("lines"); l != "" {
		if n, err := strconv.Atoi(l); err == nil && n > 0 {
			lines = n
		}
	}
	
	// 分割日志并获取最后N行
	logLines := strings.Split(string(logData), "\n")
	if len(logLines) > 0 && logLines[len(logLines)-1] == "" {
		logLines = logLines[:len(logLines)-1] // 移除最后的空行
	}
	
	start := 0
	if len(logLines) > lines {
		start = len(logLines) - lines
	}
	
	recentLogs := strings.Join(logLines[start:], "\n")
	if len(logLines) > lines {
		recentLogs = fmt.Sprintf("... (showing last %d of %d lines) ...\n%s", 
			lines, len(logLines), recentLogs)
	}
	
	c.JSON(http.StatusOK, gin.H{
		"message":    "Logs retrieved successfully",
		"process":   processID,
		"logs":      recentLogs,
		"totalLines": len(logLines),
		"shownLines": len(strings.Split(recentLogs, "\n")),
	})
}

// handleWebSocket 处理 WebSocket 连接
func (s *Server) handleWebSocket(c *gin.Context) {
	websocket.HandleWebSocket(s.config.WebSocketHub, c.Writer, c.Request)
}
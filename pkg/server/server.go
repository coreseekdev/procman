package server

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/coreseekdev/procman/pkg/events"
	"github.com/coreseekdev/procman/pkg/logstream"
	"github.com/coreseekdev/procman/pkg/process"
	"github.com/coreseekdev/procman/pkg/terminal"
	"github.com/coreseekdev/procman/pkg/websocket"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type ServerConfig struct {
	Port           int
	ProcessManager *process.ProcessManager
	EventBus       *events.EventBus
	WebSocketHub   *websocket.Hub
	LogStreamer    *logstream.LogStreamer
	TerminalMgr    *terminal.TerminalManager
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


// setupAPIRoutes 设置 API 路由
func (s *Server) setupAPIRoutes() {
	api := s.engine.Group("/api/v1")
	{
		api.GET("/processes", s.handleGetProcesses)
		api.GET("/processes/:id", s.handleGetProcess)
		api.POST("/processes/:id/start", s.handleStartProcess)
		api.POST("/processes/:id/stop", s.handleStopProcess)
		api.POST("/processes/:id/restart", s.handleRestartProcess)
		api.GET("/processes/:id/logs", s.handleGetLogs)
	}
	
	// 根路由和健康检查
	s.engine.GET("/", s.handleHello)
	s.engine.GET("/health", s.handleHealth)
	
	// 设置终端路由
	if s.config.TerminalMgr != nil {
		terminalHandler := terminal.NewHTTPHandler(s.config.TerminalMgr, s.config.WebSocketHub)
		terminalHandler.SetupRoutes(s.engine.Group("/api/v1"))
	}
}

// setupWebSocketRoutes 设置 WebSocket 路由
func (s *Server) setupWebSocketRoutes() {
	// WebSocket 端点
	s.mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		websocket.HandleWebSocket(s.config.WebSocketHub, w, r)
	})
	
	// 静态文件服务（用于前端）
	s.mux.PathPrefix("/").Handler(http.FileServer(http.Dir("./web/dist")))
}

// createCombinedHandler 创建组合处理器，同时处理 gin 和 mux 路由
func (s *Server) createCombinedHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ws" {
			// WebSocket 由 mux 处理
			s.mux.ServeHTTP(w, r)
		} else if strings.HasPrefix(r.URL.Path, "/api/") {
			// API 由 gin 处理
			s.engine.ServeHTTP(w, r)
		} else {
			// 其他路由由 gin 处理（包括 / 和 /health）
			s.engine.ServeHTTP(w, r)
		}
	})
}

func (s *Server) Start() error {
	log.Printf("Starting server on port %d", s.config.Port)
	
	// 创建主服务器，使用组合的处理器
	s.server = &http.Server{
		Addr:    fmt.Sprintf(":%d", s.config.Port),
		Handler: s.createCombinedHandler(),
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
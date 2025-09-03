package server

import (
	"fmt"
	"log"
	"net/http"

	"github.com/coreseekdev/procman/pkg/process"
	"github.com/gin-gonic/gin"
)

type ServerConfig struct {
	Port           int
	ProcessManager *process.ProcessManager
}

type Server struct {
	config *ServerConfig
	engine *gin.Engine
	server *http.Server
}

func New(cfg *ServerConfig) *Server {
	// 设置 Gin 为发布模式以提高性能
	gin.SetMode(gin.ReleaseMode)
	
	engine := gin.New()
	
	// 添加中间件
	engine.Use(gin.Recovery())
	
	s := &Server{
		config: cfg,
		engine: engine,
	}
	
	// 设置路由
	s.setupRoutes()
	
	return s
}

func (s *Server) setupRoutes() {
	// 根路由
	s.engine.GET("/", s.handleHello)
	
	// 健康检查路由
	s.engine.GET("/health", s.handleHealth)
	
	// 进程管理路由
	api := s.engine.Group("/api/v1")
	{
		// 获取所有进程状态
		api.GET("/processes", s.handleGetProcesses)
		
		// 获取单个进程状态
		api.GET("/processes/:id", s.handleGetProcess)
		
		// 启动进程
		api.POST("/processes/:id/start", s.handleStartProcess)
		
		// 停止进程
		api.POST("/processes/:id/stop", s.handleStopProcess)
		
		// 重启进程
		api.POST("/processes/:id/restart", s.handleRestartProcess)
		
		// 获取进程日志
		api.GET("/processes/:id/logs", s.handleGetLogs)
	}
	
	// 404 处理
	s.engine.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Not Found"})
	})
}

func (s *Server) Start() error {
	log.Printf("Starting server on port %d", s.config.Port)
	
	s.server = &http.Server{
		Addr:    fmt.Sprintf(":%d", s.config.Port),
		Handler: s.engine,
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
	if s.config.ProcessManager == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Process manager not initialized"})
		return
	}
	
	processID := c.Param("id")
	status, err := s.config.ProcessManager.GetProcessStatus(processID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, status)
}

// handleStartProcess 启动进程
func (s *Server) handleStartProcess(c *gin.Context) {
	if s.config.ProcessManager == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Process manager not initialized"})
		return
	}
	
	processID := c.Param("id")
	if err := s.config.ProcessManager.StartProcess(processID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "Process started successfully"})
}

// handleStopProcess 停止进程
func (s *Server) handleStopProcess(c *gin.Context) {
	if s.config.ProcessManager == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Process manager not initialized"})
		return
	}
	
	processID := c.Param("id")
	if err := s.config.ProcessManager.StopProcess(processID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "Process stopped successfully"})
}

// handleRestartProcess 重启进程
func (s *Server) handleRestartProcess(c *gin.Context) {
	if s.config.ProcessManager == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Process manager not initialized"})
		return
	}
	
	processID := c.Param("id")
	if err := s.config.ProcessManager.RestartProcess(processID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "Process restarted successfully"})
}

// handleGetLogs 获取进程日志
func (s *Server) handleGetLogs(c *gin.Context) {
	if s.config.ProcessManager == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Process manager not initialized"})
		return
	}
	
	processID := c.Param("id")
	// TODO: 实现日志读取功能
	c.JSON(http.StatusOK, gin.H{
		"message": "Log reading not implemented yet",
		"process": processID,
	})
}
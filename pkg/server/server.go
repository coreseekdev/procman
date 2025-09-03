package server

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ServerConfig struct {
	Port int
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
package server

import (
	"fmt"
	"log"
	"time"
	"github.com/valyala/fasthttp"
)

type ServerConfig struct {
	Port int
}

type Server struct {
	config *ServerConfig
	server *fasthttp.Server
}

func New(cfg *ServerConfig) *Server {
	s := &Server{
		config: cfg,
		server: &fasthttp.Server{
			// 性能优化配置
			MaxConnsPerIP: 10000,
			MaxRequestsPerConn: 10000,
			// 更短的超时时间
			ReadTimeout: 3 * time.Second,
			WriteTimeout: 3 * time.Second,
			IdleTimeout: 5 * time.Second,
			// 启用 keep-alive 以提高性能
			DisableKeepalive: false,
			// 并发处理
			Concurrency: 0, // 0 表示使用 CPU 核心数
			// 缓冲区大小
			MaxRequestBodySize: 4 * 1024 * 1024, // 4MB
			// 禁用 header 正常化以提高性能
			NoDefaultServerHeader: true,
			NoDefaultDate: true,
			NoDefaultContentType: true,
		},
	}
	s.server.Handler = s.requestHandler
	return s
}

func (s *Server) Start() error {
	log.Printf("Starting server on port %d", s.config.Port)
	
	return s.server.ListenAndServe(fmt.Sprintf(":%d", s.config.Port))
}

func (s *Server) Stop() error {
	if s.server != nil {
		log.Println("Stopping server...")
		return s.server.Shutdown()
	}
	return nil
}

func (s *Server) requestHandler(ctx *fasthttp.RequestCtx) {
	path := string(ctx.Path())
	
	switch path {
	case "/":
		s.handleHello(ctx)
	case "/health":
		s.handleHealth(ctx)
	default:
		ctx.Error("Not Found", fasthttp.StatusNotFound)
	}
}

func (s *Server) handleHello(ctx *fasthttp.RequestCtx) {
	ctx.SetContentType("text/plain; charset=utf-8")
	ctx.SetStatusCode(fasthttp.StatusOK)
	fmt.Fprintf(ctx, "Hello World")
}

func (s *Server) handleHealth(ctx *fasthttp.RequestCtx) {
	ctx.SetContentType("application/json")
	ctx.SetStatusCode(fasthttp.StatusOK)
	fmt.Fprintf(ctx, `{"status": "healthy"}`)
}
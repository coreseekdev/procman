package daemon

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/coreseekdev/procman/pkg/config"
	"github.com/coreseekdev/procman/pkg/events"
	"github.com/coreseekdev/procman/pkg/logstream"
	"github.com/coreseekdev/procman/pkg/process"
	"github.com/coreseekdev/procman/pkg/procfile"
	"github.com/coreseekdev/procman/pkg/server"
	"github.com/coreseekdev/procman/pkg/terminal"
	"github.com/coreseekdev/procman/pkg/websocket"
)

type Daemon struct {
	pidFile          string
	logFile          string
	port             int
	config           *config.Config
	procManager      *process.ProcessManager
	procfile         *procfile.Procfile
	workingDir       string
	eventBus         *events.EventBus
	wsHub            *websocket.Hub
	logStreamer      *logstream.LogStreamer
	terminalMgr      *terminal.TerminalManager
	AdminToken       string
	saveTokenToFile  bool
}

func New(pidFile, logFile string, port int, config *config.Config) *Daemon {
	return &Daemon{
		pidFile:         pidFile,
		logFile:         logFile,
		port:            port,
		config:          config,
		workingDir:       ".", // TODO: 从配置获取
		saveTokenToFile:  true, // 默认保存token到文件
	}
}

// NewWithTokenControl 创建daemon实例并控制token是否保存到文件
func NewWithTokenControl(pidFile, logFile string, port int, config *config.Config, saveTokenToFile bool) *Daemon {
	return &Daemon{
		pidFile:         pidFile,
		logFile:         logFile,
		port:            port,
		config:          config,
		workingDir:       ".", // TODO: 从配置获取
		saveTokenToFile:  saveTokenToFile,
	}
}

func (d *Daemon) Start() error {
	// Check if already running
	if d.isRunning() {
		return fmt.Errorf("daemon is already running")
	}

	// Check if we're the child process
	if os.Getenv("PROCMAN_CHILD") == "1" {
		return d.run()
	}

	// Configure logging before daemonization
	var logFile *os.File
	if d.logFile != "" {
		// Create log file directory
		if err := os.MkdirAll(filepath.Dir(d.logFile), 0755); err != nil {
			return fmt.Errorf("failed to create log file directory: %w", err)
		}
		
		// Open log file
		var err error
		logFile, err = os.OpenFile(d.logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			return fmt.Errorf("failed to open log file: %w", err)
		}
	}

	// Set child flag
	os.Setenv("PROCMAN_CHILD", "1")

	// Get current executable path
	execPath, err := os.Executable()
	if err != nil {
		if logFile != nil {
			logFile.Close()
		}
		return fmt.Errorf("failed to get executable path: %w", err)
	}

	// Start child process with normal file descriptors
	// Log redirection will be handled in the child process
	attr := &os.ProcAttr{
		Env:   os.Environ(),
		Files: []*os.File{os.Stdin, os.Stdout, os.Stderr},
	}

	// Platform-specific attributes
	attr.Sys = createProcessAttributes()

	proc, err := os.StartProcess(execPath, os.Args, attr)
	if err != nil {
		if logFile != nil {
			logFile.Close()
		}
		return fmt.Errorf("failed to start daemon: %w", err)
	}
	_ = proc

	// Close log file in parent process
	if logFile != nil {
		logFile.Close()
	}

	// Parent process exits
	return nil
}

func (d *Daemon) Stop() error {
	pid, err := d.GetPID()
	if err != nil {
		return fmt.Errorf("failed to get PID: %w", err)
	}

	if !d.IsRunning(pid) {
		return fmt.Errorf("daemon is not running")
	}

	// Send SIGTERM
	process, err := os.FindProcess(pid)
	if err != nil {
		return fmt.Errorf("failed to find process: %w", err)
	}

	return process.Signal(syscall.SIGTERM)
}

func (d *Daemon) Status() (string, error) {
	pid, err := d.GetPID()
	if err != nil {
		return "", fmt.Errorf("failed to get PID: %w", err)
	}

	if d.IsRunning(pid) {
		return fmt.Sprintf("Daemon is running with PID %d", pid), nil
	}

	return "Daemon is not running", nil
}

func (d *Daemon) GetPID() (int, error) {
	data, err := os.ReadFile(d.pidFile)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, fmt.Errorf("PID file not found")
		}
		return 0, err
	}

	pid, err := strconv.Atoi(string(data))
	if err != nil {
		return 0, fmt.Errorf("invalid PID format: %w", err)
	}

	return pid, nil
}

func (d *Daemon) IsRunning(pid int) bool {
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}

	// Send signal 0 to check if process exists
	err = process.Signal(syscall.Signal(0))
	return err == nil
}

func (d *Daemon) isRunning() bool {
	_, err := os.Stat(d.pidFile)
	if err != nil {
		return false
	}

	return true
}

func (d *Daemon) run() error {
	// Write PID file
	pid := os.Getpid()
	if err := os.WriteFile(d.pidFile, []byte(strconv.Itoa(pid)), 0644); err != nil {
		return fmt.Errorf("failed to write PID file: %w", err)
	}

	// Generate and save admin token
	token, err := d.GenerateAdminToken()
	if err != nil {
		return fmt.Errorf("failed to generate admin token: %w", err)
	}
	d.AdminToken = token
	
	// Only save token to file if configured to do so
	if d.saveTokenToFile {
		if err := d.saveAdminToken(token); err != nil {
			return fmt.Errorf("failed to save admin token: %w", err)
		}
	}

	// Configure logging in child process
	if d.logFile != "" {
		// Create log file directory if needed
		if err := os.MkdirAll(filepath.Dir(d.logFile), 0755); err != nil {
			return fmt.Errorf("failed to create log file directory: %w", err)
		}
		
		logFile, err := os.OpenFile(d.logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			return fmt.Errorf("failed to open log file: %w", err)
		}
		defer logFile.Close()

		// Redirect stdout and stderr to log file
		if err := dup2(logFile.Fd(), os.Stdout.Fd()); err != nil {
			return fmt.Errorf("failed to redirect stdout: %w", err)
		}
		if err := dup2(logFile.Fd(), os.Stderr.Fd()); err != nil {
			return fmt.Errorf("failed to redirect stderr: %w", err)
		}
		
		fmt.Printf("Procman daemon started on port %d\n", d.port)
		fmt.Printf("Logging to: %s\n", d.logFile)
	} else {
		fmt.Printf("Procman running on port %d\n", d.port)
	}

	// Load Procfile (optional)
	if err := d.loadProcfile(); err != nil {
		// Log the error but continue - Procfile is optional
		fmt.Printf("Warning: %v\n", err)
	}

	// Initialize event bus
	d.eventBus = events.NewEventBus()
	
	// Initialize WebSocket hub
	d.wsHub = websocket.NewHub()
	
	// Initialize process manager
	d.procManager = process.NewProcessManager(d.procfile, d.workingDir)
	
	// Initialize log streamer
	logDir := filepath.Join(d.workingDir, "logs")
	d.logStreamer = logstream.NewLogStreamer(logDir, d.eventBus, d.wsHub)
	
	// Initialize terminal manager
	d.terminalMgr = terminal.NewTerminalManager(d.workingDir, d.eventBus, d.wsHub)

	// Create processes
	if err := d.procManager.CreateProcesses(); err != nil {
		return fmt.Errorf("failed to create processes: %w", err)
	}

	// Note: Processes are not started by default - use 'procman up' to start them
	// if err := d.procManager.StartAll(); err != nil {
	//     return fmt.Errorf("failed to start processes: %w", err)
	// }

	// Start HTTP server with all components
	srv := server.New(&server.ServerConfig{
		Port:           d.port,
		DataDir:        d.config.Storage.DataDir,
		ProcessManager: d.procManager,
		EventBus:       d.eventBus,
		WebSocketHub:   d.wsHub,
		LogStreamer:    d.logStreamer,
		TerminalMgr:    d.terminalMgr,
		AdminToken:     d.AdminToken,
	})

	// Setup signal handling
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGTERM, syscall.SIGINT)

	// Start server in goroutine
	go func() {
		if err := srv.Start(); err != nil {
			fmt.Printf("Server error: %v\n", err)
			d.stopProcesses()
			d.cleanup()
			os.Exit(1)
		}
	}()

	fmt.Printf("Procman daemon started on port %d\n", d.port)
	if len(d.procfile.GetEntries()) > 0 {
		fmt.Printf("Loaded %d processes from Procfile (use 'procman up' to start them)\n", len(d.procfile.GetEntries()))
	}

	// Wait for signal
	for {
		select {
		case sig := <-sigChan:
			fmt.Printf("Received signal: %v\n", sig)
			if err := srv.Stop(); err != nil {
				fmt.Printf("Error stopping server: %v\n", err)
			}
			d.stopProcesses()
			d.cleanup()
			os.Exit(0)
		default:
			time.Sleep(1 * time.Second)
		}
	}
}

// loadProcfile 加载 Procfile
func (d *Daemon) loadProcfile() error {
	procfilePath := d.config.Procfile.Path
	if procfilePath == "" {
		procfilePath = "Procfile"
	}

	// 尝试查找 Procfile
	if _, err := os.Stat(procfilePath); os.IsNotExist(err) {
		// 尝试默认位置
		if path, err := procfile.FindProcfile(); err == nil {
			procfilePath = path
		} else {
			// 没有找到 Procfile，创建一个空的
			d.procfile = procfile.New()
			return nil
		}
	}

	pf, err := procfile.Parse(procfilePath)
	if err != nil {
		return err
	}

	// 验证 Procfile
	if err := pf.Validate(); err != nil {
		return fmt.Errorf("invalid Procfile: %w", err)
	}

	d.procfile = pf
	return nil
}

// stopProcesses 停止所有进程
func (d *Daemon) stopProcesses() {
	if d.procManager != nil {
		// 停止所有进程
		statuses := d.procManager.GetAllStatus()
		for _, status := range statuses {
			if status.State == "running" {
				d.procManager.StopProcess(status.ID)
			}
		}
	}
	
	// 关闭所有终端会话
	if d.terminalMgr != nil {
		d.terminalMgr.CloseAllSessions()
	}
}

func (d *Daemon) cleanup() {
	// Remove PID file
	os.Remove(d.pidFile)
	
	// Remove token file
	if d.AdminToken != "" {
		tokenFile := d.pidFile + ".token"
		os.Remove(tokenFile)
	}
}

// GenerateAdminToken 生成一个随机的admin token，如果配置了环境变量则使用环境变量的值
func (d *Daemon) GenerateAdminToken() (string, error) {
	// 检查环境变量是否配置了admin token
	if adminToken := os.Getenv("PROCMAN_ADMIN_TOKEN"); adminToken != "" {
		return adminToken, nil
	}
	
	// 如果没有配置环境变量，则生成随机token
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// saveAdminToken 保存admin token到文件
func (d *Daemon) saveAdminToken(token string) error {
	tokenFile := d.pidFile + ".token"
	return os.WriteFile(tokenFile, []byte(token), 0600)
}

// GetAdminToken 获取保存的admin token
func (d *Daemon) GetAdminToken() (string, error) {
	tokenFile := d.pidFile + ".token"
	data, err := os.ReadFile(tokenFile)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// GetAdminTokenFromMemory 获取内存中的admin token（用于foreground模式）
func (d *Daemon) GetAdminTokenFromMemory() string {
	return d.AdminToken
}

// OutputAdminToken 输出admin token到标准输出（用于foreground模式）
func (d *Daemon) OutputAdminToken() {
	if d.AdminToken != "" {
		fmt.Printf("Admin token: %s\n", d.AdminToken)
	}
}

func isChild() bool {
	return os.Getenv("PROCMAN_CHILD") == "1"
}


package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/coreseekdev/procman/pkg/config"
	"github.com/coreseekdev/procman/pkg/daemon"
	"github.com/coreseekdev/procman/pkg/events"
	"github.com/coreseekdev/procman/pkg/logstream"
	"github.com/coreseekdev/procman/pkg/process"
	"github.com/coreseekdev/procman/pkg/procfile"
	"github.com/coreseekdev/procman/pkg/server"
	"github.com/coreseekdev/procman/pkg/terminal"
	"github.com/coreseekdev/procman/pkg/websocket"
)

var (
	configFile string
	pidFile    string
	port       int
	procfilePath string
)

func main() {
	// Define flags
	flag.StringVar(&configFile, "config", "", "Path to config file")
	flag.StringVar(&pidFile, "pid-file", "", "Path to PID file")
	flag.IntVar(&port, "port", 0, "Port to listen on")
	flag.StringVar(&procfilePath, "procfile", "", "Path to Procfile")
	flag.Usage = usage
	flag.Parse()

	// Load configuration
	loader := config.NewLoader()
	cfg, err := loader.Load(configFile)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Override config with command line flags
	if pidFile != "" {
		cfg.PIDFile = pidFile
	}
	if port != 0 {
		cfg.Server.Port = port
	}
	if procfilePath != "" {
		cfg.Procfile.Path = procfilePath
	}

	// Parse command
	if len(flag.Args()) < 1 {
		usage()
		os.Exit(1)
	}

	cmd := flag.Args()[0]
	args := flag.Args()[1:]
	
	switch cmd {
	case "start":
		startDaemon(cfg)
	case "stop":
		stopDaemon(cfg)
	case "status":
		statusDaemon(cfg)
	case "restart":
		restartDaemon(cfg)
	case "run":
		runForeground(cfg)
	case "up":
		startProcesses(cfg, args)
	case "down":
		stopProcesses(cfg, args)
	case "ps":
		listProcesses(cfg)
	case "logs":
		showLogs(cfg, args)
	default:
		fmt.Printf("Unknown command: %s\n\n", cmd)
		usage()
		os.Exit(1)
	}
}

func startDaemon(cfg *config.Config) {
	// Set default log file for daemon mode
	logFile := cfg.Logging.Output
	if logFile == "" || logFile == "stdout" || logFile == "stderr" {
		// Default to ~/.procman/procman.log for daemon mode
		home, err := os.UserHomeDir()
		if err != nil {
			home = "/tmp"
		}
		logFile = filepath.Join(home, ".procman", "procman.log")
	}
	
	d := daemon.New(cfg.PIDFile, logFile, cfg.Server.Port, cfg)
	
	if err := d.Start(); err != nil {
		log.Fatalf("Failed to start daemon: %v", err)
	}
	
	fmt.Printf("Daemon started successfully on port %d\n", cfg.Server.Port)
}

func stopDaemon(cfg *config.Config) {
	// Use same log file logic as startDaemon for consistency
	logFile := cfg.Logging.Output
	if logFile == "" || logFile == "stdout" || logFile == "stderr" {
		home, err := os.UserHomeDir()
		if err != nil {
			home = "/tmp"
		}
		logFile = filepath.Join(home, ".procman", "procman.log")
	}
	
	d := daemon.New(cfg.PIDFile, logFile, cfg.Server.Port, cfg)
	
	if err := d.Stop(); err != nil {
		log.Fatalf("Failed to stop daemon: %v", err)
	}
	
	fmt.Println("Daemon stopped successfully")
}

func statusDaemon(cfg *config.Config) {
	// Use same log file logic as startDaemon for consistency
	logFile := cfg.Logging.Output
	if logFile == "" || logFile == "stdout" || logFile == "stderr" {
		home, err := os.UserHomeDir()
		if err != nil {
			home = "/tmp"
		}
		logFile = filepath.Join(home, ".procman", "procman.log")
	}
	
	d := daemon.New(cfg.PIDFile, logFile, cfg.Server.Port, cfg)
	
	status, err := d.Status()
	if err != nil {
		log.Fatalf("Failed to get status: %v", err)
	}
	
	fmt.Println(status)
}

func runForeground(cfg *config.Config) {
	// For foreground mode, use empty string to indicate stdout should be used
	logFile := ""
	if cfg.Logging.Output != "" {
		// If explicitly configured, use the configured log file
		logFile = cfg.Logging.Output
	}
	
	// Create daemon with token control (don't save to file for foreground mode)
	d := daemon.NewWithTokenControl(cfg.PIDFile, logFile, cfg.Server.Port, cfg, false)
	
	// Generate admin token
	token, err := d.GenerateAdminToken()
	if err != nil {
		log.Fatalf("Failed to generate admin token: %v", err)
	}
	d.AdminToken = token
	
	// Output the admin token for debugging
	d.OutputAdminToken()
	
	// Load Procfile (similar to daemon mode)
	var pf *procfile.Procfile
	procfilePath := cfg.Procfile.Path
	if procfilePath == "" {
		procfilePath = "Procfile"
	}
	
	// Try to find and load Procfile
	if _, err := os.Stat(procfilePath); os.IsNotExist(err) {
		// Try default locations
		if path, err := procfile.FindProcfile(); err == nil {
			procfilePath = path
			pf, err = procfile.Parse(procfilePath)
			if err != nil {
				log.Printf("Warning: failed to parse Procfile: %v", err)
				pf = procfile.New()
			}
		} else {
			// No Procfile found, create an empty one
			pf = procfile.New()
		}
	} else {
		pf, err = procfile.Parse(procfilePath)
		if err != nil {
			log.Printf("Warning: failed to parse Procfile: %v", err)
			pf = procfile.New()
		}
	}
	
	// Initialize all components
	wsHub := websocket.NewHub()
	eventBus := events.NewEventBus()
	
	// Create temporary directories for logs and terminals
	tmpDir := "/tmp/procman"
	logDir := filepath.Join(tmpDir, "logs")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		log.Fatalf("Failed to create log directory: %v", err)
	}
	
	// Create process manager
	procManager := process.NewProcessManager(pf, tmpDir)
	if err := procManager.CreateProcesses(); err != nil {
		log.Printf("Warning: failed to create processes: %v", err)
	}
	
	logStreamer := logstream.NewLogStreamer(logDir, eventBus, wsHub)
	terminalMgr := terminal.NewTerminalManager(tmpDir, eventBus, wsHub)
	
	// Start server in foreground
	srv := server.New(&server.ServerConfig{
		Port:           cfg.Server.Port,
		DataDir:        cfg.Storage.DataDir,
		ProcessManager: procManager,
		WebSocketHub:   wsHub,
		EventBus:       eventBus,
		LogStreamer:    logStreamer,
		TerminalMgr:    terminalMgr,
		AdminToken:     d.AdminToken,
	})
	
	// Setup signal handling
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	
	// Start server
	go func() {
		if err := srv.Start(); err != nil {
			log.Fatalf("Server error: %v", err)
		}
	}()
	
	fmt.Printf("Procman running on port %d (Press Ctrl+C to stop)\n", cfg.Server.Port)
	
	// Wait for signal
	<-sigChan
	fmt.Println("\nShutting down...")
	
	if err := srv.Stop(); err != nil {
		log.Printf("Error stopping server: %v", err)
	}
}

func restartDaemon(cfg *config.Config) {
	// Stop then start
	stopDaemon(cfg)
	time.Sleep(1 * time.Second)
	startDaemon(cfg)
}

func startProcesses(cfg *config.Config, args []string) {
	// 创建HTTP客户端
	client := &http.Client{}
	
	// 通过 HTTP API 启动所有进程
	baseURL := fmt.Sprintf("http://localhost:%d", cfg.Server.Port)
	
	// 如果指定了进程名，则只启动指定的进程
	if len(args) > 0 {
		for _, processName := range args {
			startURL := fmt.Sprintf("%s/api/v1/processes/%s/start", baseURL, processName)
			req, err := http.NewRequest("POST", startURL, nil)
			if err != nil {
				fmt.Printf("Error creating request: %v\n", err)
				continue
			}
			
			// 添加认证头
			if err := addAuthHeader(req, cfg); err != nil {
				fmt.Printf("Authentication error: %v\n", err)
				continue
			}
			
			resp, err := client.Do(req)
			if err != nil {
				fmt.Printf("Error connecting to daemon: %v\n", err)
				continue
			}
			defer resp.Body.Close()
			
			if resp.StatusCode == http.StatusOK {
				fmt.Printf("Process %s started successfully\n", processName)
			} else {
				fmt.Printf("Failed to start process %s: HTTP %d\n", processName, resp.StatusCode)
			}
		}
	} else {
		// 启动所有进程
		startURL := fmt.Sprintf("%s/api/v1/processes/start", baseURL)
		req, err := http.NewRequest("POST", startURL, nil)
		if err != nil {
			fmt.Printf("Error creating request: %v\n", err)
			return
		}
		
		// 添加认证头
		if err := addAuthHeader(req, cfg); err != nil {
			fmt.Printf("Authentication error: %v\n", err)
			return
		}
		
		resp, err := client.Do(req)
		if err != nil {
			fmt.Printf("Error connecting to daemon: %v\n", err)
			fmt.Println("Make sure the daemon is running with 'procman start'")
			return
		}
		defer resp.Body.Close()
		
		if resp.StatusCode == http.StatusOK {
			fmt.Println("All processes started successfully")
		} else {
			fmt.Printf("Failed to start processes: HTTP %d\n", resp.StatusCode)
		}
	}
}

func stopProcesses(cfg *config.Config, args []string) {
	// 创建HTTP客户端
	client := &http.Client{}
	
	// 通过 HTTP API 停止所有进程
	baseURL := fmt.Sprintf("http://localhost:%d", cfg.Server.Port)
	
	// 如果指定了进程名，则只停止指定的进程
	if len(args) > 0 {
		for _, processName := range args {
			stopURL := fmt.Sprintf("%s/api/v1/processes/%s/stop", baseURL, processName)
			req, err := http.NewRequest("POST", stopURL, nil)
			if err != nil {
				fmt.Printf("Error creating request: %v\n", err)
				continue
			}
			
			// 添加认证头
			if err := addAuthHeader(req, cfg); err != nil {
				fmt.Printf("Authentication error: %v\n", err)
				continue
			}
			
			resp, err := client.Do(req)
			if err != nil {
				fmt.Printf("Error connecting to daemon: %v\n", err)
				continue
			}
			defer resp.Body.Close()
			
			if resp.StatusCode == http.StatusOK {
				fmt.Printf("Process %s stopped successfully\n", processName)
			} else {
				fmt.Printf("Failed to stop process %s: HTTP %d\n", processName, resp.StatusCode)
			}
		}
	} else {
		// 停止所有进程
		stopURL := fmt.Sprintf("%s/api/v1/processes/stop", baseURL)
		req, err := http.NewRequest("POST", stopURL, nil)
		if err != nil {
			fmt.Printf("Error creating request: %v\n", err)
			return
		}
		
		// 添加认证头
		if err := addAuthHeader(req, cfg); err != nil {
			fmt.Printf("Authentication error: %v\n", err)
			return
		}
		
		resp, err := client.Do(req)
		if err != nil {
			fmt.Printf("Error connecting to daemon: %v\n", err)
			fmt.Println("Make sure the daemon is running with 'procman start'")
			return
		}
		defer resp.Body.Close()
		
		if resp.StatusCode == http.StatusOK {
			fmt.Println("All processes stopped successfully")
		} else {
			fmt.Printf("Failed to stop processes: HTTP %d\n", resp.StatusCode)
		}
	}
}

func listProcesses(cfg *config.Config) {
	// 创建HTTP客户端
	client := &http.Client{}
	
	// 通过 HTTP API 获取进程列表
	baseURL := fmt.Sprintf("http://localhost:%d", cfg.Server.Port)
	req, err := http.NewRequest("GET", baseURL+"/api/v1/processes", nil)
	if err != nil {
		fmt.Printf("Error creating request: %v\n", err)
		return
	}
	
	// 添加认证头
	if err := addAuthHeader(req, cfg); err != nil {
		fmt.Printf("Authentication error: %v\n", err)
		return
	}
	
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("Error connecting to daemon: %v\n", err)
		fmt.Println("Make sure the daemon is running with 'procman start'")
		return
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		fmt.Printf("Error: HTTP %d\n", resp.StatusCode)
		return
	}
	
	var result struct {
		Processes map[string]*process.ProcessStatus `json:"processes"`
		Count     int                              `json:"count"`
	}
	
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		fmt.Printf("Error decoding response: %v\n", err)
		return
	}
	
	if result.Count == 0 {
		fmt.Println("No processes found")
		return
	}
	
	// 打印进程列表
	fmt.Printf("%-12s %-10s %-6s %-10s %s\n", "PROCESS", "STATE", "PID", "UPTIME", "COMMAND")
	fmt.Println(strings.Repeat("-", 80))
	
	for id, proc := range result.Processes {
		uptime := "0s"
		if !proc.StartTime.IsZero() && proc.State == "running" {
			duration := time.Since(proc.StartTime)
			uptime = formatDuration(duration)
		}
		
		pid := "-"
		if proc.PID > 0 {
			pid = fmt.Sprintf("%d", proc.PID)
		}
		
		fmt.Printf("%-12s %-10s %-6s %-10s %s\n",
			id,
			string(proc.State),
			pid,
			uptime,
			proc.Command,
		)
	}
}

func showLogs(cfg *config.Config, args []string) {
	// 解析参数
	stream := "all"
	limit := 50
	follow := false
	since := ""
	processID := ""
	
	// 检查是否有 --help 选项
	for _, arg := range args {
		if arg == "--help" || arg == "-h" {
			printLogsHelp()
			return
		}
	}
	
	// 解析选项
	i := 0
	for i < len(args) {
		switch args[i] {
		case "--stream":
			if i+1 < len(args) {
				stream = args[i+1]
				i += 2
			} else {
				fmt.Println("Error: --stream requires a value")
				printLogsHelp()
				return
			}
		case "--limit":
			if i+1 < len(args) {
				if n, err := strconv.Atoi(args[i+1]); err == nil {
					limit = n
				}
				i += 2
			} else {
				fmt.Println("Error: --limit requires a value")
				printLogsHelp()
				return
			}
		case "--follow", "-f":
			follow = true
			i++
		case "--since":
			if i+1 < len(args) {
				since = args[i+1]
				i += 2
			} else {
				fmt.Println("Error: --since requires a value")
				printLogsHelp()
				return
			}
		default:
			// 如果不是选项，则认为是进程名
			if processID == "" {
				processID = args[i]
			}
			i++
		}
	}
	
	// 如果没有指定进程名，则显示所有进程的日志
	if processID == "" {
		showAllLogs(cfg, stream, limit, follow, since)
		return
	}
	
	// 使用重构后的函数显示单个进程日志
	showProcessLogs(cfg, processID, stream, limit, follow, since)
}

func showAllLogs(cfg *config.Config, stream string, limit int, follow bool, since string) {
	// 创建HTTP客户端
	client := &http.Client{}
	
	// 首先获取所有进程列表
	baseURL := fmt.Sprintf("http://localhost:%d", cfg.Server.Port)
	req, err := http.NewRequest("GET", baseURL+"/api/v1/processes", nil)
	if err != nil {
		fmt.Printf("Error creating request: %v\n", err)
		return
	}
	
	// 添加认证头
	if err := addAuthHeader(req, cfg); err != nil {
		fmt.Printf("Authentication error: %v\n", err)
		return
	}
	
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("Error connecting to daemon: %v\n", err)
		fmt.Println("Make sure the daemon is running with 'procman start'")
		return
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		fmt.Printf("Error: HTTP %d\n", resp.StatusCode)
		return
	}
	
	var result struct {
		Processes map[string]*process.ProcessStatus `json:"processes"`
		Count     int                              `json:"count"`
	}
	
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		fmt.Printf("Error decoding response: %v\n", err)
		return
	}
	
	if result.Count == 0 {
		fmt.Println("No processes found")
		return
	}
	
	// 在follow模式下，我们需要特殊处理，因为每个进程的SSE流会阻塞
	if follow {
		fmt.Println("Following logs for all processes (press Ctrl+C to stop)...")
		// 为每个进程启动goroutine来follow日志
		for processID := range result.Processes {
			go func(pid string) {
				fmt.Printf("\n=== Logs for process %s ===\n", pid)
				showProcessLogs(cfg, pid, stream, limit, true, since)
			}(processID)
		}
		// 等待用户中断
		select {}
	} else {
		// 非follow模式，逐个显示日志
		for processID := range result.Processes {
			fmt.Printf("\n=== Logs for process %s ===\n", processID)
			showProcessLogs(cfg, processID, stream, limit, false, since)
			fmt.Println()
		}
	}
}

func showProcessLogs(cfg *config.Config, processID string, stream string, limit int, follow bool, since string) {
	// 创建HTTP客户端
	client := &http.Client{}
	
	// 通过 HTTP API 获取进程日志
	baseURL := fmt.Sprintf("http://localhost:%d", cfg.Server.Port)
	
	// 构建查询参数
	params := url.Values{}
	params.Add("stream", stream)
	params.Add("limit", strconv.Itoa(limit))
	if follow {
		params.Add("follow", "true")
	}
	if since != "" {
		params.Add("since", since)
	}
	
	// 构建完整 URL
	logURL := fmt.Sprintf("%s/api/v1/processes/%s/logs?%s", baseURL, processID, params.Encode())
	req, err := http.NewRequest("GET", logURL, nil)
	if err != nil {
		fmt.Printf("Error creating request: %v\n", err)
		return
	}
	
	// 添加认证头
	if err := addAuthHeader(req, cfg); err != nil {
		fmt.Printf("Authentication error: %v\n", err)
		return
	}
	
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("Error connecting to daemon: %v\n", err)
		return
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		fmt.Printf("Error: HTTP %d\n", resp.StatusCode)
		return
	}
	
	if follow {
		// Handle SSE stream for real-time logs
		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "data:") {
				// Parse JSON data from SSE
				jsonData := strings.TrimPrefix(line, "data:")
				jsonData = strings.TrimSpace(jsonData)
				
				if jsonData == "" {
					continue
				}
				
				var entry struct {
					Timestamp string `json:"timestamp"`
					ProcessID string `json:"process_id"`
					Stream    string `json:"stream"`
					Message   string `json:"message"`
				}
				if err := json.Unmarshal([]byte(jsonData), &entry); err == nil {
					// Format and print the log entry
					timestamp, _ := time.Parse(time.RFC3339, entry.Timestamp)
					fmt.Printf("[%s] %s\n", 
						timestamp.Format("2006-01-02 15:04:05"), 
						entry.Message)
					
					// Flush output for real-time display
					os.Stdout.Sync()
				}
			}
			// Skip empty lines and event: lines
			if line == "" || strings.HasPrefix(line, "event:") {
				continue
			}
		}
	} else {
		// Non-follow mode: parse JSON response
		var result struct {
			Message    string `json:"message"`
			Process    string `json:"process"`
			Logs       string `json:"logs"`
			LogEntries []struct {
				Timestamp string `json:"timestamp"`
				Stream    string `json:"stream"`
				Message   string `json:"message"`
			} `json:"log_entries"`
		}
		
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			fmt.Printf("Error decoding response: %v\n", err)
			return
		}
		
		if len(result.LogEntries) > 0 {
		// Display structured log entries
		for _, entry := range result.LogEntries {
			timestamp, _ := time.Parse(time.RFC3339, entry.Timestamp)
			fmt.Printf("[%s] %s | %s\n", 
				timestamp.Format("2006-01-02 15:04:05.000"), 
				entry.Stream, 
				entry.Message)
		}
	} else if result.Logs != "" {
		// Fallback to old format
		fmt.Print(result.Logs)
	} else {
		fmt.Printf("No logs available for process %s\n", processID)
	}
	}
}

func printLogsHelp() {
	fmt.Println("Usage: procman logs [process-id] [options]")
	fmt.Println("\nOptions:")
	fmt.Println("  -f, --follow       Follow log output in real-time")
	fmt.Println("  --stream STREAM    Filter by stream (stdout, stderr, all) [default: all]")
	fmt.Println("  --limit N          Show last N lines [default: 50]")
	fmt.Println("  --since TIME       Show logs since TIME (format: 2024-01-01T12:00:00)")
	fmt.Println("  -h, --help         Show this help message")
	fmt.Println("\nExamples:")
	fmt.Println("  procman logs                    Show logs for all processes")
	fmt.Println("  procman logs web.1              Show logs for web.1 process")
	fmt.Println("  procman logs -f                 Follow all logs in real-time")
	fmt.Println("  procman logs web.1 -f           Follow web.1 logs in real-time")
	fmt.Println("  procman logs --limit 100        Show last 100 lines")
	fmt.Println("  procman logs --stream stderr    Show only stderr output")
}

// addAuthHeader 为HTTP请求添加认证头
func addAuthHeader(req *http.Request, cfg *config.Config) error {
	var token string
	
	// 首先检查环境变量是否配置了admin token
	if adminToken := os.Getenv("PROCMAN_ADMIN_TOKEN"); adminToken != "" {
		token = adminToken
	} else {
		// 如果没有环境变量，尝试从token文件读取admin token
		d := daemon.New(cfg.PIDFile, cfg.Logging.Output, cfg.Server.Port, cfg)
		fileToken, err := d.GetAdminToken()
		if err != nil {
			return fmt.Errorf("failed to get admin token: %w", err)
		}
		token = fileToken
	}
	
	// 添加Bearer token认证头
	req.Header.Set("Authorization", "Bearer "+token)
	return nil
}

func formatDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%.0fs", d.Seconds())
	} else if d < time.Hour {
		return fmt.Sprintf("%.0fm", d.Minutes())
	} else {
		return fmt.Sprintf("%.1fh", d.Hours())
	}
}

func usage() {
	fmt.Printf(`Procman - Process Manager

Usage: procman [options] <command>

Commands:
  start    Start the daemon
  stop     Stop the daemon
  restart  Restart the daemon
  status   Show daemon status
  run      Run in foreground (for debugging)
  up       Start all processes or specific processes
  down     Stop all processes or specific processes
  ps       List all processes and their status
  logs     Show logs for processes

Options:
  -config string    Path to config file
  -pid-file string  Path to PID file
  -port int         Port to listen on
  -procfile string  Path to Procfile
  -h, -help         Show this help message

Environment Variables:
  PROCMAN_PORT      Port to listen on
  PROCMAN_PID_FILE  Path to PID file
  PROCMAN_LOG_FILE  Path to log file
  PROCMAN_DATA_DIR  Data directory path

Examples:
  procman start
  procman -port 8080 start
  procman up
  procman up web.1
  procman down
  procman down web.1
  procman ps
  procman logs
  procman logs web.1
  procman logs -f
`)
}
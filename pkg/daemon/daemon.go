package daemon

import (
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"syscall"
	"time"

	"github.com/coreseekdev/procman/pkg/server"
)

type Daemon struct {
	pidFile string
	logFile string
	port    int
}

func New(pidFile, logFile string, port int) *Daemon {
	return &Daemon{
		pidFile: pidFile,
		logFile: logFile,
		port:    port,
	}
}

func (d *Daemon) Start() error {
	// Check if already running
	if pid, err := d.GetPID(); err == nil {
		if d.IsRunning(pid) {
			return fmt.Errorf("daemon is already running with PID %d", pid)
		}
	}

	// Fork process
	if !isChild() {
		return d.fork()
	}

	// Child process
	return d.run()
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

func (d *Daemon) fork() error {
	// Create PID file directory
	if err := os.MkdirAll(filepath.Dir(d.pidFile), 0755); err != nil {
		return fmt.Errorf("failed to create PID file directory: %w", err)
	}

	// Create log file directory
	if err := os.MkdirAll(filepath.Dir(d.logFile), 0755); err != nil {
		return fmt.Errorf("failed to create log file directory: %w", err)
	}

	// Set child flag
	os.Setenv("PROCMAN_CHILD", "1")

	// Get current executable path
	execPath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("failed to get executable path: %w", err)
	}

	// Start child process
	attr := &os.ProcAttr{
		Env:   os.Environ(),
		Files: []*os.File{os.Stdin, os.Stdout, os.Stderr},
	}

	// Platform-specific attributes
	if runtime.GOOS == "windows" {
		// Windows doesn't need special attributes for daemon-like behavior
		// The parent will just exit
	} else {
		// Unix/Linux: create new session
		attr.Sys = &syscall.SysProcAttr{
			Setsid: true,
		}
	}

	proc, err := os.StartProcess(execPath, os.Args, attr)
	if err != nil {
		return fmt.Errorf("failed to start daemon: %w", err)
	}
	_ = proc

	// Parent process exits
	os.Exit(0)
	return nil
}

func (d *Daemon) run() error {
	// Write PID file
	pid := os.Getpid()
	if err := os.WriteFile(d.pidFile, []byte(strconv.Itoa(pid)), 0644); err != nil {
		return fmt.Errorf("failed to write PID file: %w", err)
	}

	// Redirect output to log file
	if d.logFile != "" {
		logFile, err := os.OpenFile(d.logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			return fmt.Errorf("failed to open log file: %w", err)
		}
		defer logFile.Close()

		// Redirect stdout and stderr
		if err := dup2(logFile.Fd(), os.Stdout.Fd()); err != nil {
			return fmt.Errorf("failed to redirect stdout: %w", err)
		}
		if err := dup2(logFile.Fd(), os.Stderr.Fd()); err != nil {
			return fmt.Errorf("failed to redirect stderr: %w", err)
		}
	}

	// Start HTTP server
	srv := server.New(&server.ServerConfig{
		Port: d.port,
	})

	// Setup signal handling
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGTERM, syscall.SIGINT)

	// Start server in goroutine
	go func() {
		if err := srv.Start(); err != nil {
			fmt.Printf("Server error: %v\n", err)
			d.cleanup()
			os.Exit(1)
		}
	}()

	fmt.Printf("Procman daemon started on port %d\n", d.port)

	// Wait for signal
	for {
		select {
		case sig := <-sigChan:
			fmt.Printf("Received signal: %v\n", sig)
			if err := srv.Stop(); err != nil {
				fmt.Printf("Error stopping server: %v\n", err)
			}
			d.cleanup()
			os.Exit(0)
		default:
			time.Sleep(1 * time.Second)
		}
	}
}

func (d *Daemon) cleanup() {
	// Remove PID file
	os.Remove(d.pidFile)
}

func isChild() bool {
	return os.Getenv("PROCMAN_CHILD") == "1"
}

// dup2 is a cross-platform implementation of dup2
func dup2(oldfd, newfd uintptr) error {
	if runtime.GOOS == "windows" {
		// Windows: use standard library Dup
		return syscall.Dup2(int(oldfd), int(newfd))
	}
	
	// Unix systems
	return syscall.Dup2(int(oldfd), int(newfd))
}
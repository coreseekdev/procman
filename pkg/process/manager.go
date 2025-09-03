package process

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"github.com/coreseekdev/procman/pkg/procfile"
)

// ProcessState 进程状态
type ProcessState string

const (
	StateStopped   ProcessState = "stopped"
	StateStarting  ProcessState = "starting"
	StateRunning   ProcessState = "running"
	StateStopping  ProcessState = "stopping"
	StateFailed    ProcessState = "failed"
	StateRestarting ProcessState = "restarting"
)

// Process 进程实例
type Process struct {
	mu          sync.RWMutex
	ID          string            // 进程ID (格式: name.1, name.2 等)
	Name        string            // 进程名称
	Command     string            // 执行命令
	Env         map[string]string // 环境变量
	WorkingDir  string            // 工作目录
	Port        int               // 端口号
	DependsOn   []string          // 依赖的进程
	HealthCheck *HealthCheck      // 健康检查配置
	
	State       ProcessState      // 当前状态
	PID         int               // 进程ID
	ExitCode    int               // 退出码
	RestartCount int              // 重启次数
	StartTime   time.Time         // 启动时间
	EndTime     time.Time         // 结束时间
	
	Cmd         *exec.Cmd         // 命令对象
	CancelFunc  context.CancelFunc // 取消函数
	
	Logs        *ProcessLogger    // 日志记录器
}

// HealthCheck 健康检查配置
type HealthCheck struct {
	Path     string        // 检查路径
	Interval time.Duration // 检查间隔
	Timeout  time.Duration // 超时时间
	Retries  int           // 重试次数
}

// ProcessManager 进程管理器
type ProcessManager struct {
	mu         sync.RWMutex
	procfile   *procfile.Procfile
	processes  map[string]*Process
	workingDir string
	ctx        context.Context
	cancel     context.CancelFunc
	
	// 事件通道
	ProcessEvents chan *ProcessEvent
}

// ProcessEvent 进程事件
type ProcessEvent struct {
	Type      EventType
	ProcessID string
	State     ProcessState
	Timestamp time.Time
	Message   string
}

// EventType 事件类型
type EventType string

const (
	EventStarted  EventType = "started"
	EventStopped  EventType = "stopped"
	EventFailed   EventType = "failed"
	EventRestart  EventType = "restart"
	EventLog      EventType = "log"
)

// NewProcessManager 创建新的进程管理器
func NewProcessManager(pf *procfile.Procfile, workingDir string) *ProcessManager {
	ctx, cancel := context.WithCancel(context.Background())
	
	return &ProcessManager{
		procfile:      pf,
		processes:     make(map[string]*Process),
		workingDir:    workingDir,
		ctx:           ctx,
		cancel:        cancel,
		ProcessEvents: make(chan *ProcessEvent, 100),
	}
}

// CreateProcesses 从 Procfile 创建所有进程
func (pm *ProcessManager) CreateProcesses() error {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	
	for name, entry := range pm.procfile.GetEntries() {
		// 确定进程数量
		scale := entry.Scale
		if scale <= 0 {
			scale = 1
		}
		
		// 创建进程实例
		for i := 1; i <= scale; i++ {
			processID := name
			if scale > 1 {
				processID = fmt.Sprintf("%s.%d", name, i)
			}
			
			process := &Process{
				ID:         processID,
				Name:       name,
				Command:    entry.Command,
				Env:        entry.Env,
				WorkingDir: pm.workingDir,
				Port:       entry.Port,
				DependsOn:  entry.Depends,
				State:      StateStopped,
			}
			
			// 转换健康检查配置
			if entry.Health != nil {
				interval, _ := time.ParseDuration(entry.Health.Interval)
				timeout, _ := time.ParseDuration(entry.Health.Timeout)
				process.HealthCheck = &HealthCheck{
					Path:     entry.Health.Path,
					Interval: interval,
					Timeout:  timeout,
					Retries:  entry.Health.Retries,
				}
			}
			
			// 创建日志记录器
			if err := process.createLogger(); err != nil {
				return fmt.Errorf("failed to create logger for %s: %w", processID, err)
			}
			
			pm.processes[processID] = process
		}
	}
	
	return nil
}

// StartAll 启动所有进程
func (pm *ProcessManager) StartAll() error {
	// 按依赖顺序启动
	sorted, err := pm.sortByDependencies()
	if err != nil {
		return err
	}
	
	for _, name := range sorted {
		processes := pm.getProcessesByName(name)
		for _, proc := range processes {
			if err := pm.StartProcess(proc.ID); err != nil {
				pm.emitEvent(EventFailed, proc.ID, proc.State, 
					fmt.Sprintf("Failed to start process: %v", err))
			}
		}
	}
	
	return nil
}

// StartProcess 启动单个进程
func (pm *ProcessManager) StartProcess(processID string) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	
	process, exists := pm.processes[processID]
	if !exists {
		return fmt.Errorf("process %s not found", processID)
	}
	
	if process.State != StateStopped {
		return fmt.Errorf("process %s is not stopped (current state: %s)", 
			processID, process.State)
	}
	
	// 检查依赖
	for _, depName := range process.DependsOn {
		depProcesses := pm.getProcessesByName(depName)
		allRunning := true
		for _, depProc := range depProcesses {
			if depProc.State != StateRunning {
				allRunning = false
				break
			}
		}
		if !allRunning {
			return fmt.Errorf("dependency %s is not running", depName)
		}
	}
	
	// 设置环境变量
	env := os.Environ()
	for k, v := range process.Env {
		env = append(env, fmt.Sprintf("%s=%s", k, v))
	}
	
	// 添加端口环境变量
	if process.Port > 0 {
		env = append(env, fmt.Sprintf("PORT=%d", process.Port))
	}
	
	// 创建命令
	ctx, cancel := context.WithCancel(pm.ctx)
	process.Cmd = exec.CommandContext(ctx, "sh", "-c", process.Command)
	process.Cmd.Env = env
	process.Cmd.Dir = process.WorkingDir
	
	// 创建并打开日志文件
	logFile, err := os.OpenFile(process.Logs.OutputPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("failed to open log file: %w", err)
	}
	process.Logs.LogFile = logFile
	
	// 设置输出
	process.Cmd.Stdout = logFile
	process.Cmd.Stderr = logFile
	
	// 启动进程
	process.State = StateStarting
	process.CancelFunc = cancel
	pm.emitEvent(EventStarted, processID, StateStarting, "Process starting")
	
	if err := process.Cmd.Start(); err != nil {
		process.State = StateFailed
		process.ExitCode = -1
		pm.emitEvent(EventFailed, processID, StateFailed, 
			fmt.Sprintf("Failed to start process: %v", err))
		return err
	}
	
	process.PID = process.Cmd.Process.Pid
	process.StartTime = time.Now()
	process.State = StateRunning
	pm.emitEvent(EventStarted, processID, StateRunning, "Process started")
	
	// 启动监控 goroutine
	go pm.monitorProcess(process)
	
	// 启动健康检查
	if process.HealthCheck != nil {
		go pm.healthCheck(process)
	}
	
	return nil
}

// StopProcess 停止单个进程
func (pm *ProcessManager) StopProcess(processID string) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	
	process, exists := pm.processes[processID]
	if !exists {
		return fmt.Errorf("process %s not found", processID)
	}
	
	if process.State != StateRunning {
		return fmt.Errorf("process %s is not running", processID)
	}
	
	process.State = StateStopping
	pm.emitEvent(EventStopped, processID, StateStopping, "Process stopping")
	
	// 发送 SIGTERM
	if err := process.Cmd.Process.Signal(syscall.SIGTERM); err != nil {
		// 如果 SIGTERM 失败，尝试 SIGKILL
		if err := process.Cmd.Process.Kill(); err != nil {
			return fmt.Errorf("failed to kill process: %w", err)
		}
	}
	
	return nil
}

// RestartProcess 重启单个进程
func (pm *ProcessManager) RestartProcess(processID string) error {
	if err := pm.StopProcess(processID); err != nil {
		return err
	}
	
	// 等待进程完全停止
	for i := 0; i < 30; i++ {
		pm.mu.RLock()
		process, exists := pm.processes[processID]
		pm.mu.RUnlock()
		
		if !exists || process.State == StateStopped {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	
	return pm.StartProcess(processID)
}

// GetProcessStatus 获取进程状态
func (pm *ProcessManager) GetProcessStatus(processID string) (*ProcessStatus, error) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	
	process, exists := pm.processes[processID]
	if !exists {
		return nil, fmt.Errorf("process %s not found", processID)
	}
	
	return &ProcessStatus{
		ID:          process.ID,
		Name:        process.Name,
		State:       process.State,
		PID:         process.PID,
		Command:     process.Command,
		ExitCode:    process.ExitCode,
		RestartCount: process.RestartCount,
		StartTime:   process.StartTime,
		EndTime:     process.EndTime,
		Uptime:      time.Since(process.StartTime),
	}, nil
}

// GetAllStatus 获取所有进程状态
func (pm *ProcessManager) GetAllStatus() map[string]*ProcessStatus {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	
	status := make(map[string]*ProcessStatus)
	for id, process := range pm.processes {
		status[id] = &ProcessStatus{
			ID:          process.ID,
			Name:        process.Name,
			State:       process.State,
			PID:         process.PID,
			Command:     process.Command,
			ExitCode:    process.ExitCode,
			RestartCount: process.RestartCount,
			StartTime:   process.StartTime,
			EndTime:     process.EndTime,
			Uptime:      time.Since(process.StartTime),
		}
	}
	
	return status
}

// monitorProcess 监控进程
func (pm *ProcessManager) monitorProcess(process *Process) {
	err := process.Cmd.Wait()
	
	pm.mu.Lock()
	defer pm.mu.Unlock()
	
	process.State = StateStopped
	process.EndTime = time.Now()
	
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			process.ExitCode = exitErr.ExitCode()
		} else {
			process.ExitCode = -1
		}
		pm.emitEvent(EventFailed, process.ID, StateFailed, 
			fmt.Sprintf("Process exited with error: %v", err))
	} else {
		process.ExitCode = 0
		pm.emitEvent(EventStopped, process.ID, StateStopped, "Process stopped normally")
	}
}

// healthCheck 执行健康检查
func (pm *ProcessManager) healthCheck(process *Process) {
	ticker := time.NewTicker(process.HealthCheck.Interval)
	defer ticker.Stop()
	
	for {
		select {
		case <-pm.ctx.Done():
			return
		case <-ticker.C:
			if process.State != StateRunning {
				continue
			}
			
			// TODO: 实现 HTTP 健康检查
			// 这里需要发送 HTTP 请求到 health check 路径
		}
	}
}

// sortByDependencies 按依赖关系排序（拓扑排序）
func (pm *ProcessManager) sortByDependencies() ([]string, error) {
	entries := pm.procfile.GetEntries()
	
	// 构建依赖图
	graph := make(map[string][]string)
	inDegree := make(map[string]int)
	
	// 初始化
	for name := range entries {
		graph[name] = []string{}
		inDegree[name] = 0
	}
	
	// 添加边
	for name, entry := range entries {
		for _, dep := range entry.Depends {
			if _, exists := entries[dep]; exists {
				graph[dep] = append(graph[dep], name)
				inDegree[name]++
			}
		}
	}
	
	// 拓扑排序
	var result []string
	queue := []string{}
	
	// 找到所有入度为 0 的节点
	for name, degree := range inDegree {
		if degree == 0 {
			queue = append(queue, name)
		}
	}
	
	for len(queue) > 0 {
		// 取出队首
		current := queue[0]
		queue = queue[1:]
		result = append(result, current)
		
		// 更新相邻节点的入度
		for _, neighbor := range graph[current] {
			inDegree[neighbor]--
			if inDegree[neighbor] == 0 {
				queue = append(queue, neighbor)
			}
		}
	}
	
	// 检查是否有环
	if len(result) != len(entries) {
		return nil, fmt.Errorf("circular dependency detected")
	}
	
	return result, nil
}

// getProcessesByName 根据进程名获取所有实例
func (pm *ProcessManager) getProcessesByName(name string) []*Process {
	var processes []*Process
	for _, proc := range pm.processes {
		if proc.Name == name {
			processes = append(processes, proc)
		}
	}
	return processes
}

// emitEvent 发送事件
func (pm *ProcessManager) emitEvent(eventType EventType, processID string, state ProcessState, message string) {
	event := &ProcessEvent{
		Type:      eventType,
		ProcessID: processID,
		State:     state,
		Timestamp: time.Now(),
		Message:   message,
	}
	
	select {
	case pm.ProcessEvents <- event:
	default:
		// 通道满时丢弃事件
	}
}

// createLogger 创建日志记录器
func (p *Process) createLogger() error {
	// 使用配置中的日志目录
	logDir := filepath.Join(p.WorkingDir, "logs")
	
	// 创建日志目录
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return fmt.Errorf("failed to create log directory: %w", err)
	}
	
	// 日志文件路径
	logPath := filepath.Join(logDir, fmt.Sprintf("%s.log", p.ID))
	
	p.Logs = &ProcessLogger{
		OutputPath: logPath,
	}
	
	return nil
}
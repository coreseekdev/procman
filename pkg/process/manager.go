package process

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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
	
	Logger      ProcessLogger     // 日志记录器接口
}

// HealthCheck 健康检查配置
type HealthCheck struct {
	Path                 string        // 检查路径
	Port                 int           // 端口
	Interval             time.Duration // 检查间隔
	Timeout              time.Duration // 超时时间
	Retries              int           // 重试次数
	MaxFailures          int           // 最大失败次数
	ConsecutiveFailures  int           // 连续失败次数
	LastCheck            time.Time     // 最后检查时间
	LastSuccess          time.Time     // 最后成功时间
	LastFailure          time.Time     // 最后失败时间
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
	EventStarted             EventType = "started"
	EventStopped             EventType = "stopped"
	EventFailed              EventType = "failed"
	EventRestart             EventType = "restart"
	EventLog                 EventType = "log"
	EventHealthCheckFailed   EventType = "health_check_failed"
	EventHealthCheckMaxFailures EventType = "health_check_max_failures"
	EventError               EventType = "error"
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
				DependsOn:  entry.Depends,
				State:      StateStopped,
			}
			
			// 转换健康检查配置
			if entry.Health != nil {
				interval, _ := time.ParseDuration(entry.Health.Interval)
				timeout, _ := time.ParseDuration(entry.Health.Timeout)
				process.HealthCheck = &HealthCheck{
					Path:        entry.Health.Path,
					Port:        entry.Port,
					Interval:    interval,
					Timeout:     timeout,
					Retries:     entry.Health.Retries,
					MaxFailures: 3, // 默认最大失败次数
				}
			}
			
			// 创建 JSONL 日志记录器 - 使用与Procfile相同的目录
			logDir := filepath.Dir(pm.procfile.Path)
			if logDir == "" {
				logDir = pm.workingDir
			}
			procfileName := filepath.Base(pm.procfile.Path)
			if procfileName == "" || procfileName == "." {
				procfileName = "Procfile"
			}
			// Remove file extension if present
			if ext := filepath.Ext(procfileName); ext != "" {
				procfileName = strings.TrimSuffix(procfileName, ext)
			}
			if err := process.createJSONLLogger(procfileName, logDir); err != nil {
				return fmt.Errorf("failed to create JSONL logger for %s: %w", processID, err)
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
	
	// 如果进程正在停止，等待它完全停止
	if process.State == StateStopping {
		return fmt.Errorf("process %s is currently stopping, please wait", processID)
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
	
	// 创建命令
	ctx, cancel := context.WithCancel(pm.ctx)
	process.Cmd = exec.CommandContext(ctx, "sh", "-c", process.Command)
	process.Cmd.Env = env
	process.Cmd.Dir = process.WorkingDir
	
	// 设置输出到 JSONL logger
	process.Cmd.Stdout = process.Logger.StdoutPipe(process)
	process.Cmd.Stderr = process.Logger.StderrPipe(process)
	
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
	
	// 等待进程完全停止，带超时检查
	go func() {
		// 定期检查进程是否已经退出
		checkInterval := time.NewTicker(1 * time.Second)
		timeout := time.After(10 * time.Second) // 10秒超时
		
		defer checkInterval.Stop()
		
		for {
			select {
			case <-checkInterval.C:
				// 检查进程是否已经退出
				if process.Cmd.Process == nil {
					return
				}
				
				// 发送信号 0 检查进程是否存在
				if err := process.Cmd.Process.Signal(syscall.Signal(0)); err != nil {
					// 进程已经退出
					pm.mu.Lock()
					if process.State == StateStopping {
						process.State = StateStopped
						process.EndTime = time.Now()
						pm.emitEvent(EventStopped, processID, StateStopped, "Process stopped")
					}
					pm.mu.Unlock()
					return
				}
				
			case <-timeout:
				// 超时后强制杀死进程
				pm.mu.Lock()
				if process.State == StateStopping && process.Cmd.Process != nil {
					if err := process.Cmd.Process.Kill(); err == nil {
						process.State = StateStopped
						process.EndTime = time.Now()
						pm.emitEvent(EventStopped, processID, StateStopped, "Process forcefully killed")
					}
				}
				pm.mu.Unlock()
				return
				
			case <-pm.ctx.Done():
				return
			}
		}
	}()
	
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

// GetProcess 获取进程实例
func (pm *ProcessManager) GetProcess(processID string) (*Process, error) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	
	process, exists := pm.processes[processID]
	if !exists {
		return nil, fmt.Errorf("process %s not found", processID)
	}
	
	return process, nil
}

// GetProcessStatus 获取进程状态
func (pm *ProcessManager) GetProcessStatus(processID string) (*ProcessStatus, error) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	
	process, exists := pm.processes[processID]
	if !exists {
		return nil, fmt.Errorf("process %s not found", processID)
	}
	
	status := &ProcessStatus{
		ID:          process.ID,
		Name:        process.Name,
		State:       process.State,
		PID:         process.PID,
		Command:     process.Command,
		ExitCode:    process.ExitCode,
		RestartCount: process.RestartCount,
		StartTime:   process.StartTime,
	}
	
	// 添加健康检查状态
	if process.HealthCheck != nil {
		status.HealthStatus = &HealthStatus{
			Enabled:             true,
			ConsecutiveFailures: process.HealthCheck.ConsecutiveFailures,
			Status:              "unknown",
		}
		
		// 格式化时间戳
		if !process.HealthCheck.LastCheck.IsZero() {
			status.HealthStatus.LastCheck = process.HealthCheck.LastCheck.Format(time.RFC3339)
		}
		if !process.HealthCheck.LastSuccess.IsZero() {
			status.HealthStatus.LastSuccess = process.HealthCheck.LastSuccess.Format(time.RFC3339)
		}
		if !process.HealthCheck.LastFailure.IsZero() {
			status.HealthStatus.LastFailure = process.HealthCheck.LastFailure.Format(time.RFC3339)
		}
		
		// 根据连续失败次数确定状态
		if process.HealthCheck.ConsecutiveFailures > 0 {
			status.HealthStatus.Status = "unhealthy"
		} else if process.State == StateRunning && !process.HealthCheck.LastSuccess.IsZero() {
			status.HealthStatus.Status = "healthy"
		} else if process.State == StateRunning {
			status.HealthStatus.Status = "unknown"
		}
	}
	
	return status, nil
}

// GetAllStatus 获取所有进程状态
func (pm *ProcessManager) GetAllStatus() map[string]*ProcessStatus {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	
	status := make(map[string]*ProcessStatus)
	for id, process := range pm.processes {
		s := &ProcessStatus{
			ID:          process.ID,
			Name:        process.Name,
			State:       process.State,
			PID:         process.PID,
			Command:     process.Command,
			ExitCode:    process.ExitCode,
			RestartCount: process.RestartCount,
			StartTime:   process.StartTime,
			// Remove EndTime and Uptime - frontend will calculate uptime from StartTime
		}
		
		status[id] = s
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
	
	// 关闭日志记录器
	if process.Logger != nil {
		if err := process.Logger.Close(); err != nil {
			pm.emitEvent(EventError, process.ID, StateStopped, 
				fmt.Sprintf("Failed to close logger: %v", err))
		}
	}
	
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
	
	// 创建 HTTP 客户端
	client := &http.Client{
		Timeout: process.HealthCheck.Timeout,
	}
	
	for {
		select {
		case <-pm.ctx.Done():
			return
		case <-ticker.C:
			if process.State != StateRunning {
				continue
			}
			
			// 更新最后检查时间
			process.HealthCheck.LastCheck = time.Now()
			
			// 构建 URL
			url := fmt.Sprintf("http://localhost:%d%s", process.HealthCheck.Port, process.HealthCheck.Path)
			
			// 发送 HTTP 请求
			resp, err := client.Get(url)
			if err != nil {
				process.HealthCheck.LastFailure = time.Now()
				pm.handleHealthCheckFailure(process, fmt.Sprintf("Health check failed: %v", err))
				continue
			}
			resp.Body.Close()
			
			// 检查状态码
			if resp.StatusCode < 200 || resp.StatusCode >= 300 {
				process.HealthCheck.LastFailure = time.Now()
				pm.handleHealthCheckFailure(process, fmt.Sprintf("Health check returned status: %d", resp.StatusCode))
				continue
			}
			
			// 健康检查成功，重置失败计数并更新成功时间
			process.HealthCheck.ConsecutiveFailures = 0
			process.HealthCheck.LastSuccess = time.Now()
		}
	}
}

// handleHealthCheckFailure 处理健康检查失败
func (pm *ProcessManager) handleHealthCheckFailure(process *Process, reason string) {
	process.HealthCheck.ConsecutiveFailures++
	
	// 记录健康检查失败事件
	pm.emitEvent(EventHealthCheckFailed, process.ID, StateRunning, reason)
	
	// 检查是否达到重启阈值
	if process.HealthCheck.ConsecutiveFailures >= process.HealthCheck.MaxFailures {
		pm.emitEvent(EventHealthCheckMaxFailures, process.ID, StateRunning, 
			fmt.Sprintf("Health check failed %d times, restarting process", process.HealthCheck.ConsecutiveFailures))
		
		// 重启进程
		go func() {
			// 先停止进程
			if err := pm.StopProcess(process.ID); err != nil {
				pm.emitEvent(EventError, process.ID, StateRunning, fmt.Sprintf("Failed to stop process: %v", err))
				return
			}
			
			// 等待一小段时间再启动
			time.Sleep(1 * time.Second)
			
			// 启动进程
			if err := pm.StartProcess(process.ID); err != nil {
				pm.emitEvent(EventError, process.ID, StateRunning, fmt.Sprintf("Failed to restart process: %v", err))
			}
		}()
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

// createJSONLLogger 创建 JSONL 日志记录器
func (p *Process) createJSONLLogger(procfileName, logDir string) error {
	logger, err := NewJSONLLogger(procfileName, logDir)
	if err != nil {
		return err
	}
	
	p.Logger = logger
	return nil
}

// ClearAllLogs clears all logs for the entire Procfile
func (pm *ProcessManager) ClearAllLogs() error {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	
	// Get any process to access the shared logger
	for _, process := range pm.processes {
		if process.Logger != nil {
			return process.Logger.ClearLogs()
		}
	}
	
	return fmt.Errorf("no logger found")
}

// GetProcfileDir returns the directory containing the Procfile
func (pm *ProcessManager) GetProcfileDir() string {
	if pm.procfile == nil || pm.procfile.Path == "" {
		return pm.workingDir
	}
	
	dir := filepath.Dir(pm.procfile.Path)
	if dir == "" || dir == "." {
		return pm.workingDir
	}
	
	return dir
}

// GetEnvFilePath returns the environment file path and display path following the same pattern as logs.jsonl
func (pm *ProcessManager) GetEnvFilePath() (string, string) {
	if pm.procfile == nil {
		return "", ""
	}
	
	// Get the directory where the Procfile is located
	logDir := filepath.Dir(pm.procfile.Path)
	if logDir == "" {
		logDir = pm.workingDir
	}
	
	// Get the Procfile name without extension (same logic as in createJSONLLogger)
	procfileName := filepath.Base(pm.procfile.Path)
	if procfileName == "" || procfileName == "." {
		procfileName = "Procfile"
	}
	// Remove file extension if present
	if ext := filepath.Ext(procfileName); ext != "" {
		procfileName = strings.TrimSuffix(procfileName, ext)
	}
	
	// Create env file path following the pattern: procfileName.env
	envFilePath := filepath.Join(logDir, fmt.Sprintf("%s.env", procfileName))
	
	// Return both the actual file path and the display path
	return envFilePath, envFilePath
}
package process

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// ProcessMetrics 进程资源使用指标
type ProcessMetrics struct {
	CPUPercent     float64   `json:"cpuPercent"`     // CPU使用率百分比
	MemoryRSS      uint64    `json:"memoryRSS"`      // 驻留集大小（字节）
	MemoryVMS      uint64    `json:"memoryVMS"`      // 虚拟内存大小（字节）
	MemoryPercent  float64   `json:"memoryPercent"`  // 内存使用率百分比
	Threads        int32     `json:"threads"`        // 线程数
	OpenFiles      int32     `json:"openFiles"`      // 打开文件数
	LastUpdateTime time.Time `json:"lastUpdateTime"`  // 最后更新时间
}

// ProcessMonitor 进程监控器
type ProcessMonitor struct {
	interval time.Duration
	stopChan chan struct{}
}

// NewProcessMonitor 创建新的进程监控器
func NewProcessMonitor(interval time.Duration) *ProcessMonitor {
	return &ProcessMonitor{
		interval: interval,
		stopChan: make(chan struct{}),
	}
}

// Start 开始监控进程
func (pm *ProcessMonitor) Start(process *Process) {
	ticker := time.NewTicker(pm.interval)
	defer ticker.Stop()

	for {
		select {
		case <-pm.stopChan:
			return
		case <-ticker.C:
			if process.State == StateRunning && process.PID > 0 {
				metrics := pm.collectMetrics(process.PID)
				process.mu.Lock()
				process.Metrics = metrics
				process.mu.Unlock()
			}
		}
	}
}

// Stop 停止监控
func (pm *ProcessMonitor) Stop() {
	close(pm.stopChan)
}

// collectMetrics 收集进程指标
func (pm *ProcessMonitor) collectMetrics(pid int) *ProcessMetrics {
	metrics := &ProcessMetrics{
		LastUpdateTime: time.Now(),
	}

	// 在Linux系统上读取/proc/[pid]/stat获取CPU和内存信息
	if statData, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid)); err == nil {
		pm.parseStat(string(statData), metrics)
	}

	// 读取状态信息获取线程数
	if statusData, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid)); err == nil {
		pm.parseStatus(string(statusData), metrics)
	}

	// 统计打开文件数
	if fdCount, err := pm.countOpenFiles(pid); err == nil {
		metrics.OpenFiles = fdCount
	}

	return metrics
}

// parseStat 解析/proc/[pid]/stat文件
func (pm *ProcessMonitor) parseStat(stat string, metrics *ProcessMetrics) {
	fields := strings.Fields(stat)
	if len(fields) < 24 {
		return
	}

	// utime (第14个字段) - 用户态CPU时间
	utime, _ := strconv.ParseFloat(fields[13], 64)
	// stime (第15个字段) - 内核态CPU时间
	stime, _ := strconv.ParseFloat(fields[14], 64)
	// totaltime (第22个字段) - 进程总运行时间
	totaltime, _ := strconv.ParseFloat(fields[21], 64)

	// 计算CPU使用率
	if totaltime > 0 {
		metrics.CPUPercent = (utime + stime) / totaltime * 100
		if metrics.CPUPercent > 100 {
			metrics.CPUPercent = 100
		}
	}

	// RSS (第24个字段) - 驻留集大小（页数）
	rssPages, _ := strconv.ParseUint(fields[23], 10, 64)
	metrics.MemoryRSS = rssPages * 4096 // 假设页面大小为4KB

	// VMS (第23个字段) - 虚拟内存大小（字节）
	vms, _ := strconv.ParseUint(fields[22], 10, 64)
	metrics.MemoryVMS = vms
}

// parseStatus 解析/proc/[pid]/status文件
func (pm *ProcessMonitor) parseStatus(status string, metrics *ProcessMetrics) {
	lines := strings.Split(status, "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "Threads:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				if threads, err := strconv.ParseInt(fields[1], 10, 32); err == nil {
					metrics.Threads = int32(threads)
				}
			}
		} else if strings.HasPrefix(line, "VmRSS:") {
			fields := strings.Fields(line)
			if len(fields) >= 3 {
				if rssKB, err := strconv.ParseUint(fields[1], 10, 64); err == nil {
					metrics.MemoryRSS = rssKB * 1024
				}
			}
		} else if strings.HasPrefix(line, "VmSize:") {
			fields := strings.Fields(line)
			if len(fields) >= 3 {
				if vmsKB, err := strconv.ParseUint(fields[1], 10, 64); err == nil {
					metrics.MemoryVMS = vmsKB * 1024
				}
			}
		}
	}
}

// countOpenFiles 统计进程打开的文件数
func (pm *ProcessMonitor) countOpenFiles(pid int) (int32, error) {
	fdDir := fmt.Sprintf("/proc/%d/fd", pid)
	entries, err := os.ReadDir(fdDir)
	if err != nil {
		return 0, err
	}
	return int32(len(entries)), nil
}

// GetMemoryUsageRate 获取系统内存使用率
func GetMemoryUsageRate() float64 {
	// 读取/proc/meminfo
	meminfo, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}

	var totalMem, freeMem, buffers, cached uint64
	lines := strings.Split(string(meminfo), "\n")
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}

		switch fields[0] {
		case "MemTotal:":
			totalMem, _ = strconv.ParseUint(fields[1], 10, 64)
		case "MemFree:":
			freeMem, _ = strconv.ParseUint(fields[1], 10, 64)
		case "Buffers:":
			buffers, _ = strconv.ParseUint(fields[1], 10, 64)
		case "Cached:":
			cached, _ = strconv.ParseUint(fields[1], 10, 64)
		}
	}

	if totalMem == 0 {
		return 0
	}

	usedMem := totalMem - freeMem - buffers - cached
	return float64(usedMem) / float64(totalMem) * 100
}
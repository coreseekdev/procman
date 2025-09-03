package process

import (
	"time"
)

// ProcessStatus 进程状态信息
type ProcessStatus struct {
	ID             string        `json:"id"`
	Name           string        `json:"name"`
	State          ProcessState  `json:"state"`
	PID            int           `json:"pid"`
	Command        string        `json:"command"`
	ExitCode       int           `json:"exitCode"`
	RestartCount   int           `json:"restartCount"`
	StartTime      time.Time     `json:"startTime"`
	EndTime        time.Time     `json:"endTime"`
	Uptime         time.Duration `json:"uptime"`
	HealthStatus   *HealthStatus `json:"healthStatus,omitempty"`
	Metrics        *ProcessMetrics `json:"metrics,omitempty"`
}

// HealthStatus 健康检查状态
type HealthStatus struct {
	Enabled             bool   `json:"enabled"`
	LastCheck           string `json:"lastCheck,omitempty"`
	LastSuccess         string `json:"lastSuccess,omitempty"`
	LastFailure         string `json:"lastFailure,omitempty"`
	ConsecutiveFailures int    `json:"consecutiveFailures"`
	Status              string `json:"status"` // "healthy", "unhealthy", "unknown"
}
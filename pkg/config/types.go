package config

import "time"

// TLSConfig TLS配置
type TLSConfig struct {
	CertFile string `json:"certFile" yaml:"certFile"`
	KeyFile  string `json:"keyFile" yaml:"keyFile"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port         int           `json:"port" yaml:"port"`
	Host         string        `json:"host" yaml:"host"`
	ReadTimeout  time.Duration `json:"readTimeout" yaml:"readTimeout"`
	WriteTimeout time.Duration `json:"writeTimeout" yaml:"writeTimeout"`
	IdleTimeout  time.Duration `json:"idleTimeout" yaml:"idleTimeout"`
	TLS          *TLSConfig    `json:"tls,omitempty" yaml:"tls,omitempty"`
}

// ProcfileConfig Procfile配置
type ProcfileConfig struct {
	Path      string `json:"path" yaml:"path"`
	AutoReload bool   `json:"autoReload" yaml:"autoReload"`
}

// LoggingConfig 日志配置
type LoggingConfig struct {
	Level      string `json:"level" yaml:"level"`
	Format     string `json:"format" yaml:"format"`
	Output     string `json:"output" yaml:"output"`
	MaxSize    int    `json:"maxSize" yaml:"maxSize"`    // MB
	MaxBackups int    `json:"maxBackups" yaml:"maxBackups"`
	MaxAge     int    `json:"maxAge" yaml:"maxAge"`       // days
	Compress   bool   `json:"compress" yaml:"compress"`
}

// AuthConfig 认证配置
type AuthConfig struct {
	Enabled    bool   `json:"enabled" yaml:"enabled"`
	UsersFile  string `json:"usersFile" yaml:"usersFile"`
	SessionTTL int    `json:"sessionTTL" yaml:"sessionTTL"` // minutes
}

// TerminalConfig 终端配置
type TerminalConfig struct {
	MaxSessions  int           `json:"maxSessions" yaml:"maxSessions"`
	Timeout      time.Duration `json:"timeout" yaml:"timeout"`
	Shell        string        `json:"shell" yaml:"shell"`
	AllowedUsers []string      `json:"allowedUsers" yaml:"allowedUsers"`
}

// StorageConfig 存储配置
type StorageConfig struct {
	DataDir  string `json:"dataDir" yaml:"dataDir"`
	LogDir   string `json:"logDir" yaml:"logDir"`
	UseSQLite bool   `json:"useSQLite" yaml:"useSQLite"`
	DBPath   string `json:"dbPath" yaml:"dbPath"`
}

// Config 完整配置结构
type Config struct {
	PIDFile  string         `json:"pidFile" yaml:"pidFile"`
	Server   ServerConfig   `json:"server" yaml:"server"`
	Procfile ProcfileConfig `json:"procfile" yaml:"procfile"`
	Logging  LoggingConfig  `json:"logging" yaml:"logging"`
	Terminal TerminalConfig `json:"terminal" yaml:"terminal"`
	Auth     AuthConfig     `json:"auth" yaml:"auth"`
	Storage  StorageConfig  `json:"storage" yaml:"storage"`
}
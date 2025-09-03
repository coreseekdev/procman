package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Loader 配置加载器
type Loader struct {
	defaults *Config
}

// NewLoader 创建新的配置加载器
func NewLoader() *Loader {
	return &Loader{
		defaults: getDefaultConfig(),
	}
}

// Load 加载配置
func (l *Loader) Load(configFile string) (*Config, error) {
	cfg := l.defaults.Copy()

	// 1. 加载配置文件
	if configFile != "" {
		if err := l.loadFromFile(cfg, configFile); err != nil {
			return nil, fmt.Errorf("failed to load config file: %w", err)
		}
	} else {
		// 尝试默认配置文件位置
		defaultPaths := []string{
			"~/.procman/config.yaml",
			"~/.procman/config.yml",
			"./config.yaml",
			"./config.yml",
		}

		for _, path := range defaultPaths {
			if expandedPath, err := expandPath(path); err == nil {
				if _, err := os.Stat(expandedPath); err == nil {
					if err := l.loadFromFile(cfg, expandedPath); err == nil {
						break
					}
				}
			}
		}
	}

	// 2. 加载环境变量
	l.loadFromEnv(cfg)

	// 3. 验证配置
	if err := l.validate(cfg); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return cfg, nil
}

// loadFromFile 从文件加载配置
func (l *Loader) loadFromFile(cfg *Config, configFile string) error {
	data, err := os.ReadFile(configFile)
	if err != nil {
		return err
	}

	// 根据文件扩展名决定解析方式
	switch filepath.Ext(configFile) {
	case ".yaml", ".yml":
		if err := yaml.Unmarshal(data, cfg); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported config file format: %s", filepath.Ext(configFile))
	}

	// 展开配置文件中的路径
	l.expandConfigPaths(cfg)

	return nil
}

// loadFromEnv 从环境变量加载配置
func (l *Loader) loadFromEnv(cfg *Config) {
	// Server 配置
	if port := getEnvInt("PROCMAN_PORT"); port > 0 {
		cfg.Server.Port = port
	}
	if host := os.Getenv("PROCMAN_HOST"); host != "" {
		cfg.Server.Host = host
	}

	// 日志配置
	if logLevel := os.Getenv("PROCMAN_LOG_LEVEL"); logLevel != "" {
		cfg.Logging.Level = logLevel
	}
	if logFile := os.Getenv("PROCMAN_LOG_FILE"); logFile != "" {
		if expanded, err := expandPath(logFile); err == nil {
			cfg.Logging.Output = expanded
		} else {
			cfg.Logging.Output = logFile
		}
	}

	// 数据目录
	if dataDir := os.Getenv("PROCMAN_DATA_DIR"); dataDir != "" {
		if expanded, err := expandPath(dataDir); err == nil {
			cfg.Storage.DataDir = expanded
		} else {
			cfg.Storage.DataDir = dataDir
		}
	}

	// PID 文件
	if pidFile := os.Getenv("PROCMAN_PID_FILE"); pidFile != "" {
		if expanded, err := expandPath(pidFile); err == nil {
			cfg.PIDFile = expanded
		} else {
			cfg.PIDFile = pidFile
		}
	}

	// 认证配置
	if authEnabled := getEnvBool("PROCMAN_AUTH_ENABLED"); authEnabled != nil {
		cfg.Auth.Enabled = *authEnabled
	}
	if usersFile := os.Getenv("PROCMAN_USERS_FILE"); usersFile != "" {
		if expanded, err := expandPath(usersFile); err == nil {
			cfg.Auth.UsersFile = expanded
		} else {
			cfg.Auth.UsersFile = usersFile
		}
	}

	// 终端配置
	if maxSessions := getEnvInt("PROCMAN_MAX_TERMINAL_SESSIONS"); maxSessions > 0 {
		cfg.Terminal.MaxSessions = maxSessions
	}
	if shell := os.Getenv("PROCMAN_SHELL"); shell != "" {
		cfg.Terminal.Shell = shell
	}

	// 存储配置
	if useSQLite := getEnvBool("PROCMAN_USE_SQLITE"); useSQLite != nil {
		cfg.Storage.UseSQLite = *useSQLite
	}
	if dbPath := os.Getenv("PROCMAN_DB_PATH"); dbPath != "" {
		if expanded, err := expandPath(dbPath); err == nil {
			cfg.Storage.DBPath = expanded
		} else {
			cfg.Storage.DBPath = dbPath
		}
	}
}

// validate 验证配置
func (l *Loader) validate(cfg *Config) error {
	// 验证服务器配置
	if cfg.Server.Port <= 0 || cfg.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", cfg.Server.Port)
	}

	// 验证终端配置
	if cfg.Terminal.MaxSessions <= 0 {
		return fmt.Errorf("max terminal sessions must be positive")
	}

	// 展开PID文件路径
	if cfg.PIDFile != "" {
		expanded, err := expandPath(cfg.PIDFile)
		if err != nil {
			return fmt.Errorf("failed to expand PID file path: %w", err)
		}
		cfg.PIDFile = expanded
	}

	// 展开日志文件路径
	if cfg.Logging.Output != "" && cfg.Logging.Output != "stdout" && cfg.Logging.Output != "stderr" {
		expanded, err := expandPath(cfg.Logging.Output)
		if err != nil {
			return fmt.Errorf("failed to expand log file path: %w", err)
		}
		cfg.Logging.Output = expanded
	}

	// 验证存储配置
	if cfg.Storage.DataDir == "" {
		return fmt.Errorf("data directory cannot be empty")
	}

	// 确保目录存在
	dirs := []string{
		cfg.Storage.DataDir,
		filepath.Dir(cfg.PIDFile),
		filepath.Dir(cfg.Logging.Output),
	}

	for _, dir := range dirs {
		if dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0755); err != nil {
				return fmt.Errorf("failed to create directory %s: %w", dir, err)
			}
		}
	}

	return nil
}

// getDefaultConfig 获取默认配置
func getDefaultConfig() *Config {
	// 展开所有默认路径
	pidFile, _ := expandPath("~/.procman/procman.pid")
	usersFile, _ := expandPath("~/.procman/users.txt")
	dataDir, _ := expandPath("~/.procman/data")
	logDir, _ := expandPath("~/.procman/logs")
	dbPath, _ := expandPath("~/.procman/procman.db")
	
	return &Config{
		PIDFile: pidFile,
		Server: ServerConfig{
			Port:        8080,
			Host:        "0.0.0.0",
			ReadTimeout:  30 * time.Second,
			WriteTimeout: 30 * time.Second,
			IdleTimeout:  60 * time.Second,
		},
		Procfile: ProcfileConfig{
			Path:      "Procfile",
			AutoReload: false,
		},
		Logging: LoggingConfig{
			Level:      "info",
			Format:     "text",
			Output:     "stdout",
			MaxSize:    100,
			MaxBackups: 5,
			MaxAge:     30,
			Compress:   true,
		},
		Terminal: TerminalConfig{
			MaxSessions:  10,
			Timeout:      30 * time.Minute,
			Shell:        "/bin/bash",
			AllowedUsers: []string{},
		},
		Auth: AuthConfig{
			Enabled:    false,
			UsersFile:  usersFile,
			SessionTTL: 1440, // 24小时
		},
		Storage: StorageConfig{
			DataDir:   dataDir,
			LogDir:    logDir,
			UseSQLite: false,
			DBPath:    dbPath,
		},
	}
}

// Copy 复制配置
func (c *Config) Copy() *Config {
	copy := *c
	// 深拷贝切片和映射
	if c.Server.TLS != nil {
		tlsCopy := *c.Server.TLS
		copy.Server.TLS = &tlsCopy
	}
	return &copy
}

// getEnvInt 获取整数环境变量
func getEnvInt(key string) int {
	val := os.Getenv(key)
	if val == "" {
		return 0
	}
	var result int
	_, err := fmt.Sscanf(val, "%d", &result)
	if err != nil {
		return 0
	}
	return result
}

// getEnvBool 获取布尔环境变量
func getEnvBool(key string) *bool {
	val := os.Getenv(key)
	if val == "" {
		return nil
	}
	b := strings.ToLower(val) == "true" || val == "1"
	return &b
}

// expandConfigPaths 展开配置中的所有路径
func (l *Loader) expandConfigPaths(cfg *Config) {
	// 展开PID文件路径
	if cfg.PIDFile != "" {
		if expanded, err := expandPath(cfg.PIDFile); err == nil {
			cfg.PIDFile = expanded
		}
	}

	// 展开用户文件路径
	if cfg.Auth.UsersFile != "" {
		if expanded, err := expandPath(cfg.Auth.UsersFile); err == nil {
			cfg.Auth.UsersFile = expanded
		}
	}

	// 展开数据目录路径
	if cfg.Storage.DataDir != "" {
		if expanded, err := expandPath(cfg.Storage.DataDir); err == nil {
			cfg.Storage.DataDir = expanded
		}
	}

	// 展开日志目录路径
	if cfg.Storage.LogDir != "" {
		if expanded, err := expandPath(cfg.Storage.LogDir); err == nil {
			cfg.Storage.LogDir = expanded
		}
	}

	// 展开数据库路径
	if cfg.Storage.DBPath != "" {
		if expanded, err := expandPath(cfg.Storage.DBPath); err == nil {
			cfg.Storage.DBPath = expanded
		}
	}

	// 展开日志输出路径
	if cfg.Logging.Output != "" && cfg.Logging.Output != "stdout" && cfg.Logging.Output != "stderr" {
		if expanded, err := expandPath(cfg.Logging.Output); err == nil {
			cfg.Logging.Output = expanded
		}
	}
}

// expandPath 展开路径中的 ~
func expandPath(path string) (string, error) {
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, path[2:]), nil
	}
	return path, nil
}
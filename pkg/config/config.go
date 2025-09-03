package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

// LegacyConfig 旧版配置结构（保持向后兼容）
type LegacyConfig struct {
	PIDFile    string `json:"pid_file"`
	LogFile    string `json:"log_file"`
	Port       int    `json:"port"`
	DataDir    string `json:"data_dir"`
	ConfigFile string `json:"-"`
}

func DefaultLegacyConfig() *LegacyConfig {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "/tmp"
	}

	dataDir := filepath.Join(home, ".procman")
	return &LegacyConfig{
		PIDFile: filepath.Join(dataDir, "procman.pid"),
		LogFile: filepath.Join(dataDir, "procman.log"),
		Port:    8080,
		DataDir: dataDir,
	}
}

func Load(configFile string) (*LegacyConfig, error) {
	cfg := DefaultLegacyConfig()
	cfg.ConfigFile = configFile

	if configFile != "" {
		data, err := os.ReadFile(configFile)
		if err != nil && !os.IsNotExist(err) {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}

		if err == nil && len(data) > 0 {
			if err := json.Unmarshal(data, cfg); err != nil {
				return nil, fmt.Errorf("failed to parse config file: %w", err)
			}
		}
	}

	// Override with environment variables
	if port := os.Getenv("PROCMAN_PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			cfg.Port = p
		}
	}

	if pidFile := os.Getenv("PROCMAN_PID_FILE"); pidFile != "" {
		cfg.PIDFile = pidFile
	}

	if logFile := os.Getenv("PROCMAN_LOG_FILE"); logFile != "" {
		cfg.LogFile = logFile
	}

	if dataDir := os.Getenv("PROCMAN_DATA_DIR"); dataDir != "" {
		cfg.DataDir = dataDir
	}

	// Ensure data directory exists
	if err := os.MkdirAll(cfg.DataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}

	return cfg, nil
}

func (c *LegacyConfig) Save() error {
	if c.ConfigFile == "" {
		c.ConfigFile = filepath.Join(c.DataDir, "config.json")
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(c.ConfigFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}
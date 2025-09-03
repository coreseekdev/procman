package config

// ToLegacy 将新配置转换为旧配置（用于向后兼容）
func (c *Config) ToLegacy() *LegacyConfig {
	return &LegacyConfig{
		PIDFile: c.PIDFile,
		LogFile: c.Logging.Output,
		Port:    c.Server.Port,
		DataDir: c.Storage.DataDir,
	}
}

// FromLegacy 从旧配置创建新配置
func FromLegacy(legacy *LegacyConfig) *Config {
	return &Config{
		PIDFile: legacy.PIDFile,
		Server: ServerConfig{
			Port: legacy.Port,
		},
		Logging: LoggingConfig{
			Output: legacy.LogFile,
		},
		Storage: StorageConfig{
			DataDir: legacy.DataDir,
		},
	}
}
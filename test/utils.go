package test

import (
	"os"
	"path/filepath"
	"testing"
)

// SetupTestEnv 设置测试环境
func SetupTestEnv(t *testing.T) (string, func()) {
	// 创建临时目录
	tempDir, err := os.MkdirTemp("", "procman-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}

	// 设置环境变量
	oldEnv := map[string]string{
		"PROCMAN_DATA_DIR":    os.Getenv("PROCMAN_DATA_DIR"),
		"PROCMAN_PID_FILE":    os.Getenv("PROCMAN_PID_FILE"),
		"PROCMAN_LOG_FILE":    os.Getenv("PROCMAN_LOG_FILE"),
		"PROCMAN_USERS_FILE":  os.Getenv("PROCMAN_USERS_FILE"),
		"PROCMAN_USE_SQLITE":  os.Getenv("PROCMAN_USE_SQLITE"),
	}

	// 设置测试环境变量
	os.Setenv("PROCMAN_DATA_DIR", tempDir)
	os.Setenv("PROCMAN_PID_FILE", filepath.Join(tempDir, "procman.pid"))
	os.Setenv("PROCMAN_LOG_FILE", filepath.Join(tempDir, "procman.log"))
	os.Setenv("PROCMAN_USERS_FILE", filepath.Join(tempDir, "users.txt"))
	os.Setenv("PROCMAN_USE_SQLITE", "true")

	// 创建必要的子目录
	dirs := []string{
		filepath.Join(tempDir, "data"),
		filepath.Join(tempDir, "logs"),
		filepath.Join(tempDir, "sessions"),
	}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatalf("failed to create directory %s: %v", dir, err)
		}
	}

	// 创建测试用户文件
	usersFile := filepath.Join(tempDir, "users.txt")
	if err := os.WriteFile(usersFile, []byte("testuser\nadmin\n"), 0644); err != nil {
		t.Fatalf("failed to create test users file: %v", err)
	}

	// 返回清理函数
	cleanup := func() {
		// 恢复环境变量
		for key, value := range oldEnv {
			if value != "" {
				os.Setenv(key, value)
			} else {
				os.Unsetenv(key)
			}
		}

		// 清理临时目录
		os.RemoveAll(tempDir)
	}

	return tempDir, cleanup
}

// CreateTestProcfile 创建测试 Procfile
func CreateTestProcfile(t *testing.T, dir string, content string) string {
	procfile := filepath.Join(dir, "Procfile")
	if err := os.WriteFile(procfile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test Procfile: %v", err)
	}
	return procfile
}
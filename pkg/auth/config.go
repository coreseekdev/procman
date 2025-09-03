package auth

import (
	"os"
	"path/filepath"
)

// AuthConfig contains configuration needed for authentication
type AuthConfig struct {
	DataDir string
}

// NewAuthConfig creates a new auth configuration
func NewAuthConfig(dataDir string) *AuthConfig {
	if dataDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			home = "/tmp"
		}
		dataDir = filepath.Join(home, ".procman")
	}
	
	return &AuthConfig{
		DataDir: dataDir,
	}
}
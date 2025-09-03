package auth

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

// SimpleAuthConfig contains configuration needed for simple authentication
type SimpleAuthConfig struct {
	DataDir string
}

// NewSimpleAuthConfig creates a new simple auth configuration
func NewSimpleAuthConfig(dataDir string) *SimpleAuthConfig {
	if dataDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			home = "/tmp"
		}
		dataDir = filepath.Join(home, ".procman")
	}
	
	return &SimpleAuthConfig{
		DataDir: dataDir,
	}
}

// SimpleAuthHandler handles simple authentication
type SimpleAuthHandler struct {
	config    *SimpleAuthConfig
	userFile  string
}

type SimpleLoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type SimpleLoginResponse struct {
	Token string      `json:"token"`
	User  interface{} `json:"user"`
}

type SimpleUser struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

func NewSimpleAuthHandler(cfg *SimpleAuthConfig) *SimpleAuthHandler {
	if err := os.MkdirAll(cfg.DataDir, 0755); err != nil {
		panic(err)
	}
	
	userFile := filepath.Join(cfg.DataDir, "users.txt")
	
	// Create default admin user if users.txt doesn't exist
	if _, err := os.Stat(userFile); os.IsNotExist(err) {
		if err := createDefaultUser(userFile, "admin", "secret", "admin"); err != nil {
			panic(err)
		}
	}
	
	return &SimpleAuthHandler{
		config:   cfg,
		userFile: userFile,
	}
}

func (h *SimpleAuthHandler) Login(c *gin.Context) {
	var req SimpleLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if user exists (simple username check)
	userExists, err := h.checkUserExists(req.Username)
	if err != nil || !userExists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	// Generate simple token (just username for now)
	token := h.generateToken(req.Username)

	responseUser := SimpleUser{
		ID:       req.Username,
		Username: req.Username,
		Role:     "admin", // Simple role system
	}

	c.JSON(http.StatusOK, SimpleLoginResponse{
		Token: token,
		User:  responseUser,
	})
}

func (h *SimpleAuthHandler) Refresh(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authorization header is required"})
		return
	}

	tokenString := authHeader
	if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		tokenString = authHeader[7:]
	}

	// Simple token validation - just extract username
	username := h.validateToken(tokenString)
	if username == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}

	// Generate new token
	newToken := h.generateToken(username)

	c.JSON(http.StatusOK, gin.H{
		"token": newToken,
	})
}

func (h *SimpleAuthHandler) Me(c *gin.Context) {
	username, exists := c.Get("username")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not found"})
		return
	}

	c.JSON(http.StatusOK, SimpleUser{
		ID:       username.(string),
		Username: username.(string),
		Role:     "admin",
	})
}

func (h *SimpleAuthHandler) Logout(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "logged out successfully"})
}

func (h *SimpleAuthHandler) checkUserExists(username string) (bool, error) {
	file, err := os.Open(h.userFile)
	if err != nil {
		return false, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		
		// Format: username
		storedUsername := strings.Split(line, ":")[0]
		if storedUsername == username {
			return true, nil
		}
	}

	return false, scanner.Err()
}

func (h *SimpleAuthHandler) generateToken(username string) string {
	// Simple token generation - just return username
	// In production, use proper JWT
	return username
}

func (h *SimpleAuthHandler) validateToken(token string) string {
	// Simple token validation - just return the username
	// In production, use proper JWT validation
	return token
}

func createDefaultUser(userFile, username, password, role string) error {
	file, err := os.Create(userFile)
	if err != nil {
		return err
	}
	defer file.Close()

	// Write default user in simple format: username
	_, err = fmt.Fprintf(file, "%s\n", username)
	return err
}

// SimpleAuthMiddleware is a simplified authentication middleware
func SimpleAuthMiddleware(adminToken string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "authorization header is required"})
			c.Abort()
			return
		}

		tokenString := authHeader
		if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
			tokenString = authHeader[7:]
		}

		// Simple validation - just check if token is not empty
		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}

		// Set user info in context
		c.Set("userId", tokenString)
		c.Set("username", tokenString)
		c.Set("role", "admin")

		c.Next()
	}
}

// SimpleRequireRole is a simple role checker
func SimpleRequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get("role")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
			c.Abort()
			return
		}

		if userRole != role {
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
			c.Abort()
			return
		}

		c.Next()
	}
}
package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type User struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Password  string    `json:"password"` // hashed password
	Email     string    `json:"email"`
	Role      string    `json:"role"`      // admin, user, viewer
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	IsActive  bool      `json:"isActive"`
}

type UserStorage struct {
	filePath string
	users    map[string]*User
	mu       sync.RWMutex
}

func NewUserStorage(dataDir string) (*UserStorage, error) {
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}

	filePath := filepath.Join(dataDir, "users.json")
	us := &UserStorage{
		filePath: filePath,
		users:    make(map[string]*User),
	}

	if err := us.load(); err != nil {
		// If file doesn't exist, create default admin user
		if os.IsNotExist(err) {
			if err := us.createDefaultAdmin(); err != nil {
				return nil, fmt.Errorf("failed to create default admin: %w", err)
			}
		} else {
			return nil, fmt.Errorf("failed to load users: %w", err)
		}
	}

	return us, nil
}

func (us *UserStorage) load() error {
	us.mu.Lock()
	defer us.mu.Unlock()

	data, err := os.ReadFile(us.filePath)
	if err != nil {
		return err
	}

	if len(data) == 0 {
		return nil
	}

	return json.Unmarshal(data, &us.users)
}

func (us *UserStorage) save() error {
	us.mu.RLock()
	defer us.mu.RUnlock()

	data, err := json.MarshalIndent(us.users, "", "  ")
	if err != nil {
		return err
	}

	// Write to temporary file first
	tmpPath := us.filePath + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0600); err != nil {
		return err
	}

	// Atomic rename
	return os.Rename(tmpPath, us.filePath)
}

func (us *UserStorage) createDefaultAdmin() error {
	admin := &User{
		ID:        "admin-001",
		Username:  "admin",
		Password:  "$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi", // "secret" hashed
		Email:     "admin@example.com",
		Role:      "admin",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		IsActive:  true,
	}

	us.users[admin.ID] = admin
	return us.save()
}

func (us *UserStorage) GetByID(id string) (*User, error) {
	us.mu.RLock()
	defer us.mu.RUnlock()

	user, exists := us.users[id]
	if !exists {
		return nil, fmt.Errorf("user not found")
	}

	// Return a copy to avoid race conditions
	userCopy := *user
	return &userCopy, nil
}

func (us *UserStorage) GetByUsername(username string) (*User, error) {
	us.mu.RLock()
	defer us.mu.RUnlock()

	for _, user := range us.users {
		if user.Username == username && user.IsActive {
			userCopy := *user
			return &userCopy, nil
		}
	}

	return nil, fmt.Errorf("user not found")
}

func (us *UserStorage) List() ([]*User, error) {
	us.mu.RLock()
	defer us.mu.RUnlock()

	users := make([]*User, 0, len(us.users))
	for _, user := range us.users {
		if user.IsActive {
			userCopy := *user
			users = append(users, &userCopy)
		}
	}

	return users, nil
}

func (us *UserStorage) Create(user *User) error {
	us.mu.Lock()
	defer us.mu.Unlock()

	// Check if username already exists
	for _, u := range us.users {
		if u.Username == user.Username && u.IsActive {
			return fmt.Errorf("username already exists")
		}
	}

	user.ID = generateUserID()
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()
	user.IsActive = true

	us.users[user.ID] = user
	return us.save()
}

func (us *UserStorage) Update(user *User) error {
	us.mu.Lock()
	defer us.mu.Unlock()

	existing, exists := us.users[user.ID]
	if !exists {
		return fmt.Errorf("user not found")
	}

	// Check if username is being changed and already exists
	if existing.Username != user.Username {
		for _, u := range us.users {
			if u.ID != user.ID && u.Username == user.Username && u.IsActive {
				return fmt.Errorf("username already exists")
			}
		}
	}

	user.UpdatedAt = time.Now()
	us.users[user.ID] = user
	return us.save()
}

func (us *UserStorage) Delete(id string) error {
	us.mu.Lock()
	defer us.mu.Unlock()

	user, exists := us.users[id]
	if !exists {
		return fmt.Errorf("user not found")
	}

	// Soft delete
	user.IsActive = false
	user.UpdatedAt = time.Now()
	return us.save()
}

func (us *UserStorage) ChangePassword(id, newPassword string) error {
	us.mu.Lock()
	defer us.mu.Unlock()

	user, exists := us.users[id]
	if !exists {
		return fmt.Errorf("user not found")
	}

	user.Password = newPassword
	user.UpdatedAt = time.Now()
	return us.save()
}

func generateUserID() string {
	return fmt.Sprintf("user-%d", time.Now().UnixNano())
}
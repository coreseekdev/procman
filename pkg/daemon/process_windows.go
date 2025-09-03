//go:build windows

package daemon

import (
	"syscall"
)

// createProcessAttributes creates platform-specific process attributes for Windows
// Windows doesn't need special attributes for daemon-like behavior
func createProcessAttributes() *syscall.SysProcAttr {
	// Windows doesn't use Setsid, return nil or default attributes
	return nil
}
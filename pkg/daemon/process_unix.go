//go:build !windows

package daemon

import (
	"syscall"
)

// createProcessAttributes creates platform-specific process attributes for Unix
func createProcessAttributes() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{
		Setsid: true,
	}
}
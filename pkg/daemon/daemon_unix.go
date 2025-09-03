//go:build !windows

package daemon

import (
	"syscall"
)

// dup2 is a Unix implementation of dup2
func dup2(oldfd, newfd uintptr) error {
	return syscall.Dup2(int(oldfd), int(newfd))
}
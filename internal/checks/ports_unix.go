//go:build !windows

package checks

import "syscall"

func setExclusivePortProbe(fd uintptr) error {
	// Go enables address reuse for listeners. On BSD systems that can permit a
	// wildcard bind even while another listener owns a specific interface.
	return syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 0)
}

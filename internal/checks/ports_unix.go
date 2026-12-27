//go:build !windows

package checks

import (
	"errors"
	"syscall"
)

func setExclusivePortProbe(fd uintptr) error {
	// Go enables address reuse for listeners. On BSD systems that can permit a
	// wildcard bind even while another listener owns a specific interface.
	return syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 0)
}

func portAddressInUse(err error) bool { return errors.Is(err, syscall.EADDRINUSE) }

func portAddressUnavailable(err error) bool {
	return errors.Is(err, syscall.EAFNOSUPPORT) || errors.Is(err, syscall.EADDRNOTAVAIL)
}

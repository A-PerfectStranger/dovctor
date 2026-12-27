package checks

import (
	"errors"
	"syscall"

	"golang.org/x/sys/windows"
)

func setExclusivePortProbe(fd uintptr) error {
	// Winsock defines SO_EXCLUSIVEADDRUSE as the bitwise complement of
	// SO_REUSEADDR. Exclusive binding catches wildcard/interface conflicts.
	const soExclusiveAddrUse = ^syscall.SO_REUSEADDR
	return syscall.SetsockoptInt(syscall.Handle(fd), syscall.SOL_SOCKET, soExclusiveAddrUse, 1)
}

// Winsock errors are distinct from Go's POSIX-compatible syscall errno values.
func portAddressInUse(err error) bool { return errors.Is(err, windows.WSAEADDRINUSE) }

func portAddressUnavailable(err error) bool {
	return errors.Is(err, windows.WSAEAFNOSUPPORT) || errors.Is(err, windows.WSAEADDRNOTAVAIL)
}

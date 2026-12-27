package checks

import "syscall"

func setExclusivePortProbe(fd uintptr) error {
	// Winsock defines SO_EXCLUSIVEADDRUSE as the bitwise complement of
	// SO_REUSEADDR. Exclusive binding catches wildcard/interface conflicts.
	const soExclusiveAddrUse = ^syscall.SO_REUSEADDR
	return syscall.SetsockoptInt(syscall.Handle(fd), syscall.SOL_SOCKET, soExclusiveAddrUse, 1)
}

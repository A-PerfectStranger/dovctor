package checks

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"syscall"

	"github.com/A-PerfectStranger/dovctor/internal/model"
)

func Ports(ports []int) []model.Result {
	results := []model.Result{}
	seen := map[int]bool{}
	for _, port := range ports {
		if seen[port] {
			continue
		}
		seen[port] = true
		r := model.Result{ID: fmt.Sprintf("port.%d", port), Category: "PROJECT", Name: fmt.Sprintf("Port %d", port), Status: model.Pass, Detail: "Available (TCP)"}
		for _, network := range []string{"tcp4", "tcp6"} {
			address := net.JoinHostPort("0.0.0.0", strconv.Itoa(port))
			if network == "tcp6" {
				address = net.JoinHostPort("::", strconv.Itoa(port))
			}
			probe := net.ListenConfig{Control: exclusivePortProbe}
			listener, err := probe.Listen(context.Background(), network, address)
			if err == nil {
				_ = listener.Close()
				continue
			}
			if errors.Is(err, syscall.EAFNOSUPPORT) || errors.Is(err, syscall.EADDRNOTAVAIL) {
				continue
			}
			r.Status = model.Warn
			if errors.Is(err, syscall.EADDRINUSE) {
				r.Detail = "Already in use (TCP)"
				r.Suggestion = "Stop the process using this port or choose a different application port."
				break
			}
			r.Detail = "Cannot check availability: " + err.Error()
		}
		results = append(results, r)
	}
	return results
}

func exclusivePortProbe(_, _ string, connection syscall.RawConn) error {
	var socketErr error
	if err := connection.Control(func(fd uintptr) { socketErr = setExclusivePortProbe(fd) }); err != nil {
		return err
	}
	return socketErr
}

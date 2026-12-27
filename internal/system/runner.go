package system

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type Runner interface {
	LookPath(string) (string, error)
	Run(context.Context, string, []string, string) (string, error)
}

type Executor struct{ Timeout time.Duration }

func (e Executor) LookPath(name string) (string, error) { return exec.LookPath(name) }

type boundedOutput struct{ data []byte }

func (b *boundedOutput) Write(p []byte) (int, error) {
	n := len(p)
	if remain := 65536 - len(b.data); remain > 0 {
		if len(p) > remain {
			p = p[:remain]
		}
		b.data = append(b.data, p...)
	}
	return n, nil
}

func (e Executor) Run(ctx context.Context, name string, args []string, directory string) (string, error) {
	timeout := e.Timeout
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	command := exec.CommandContext(ctx, name, args...)
	command.WaitDelay = 250 * time.Millisecond
	command.Dir = directory
	// Read-only diagnostics must not trigger Go's automatic toolchain downloads.
	if base := strings.ToLower(filepath.Base(name)); base == "go" || base == "go.exe" {
		command.Env = append(os.Environ(), "GOTOOLCHAIN=local")
	}
	var output boundedOutput
	command.Stdout, command.Stderr = &output, &output
	err := command.Run()
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	return strings.TrimSpace(string(output.data)), err
}

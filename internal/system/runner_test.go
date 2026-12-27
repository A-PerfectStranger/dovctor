package system

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

func TestHelperProcess(t *testing.T) {
	if os.Getenv("DOVCTOR_HELPER_PROCESS") != "1" {
		return
	}
	if os.Args[len(os.Args)-1] == "wait" {
		time.Sleep(10 * time.Second)
		os.Exit(0)
	}
	os.Stdout.WriteString(strings.Repeat("x", 100000))
	os.Exit(0)
}

func TestCommandOutputAndTimeout(t *testing.T) {
	t.Setenv("DOVCTOR_HELPER_PROCESS", "1")
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	runner := Executor{Timeout: 3 * time.Second}
	output, err := runner.Run(context.Background(), executable, []string{"-test.run=^TestHelperProcess$", "--", "output"}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if len(output) != 65536 {
		t.Fatalf("output cap: %d", len(output))
	}
	runner.Timeout = 50 * time.Millisecond
	_, err = runner.Run(context.Background(), executable, []string{"-test.run=^TestHelperProcess$", "--", "wait"}, t.TempDir())
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline, got %v", err)
	}
}

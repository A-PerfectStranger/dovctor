package cmd

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/A-PerfectStranger/dovctor/internal/model"
)

func fixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, data := range map[string]string{".dovctor.yaml": "tools: []\nproject:\n  ports: []\n", ".env.example": "TOKEN=\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestConfirmationCancellation(t *testing.T) {
	input, output := io.Pipe()
	defer input.Close()
	defer output.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { _, err := readAnswer(ctx, bufio.NewReader(input)); done <- err }()
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected cancellation, got %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("confirmation ignored cancellation")
	}
}

func execute(t *testing.T, input string, args ...string) (string, error) {
	t.Helper()
	root := NewRootCommand("test")
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetIn(strings.NewReader(input))
	root.SetArgs(args)
	err := root.Execute()
	return out.String(), err
}

func TestScanJSONAndThreshold(t *testing.T) {
	dir := fixture(t)
	output, err := execute(t, "", "scan", dir, "--json", "--fail-on", "error")
	var threshold thresholdError
	if !errors.As(err, &threshold) {
		t.Fatalf("expected threshold error, got %v\n%s", err, output)
	}
	var report model.Report
	if err := json.Unmarshal([]byte(output), &report); err != nil {
		t.Fatalf("JSON polluted: %v\n%s", err, output)
	}
	if report.Summary.Failed != 1 || report.Directory != dir {
		t.Fatalf("unexpected scan: %+v", report)
	}
	if _, err := os.Stat(filepath.Join(dir, ".env")); !os.IsNotExist(err) {
		t.Fatal("scan changed the project")
	}
}

func TestFixConfirmationAndDryRun(t *testing.T) {
	for _, tc := range []struct {
		name, input string
		flags       []string
		wantFile    bool
	}{
		{"decline", "n\n", nil, false}, {"EOF", "", nil, false}, {"confirm", "y\n", nil, true}, {"dry run", "", []string{"--dry-run"}, false}, {"explicit yes", "", []string{"--yes"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := fixture(t)
			args := append([]string{"fix", dir}, tc.flags...)
			output, err := execute(t, tc.input, args...)
			if err != nil {
				t.Fatalf("fix: %v\n%s", err, output)
			}
			_, err = os.Stat(filepath.Join(dir, ".env"))
			if (err == nil) != tc.wantFile {
				t.Fatalf("file present=%v want=%v\n%s", err == nil, tc.wantFile, output)
			}
		})
	}
}

func TestReportFileAndInvalidFlags(t *testing.T) {
	dir := fixture(t)
	path := filepath.Join(dir, "report.json")
	output, err := execute(t, "", "scan", dir, "--format", "json", "--output", path)
	if err != nil {
		t.Fatalf("report: %v\n%s", err, output)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !json.Valid(data) {
		t.Fatalf("invalid report: %s", data)
	}
	for _, flags := range [][]string{{"--format", "xml"}, {"--fail-on", "maybe"}} {
		if _, err := execute(t, "", append([]string{"scan", dir}, flags...)...); err == nil {
			t.Fatalf("accepted invalid flags: %v", flags)
		}
	}
}

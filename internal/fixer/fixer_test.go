package fixer

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/A-PerfectStranger/dovctor/internal/model"
)

func TestCopyEnvPreservesExistingFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env.example"), []byte("TOKEN=\n"), 0644); err != nil {
		t.Fatal(err)
	}
	fix := model.Fix{Kind: "copy_env", Source: ".env.example", Target: ".env"}
	if err := Apply(context.Background(), dir, fix, io.Discard); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, ".env"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "TOKEN=\n" {
		t.Fatalf("incorrect content: %q", data)
	}
	if runtime.GOOS != "windows" {
		info, _ := os.Stat(filepath.Join(dir, ".env"))
		if info.Mode().Perm() != 0600 {
			t.Fatalf("permissions: %v", info.Mode())
		}
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("TOKEN=private\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Apply(context.Background(), dir, fix, io.Discard); err == nil {
		t.Fatal("overwrote existing environment")
	}
	data, _ = os.ReadFile(filepath.Join(dir, ".env"))
	if string(data) != "TOKEN=private\n" {
		t.Fatal("existing environment changed")
	}
}

func TestCopyEnvRejectsEscapeAndSymlink(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env.example"), []byte("TOKEN=\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, fix := range []model.Fix{{Kind: "copy_env", Source: ".env.example", Target: "../escape"}, {Kind: "copy_env", Source: "../escape", Target: ".env"}} {
		if err := Apply(context.Background(), dir, fix, io.Discard); err == nil {
			t.Fatal("path escape allowed")
		}
	}
	if err := os.Symlink(outside, filepath.Join(dir, "link")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := Apply(context.Background(), dir, model.Fix{Kind: "copy_env", Source: ".env.example", Target: "link/.env"}, io.Discard); err == nil {
		t.Fatal("symlink escape allowed")
	}
	if _, err := os.Stat(filepath.Join(outside, ".env")); !os.IsNotExist(err) {
		t.Fatal("file created outside project")
	}
}

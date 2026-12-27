package fixer

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/A-PerfectStranger/dovctor/internal/model"
)

func Apply(ctx context.Context, directory string, fix model.Fix, output io.Writer) error {
	switch fix.Kind {
	case "copy_env":
		return copyEnv(directory, fix.Source, fix.Target)
	case "command":
		if fix.Command == "" {
			return fmt.Errorf("empty fix command")
		}
		ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
		defer cancel()
		command := exec.CommandContext(ctx, fix.Command, fix.Args...)
		command.WaitDelay = time.Second
		command.Dir = directory
		command.Stdout, command.Stderr = output, output
		if base := strings.ToLower(filepath.Base(fix.Command)); base == "go" || base == "go.exe" {
			command.Env = append(os.Environ(), "GOTOOLCHAIN=local")
		}
		if err := command.Run(); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return err
		}
		return nil
	default:
		return fmt.Errorf("unsupported fix kind %q", fix.Kind)
	}
}

func copyEnv(directory, source, target string) error {
	if !filepath.IsLocal(source) || !filepath.IsLocal(target) {
		return fmt.Errorf("environment paths must stay inside the project")
	}
	// os.Root prevents symlinks from redirecting reads or writes outside the project.
	root, err := os.OpenRoot(directory)
	if err != nil {
		return err
	}
	defer root.Close()
	in, err := root.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	info, err := in.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() > 1<<20 {
		return fmt.Errorf("environment template must be a regular file no larger than 1 MiB")
	}
	out, err := root.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	n, copyErr := io.Copy(out, io.LimitReader(in, (1<<20)+1))
	if copyErr == nil && n > 1<<20 {
		copyErr = fmt.Errorf("environment template exceeds 1 MiB")
	}
	closeErr := out.Close()
	if copyErr != nil || closeErr != nil {
		_ = root.Remove(target)
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	}
	return nil
}

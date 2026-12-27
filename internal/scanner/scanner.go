package scanner

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/A-PerfectStranger/dovctor/internal/checks"
	"github.com/A-PerfectStranger/dovctor/internal/config"
	"github.com/A-PerfectStranger/dovctor/internal/model"
	"github.com/A-PerfectStranger/dovctor/internal/system"
)

func Scan(ctx context.Context, directory, version string, cfg config.Config, runner system.Runner) (model.Report, error) {
	r := model.Report{Version: version, ScannedAt: time.Now().UTC()}
	if err := cfg.Validate(); err != nil {
		return r, err
	}
	directory, err := filepath.Abs(directory)
	if err != nil {
		return r, err
	}
	info, err := os.Stat(directory)
	if err != nil {
		return r, err
	}
	if !info.IsDir() {
		return r, fmt.Errorf("scan path is not a directory: %s", directory)
	}
	r.Directory = directory
	if runner == nil {
		runner = system.Executor{Timeout: cfg.Duration()}
	}
	systemCtx, cancel := context.WithTimeout(ctx, cfg.Duration())
	r.Results = system.Inspect(systemCtx)
	cancel()
	r.Results = append(r.Results, checks.Tools(ctx, cfg.Tools, runner, directory)...)
	r.Projects = checks.Projects(directory)
	if len(r.Projects) == 0 {
		r.Results = append(r.Results, model.Result{ID: "project", Category: "PROJECT", Name: "Project type", Status: model.Skip, Detail: "No Python, Node.js, or Go project detected"})
	}
	for _, project := range r.Projects {
		if ctx.Err() != nil {
			return r, ctx.Err()
		}
		r.Results = append(r.Results, model.Result{ID: "project." + project, Category: "PROJECT", Name: project + " project", Status: model.Pass, Detail: "Detected"})
		switch project {
		case "Node.js":
			r.Results = append(r.Results, checks.Node(directory))
		case "Python":
			r.Results = append(r.Results, checks.Python(ctx, directory, runner))
		case "Go":
			r.Results = append(r.Results, checks.Go(ctx, directory, runner))
		}
	}
	if ctx.Err() != nil {
		return r, ctx.Err()
	}
	r.Results = append(r.Results, checks.Environment(directory, cfg.Project.EnvFiles)...)
	r.Results = append(r.Results, checks.Ports(cfg.Project.Ports)...)
	r.Summarize()
	return r, nil
}

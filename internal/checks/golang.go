package checks

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/A-PerfectStranger/dovctor/internal/model"
	"github.com/A-PerfectStranger/dovctor/internal/system"
	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"
)

func Go(ctx context.Context, directory string, runner system.Runner) model.Result {
	r := model.Result{ID: "dependencies.go", Category: "PROJECT", Name: "Go dependencies", Status: model.Pass, Detail: "Dependencies cached"}
	data, err := os.ReadFile(filepath.Join(directory, "go.mod"))
	var file *modfile.File
	if err == nil {
		file, err = modfile.Parse("go.mod", data, nil)
	}
	if err != nil {
		r.Status, r.Detail = model.Fail, "Cannot read go.mod: "+err.Error()
		return r
	}
	if len(file.Require) == 0 {
		r.Detail = "No dependencies declared"
		return r
	}
	if fi, err := os.Stat(filepath.Join(directory, "vendor")); err == nil && fi.IsDir() {
		r.Status, r.Detail = model.Skip, "Vendor directory present; dependency integrity not checked"
		return r
	}
	goPath, err := runner.LookPath("go")
	if err != nil {
		r.Status, r.Detail = model.Warn, "Install Go to inspect the module cache"
		return r
	}
	cache, err := runner.Run(ctx, goPath, []string{"env", "GOMODCACHE"}, directory)
	cache = strings.TrimSpace(cache)
	if err != nil || !filepath.IsAbs(strings.TrimSpace(cache)) {
		r.Status, r.Detail = model.Warn, "Cannot determine the Go module cache"
		return r
	}
	missing := []string{}
	downloadable := false
	for _, req := range file.Require {
		dependency := req.Mod
		local := ""
		for _, replace := range file.Replace {
			if replace.Old.Path == dependency.Path && (replace.Old.Version == "" || replace.Old.Version == dependency.Version) {
				dependency = replace.New
				if dependency.Version == "" {
					local = dependency.Path
				}
				break
			}
		}
		if local != "" {
			if !filepath.IsAbs(local) {
				local = filepath.Join(directory, local)
			}
			if !exists(filepath.Join(local, "go.mod")) {
				missing = append(missing, req.Mod.Path+" (local replacement)")
			}
			continue
		}
		path, e1 := module.EscapePath(dependency.Path)
		version, e2 := module.EscapeVersion(dependency.Version)
		if e1 != nil || e2 != nil {
			r.Status, r.Detail = model.Fail, "Invalid module requirement in go.mod"
			return r
		}
		if !exists(filepath.Join(cache, path+"@"+version, "go.mod")) {
			missing = append(missing, dependency.Path)
			downloadable = true
		}
	}
	if len(missing) > 0 {
		r.Status, r.Detail = model.Fail, fmt.Sprintf("%d missing from cache: %s", len(missing), abbreviate(missing))
		r.Suggestion = "Run go mod download; verify any local replacement paths."
		if downloadable {
			r.Fix = &model.Fix{Kind: "command", Description: "go mod download (downloads modules into the Go cache)", Command: "go", Args: []string{"mod", "download"}}
		}
	}
	return r
}

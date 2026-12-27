package checks

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/A-PerfectStranger/dovctor/internal/model"
)

func exists(path string) bool { _, err := os.Stat(path); return err == nil }

func Projects(directory string) []string {
	projects := []string{}
	if exists(filepath.Join(directory, "package.json")) {
		projects = append(projects, "Node.js")
	}
	for _, name := range []string{"pyproject.toml", "requirements.txt", "Pipfile", "setup.py", "setup.cfg"} {
		if exists(filepath.Join(directory, name)) {
			projects = append(projects, "Python")
			break
		}
	}
	if exists(filepath.Join(directory, "go.mod")) {
		projects = append(projects, "Go")
	}
	return projects
}

func Environment(directory string, configured []string) []model.Result {
	files := append([]string{}, configured...)
	for _, suffix := range []string{".example", ".sample", ".template", ".dist"} {
		if exists(filepath.Join(directory, ".env"+suffix)) {
			files = append(files, ".env")
			break
		}
	}
	seen := map[string]bool{}
	results := []model.Result{}
	for _, name := range files {
		name = filepath.Clean(name)
		if seen[name] {
			continue
		}
		seen[name] = true
		r := model.Result{ID: "env." + name, Category: "PROJECT", Name: name, Status: model.Pass, Detail: "Configuration present"}
		info, err := os.Stat(filepath.Join(directory, name))
		switch {
		case os.IsNotExist(err):
			r.Status, r.Detail = model.Fail, "Missing "+name
			r.Suggestion = "Create " + name + " with the configuration your project needs."
			for _, suffix := range []string{".example", ".sample", ".template", ".dist"} {
				source := name + suffix
				if fi, err := os.Stat(filepath.Join(directory, source)); err == nil && fi.Mode().IsRegular() {
					r.Fix = &model.Fix{Kind: "copy_env", Description: fmt.Sprintf("Copy %s to %s (fill in your own values afterward)", source, name), Source: source, Target: name}
					r.Suggestion = "Run doc fix to create it from " + source + "; then fill in your values."
					break
				}
			}
		case err != nil:
			r.Status, r.Detail = model.Warn, "Cannot inspect configuration: "+err.Error()
		case !info.Mode().IsRegular():
			r.Status, r.Detail = model.Fail, "Expected a regular configuration file"
		}
		results = append(results, r)
	}
	if len(results) == 0 {
		results = append(results, model.Result{ID: "env", Category: "PROJECT", Name: "Environment", Status: model.Skip, Detail: "No environment template or required env_files configured"})
	}
	return results
}

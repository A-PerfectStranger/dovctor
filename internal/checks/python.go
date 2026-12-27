package checks

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/A-PerfectStranger/dovctor/internal/model"
	"github.com/A-PerfectStranger/dovctor/internal/system"
	"github.com/pelletier/go-toml/v2"
)

// Isolated mode prevents project files and PYTHONPATH from shadowing diagnostic imports.
const pythonDependencyScript = `import json, sys, importlib.metadata
try:
 from packaging.requirements import Requirement
except ImportError:
 try:
  from pip._vendor.packaging.requirements import Requirement
 except ImportError:
  print(json.dumps({"error": "Install pip or packaging in the virtual environment to inspect requirements"}))
  sys.exit(0)
missing, unsupported = [], []
for text in json.loads(sys.argv[1]):
 try:
  req = Requirement(text)
  if req.marker and not req.marker.evaluate():
   continue
  try:
   version = importlib.metadata.version(req.name)
   if req.specifier and not req.specifier.contains(version, prereleases=True):
    missing.append(str(req) + " (installed " + version + ")")
   elif req.url or req.extras:
    unsupported.append(text)
  except importlib.metadata.PackageNotFoundError:
   missing.append(str(req))
 except Exception:
  unsupported.append(text)
print(json.dumps({"missing": missing, "unsupported": unsupported}))
`

func Python(ctx context.Context, directory string, runner system.Runner) model.Result {
	r := model.Result{ID: "dependencies.python", Category: "PROJECT", Name: "Python dependencies", Status: model.Pass, Detail: "Dependencies installed"}
	requirements := []string{}
	hasRequirements := exists(filepath.Join(directory, "requirements.txt"))
	hasProject := exists(filepath.Join(directory, "pyproject.toml"))
	switch {
	case hasRequirements:
		data, err := os.ReadFile(filepath.Join(directory, "requirements.txt"))
		if err != nil {
			r.Status, r.Detail = model.Fail, "Cannot read requirements.txt: "+err.Error()
			return r
		}
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			if i := strings.Index(line, " #"); i >= 0 {
				line = strings.TrimSpace(line[:i])
			}
			requirements = append(requirements, line)
		}
	case hasProject:
		data, err := os.ReadFile(filepath.Join(directory, "pyproject.toml"))
		var manifest struct {
			Project *struct {
				Dependencies []string `toml:"dependencies"`
				Dynamic      []string `toml:"dynamic"`
			} `toml:"project"`
		}
		if err == nil {
			err = toml.Unmarshal(data, &manifest)
		}
		if err != nil {
			r.Status, r.Detail = model.Fail, "Cannot read pyproject.toml: "+err.Error()
			return r
		}
		if manifest.Project == nil {
			r.Status, r.Detail = model.Skip, "No PEP 621 dependencies; Poetry and build backend dependency declarations are not inspected"
			return r
		}
		for _, dynamic := range manifest.Project.Dynamic {
			if dynamic == "dependencies" {
				r.Status, r.Detail = model.Skip, "Dynamic Python dependencies cannot be inspected statically"
				return r
			}
		}
		requirements = manifest.Project.Dependencies
	default:
		r.Status, r.Detail = model.Skip, "Add requirements.txt or PEP 621 pyproject.toml dependencies to enable inspection"
		return r
	}
	if len(requirements) == 0 {
		r.Detail = "No dependencies declared"
		return r
	}
	python := ""
	venvs := []string{filepath.Join(directory, ".venv"), filepath.Join(directory, "venv")}
	if active := os.Getenv("VIRTUAL_ENV"); active != "" {
		venvs = append(venvs, active)
	}
	for _, venv := range venvs {
		candidate := filepath.Join(venv, "bin", "python")
		if runtime.GOOS == "windows" {
			candidate = filepath.Join(venv, "Scripts", "python.exe")
		}
		if exists(candidate) {
			python = candidate
			break
		}
	}
	if python == "" {
		r.Status, r.Detail = model.Fail, "No project virtual environment found"
		r.Suggestion = "Create .venv with python -m venv .venv, then install your dependencies."
		for _, candidate := range []string{"python3", "python"} {
			if executable, err := runner.LookPath(candidate); err == nil {
				r.Fix = &model.Fix{Kind: "command", Description: candidate + " -m venv .venv (creates a local virtual environment; run doc fix again to install dependencies)", Command: executable, Args: []string{"-m", "venv", ".venv"}}
				break
			}
		}
		return r
	}
	encoded, _ := json.Marshal(requirements)
	output, err := runner.Run(ctx, python, []string{"-I", "-B", "-c", pythonDependencyScript, string(encoded)}, directory)
	if err != nil {
		r.Status, r.Detail = model.Warn, "Cannot inspect Python packages: "+err.Error()
		return r
	}
	var report struct {
		Missing     []string `json:"missing"`
		Unsupported []string `json:"unsupported"`
		Error       string   `json:"error"`
	}
	if err = json.Unmarshal([]byte(output), &report); err != nil {
		r.Status, r.Detail = model.Warn, "Python returned an invalid dependency report"
		return r
	}
	if report.Error != "" {
		r.Status, r.Detail = model.Warn, report.Error
		return r
	}
	if len(report.Unsupported) > 0 {
		r.Status, r.Detail = model.Warn, "Some requirements cannot be verified: "+abbreviate(report.Unsupported)
	}
	if len(report.Missing) > 0 {
		r.Status, r.Detail = model.Fail, fmt.Sprintf("%d missing or incompatible: %s", len(report.Missing), abbreviate(report.Missing))
		args := []string{"-m", "pip", "install", "-e", "."}
		if hasRequirements {
			args = []string{"-m", "pip", "install", "-r", "requirements.txt"}
		}
		r.Suggestion = "Install dependencies into the project virtual environment."
		r.Fix = &model.Fix{Kind: "command", Description: "Install Python dependencies in the project virtual environment (may execute package build scripts)", Command: python, Args: args}
	}
	return r
}

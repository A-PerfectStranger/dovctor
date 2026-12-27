package checks

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/A-PerfectStranger/dovctor/internal/model"
)

var packageName = regexp.MustCompile(`^(?:@[a-zA-Z0-9_.-]+/)?[a-zA-Z0-9_.-]+$`)

func Node(directory string) model.Result {
	r := model.Result{ID: "dependencies.node", Category: "PROJECT", Name: "Node.js dependencies", Status: model.Pass, Detail: "Dependencies installed"}
	var pkg *struct {
		Dependencies    map[string]json.RawMessage `json:"dependencies"`
		DevDependencies map[string]json.RawMessage `json:"devDependencies"`
	}
	data, err := os.ReadFile(filepath.Join(directory, "package.json"))
	if err == nil {
		err = json.Unmarshal(data, &pkg)
	}
	if err == nil && pkg == nil {
		err = fmt.Errorf("manifest must be a JSON object")
	}
	if err != nil {
		r.Status, r.Detail = model.Fail, "Cannot read package.json: "+err.Error()
		return r
	}
	if len(pkg.Dependencies)+len(pkg.DevDependencies) == 0 {
		r.Detail = "No dependencies declared"
		return r
	}
	if exists(filepath.Join(directory, ".pnp.cjs")) || exists(filepath.Join(directory, ".pnp.js")) {
		r.Status, r.Detail = model.Skip, "Yarn PnP layout; run yarn install --immutable to verify dependencies"
		return r
	}
	names := map[string]bool{}
	for name := range pkg.Dependencies {
		names[name] = true
	}
	for name := range pkg.DevDependencies {
		names[name] = true
	}
	missing := []string{}
	for name := range names {
		if !packageName.MatchString(name) || name == "." || name == ".." || strings.HasSuffix(name, "/.") || strings.HasSuffix(name, "/..") {
			r.Status, r.Detail = model.Fail, "Invalid dependency name in package.json"
			return r
		}
		path := filepath.Join(directory, "node_modules", filepath.FromSlash(name), "package.json")
		if !exists(path) {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		r.Status, r.Detail = model.Fail, fmt.Sprintf("%d missing: %s", len(missing), abbreviate(missing))
		command, args := "npm", []string{"install"}
		switch {
		case exists(filepath.Join(directory, "pnpm-lock.yaml")):
			command, args = "pnpm", []string{"install", "--frozen-lockfile"}
		case exists(filepath.Join(directory, "yarn.lock")):
			command, args = "yarn", []string{"install"}
		case exists(filepath.Join(directory, "package-lock.json")):
			args = []string{"ci"}
		}
		r.Suggestion = "Run " + command + " " + strings.Join(args, " ") + " in the project directory."
		r.Fix = &model.Fix{Kind: "command", Description: command + " " + strings.Join(args, " ") + " (may execute project lifecycle scripts)", Command: command, Args: args}
	}
	return r
}

func abbreviate(items []string) string {
	if len(items) > 5 {
		return strings.Join(items[:5], ", ") + fmt.Sprintf(" (+%d more)", len(items)-5)
	}
	return strings.Join(items, ", ")
}

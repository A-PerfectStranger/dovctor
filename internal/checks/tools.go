package checks

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/A-PerfectStranger/dovctor/internal/config"
	"github.com/A-PerfectStranger/dovctor/internal/model"
	"github.com/A-PerfectStranger/dovctor/internal/system"
)

var versionPattern = regexp.MustCompile(`[vV]?(\d+\.\d+(?:\.\d+)?(?:[-+][0-9A-Za-z.-]+)?)`)

func Tools(ctx context.Context, tools []config.Tool, runner system.Runner, directory string) []model.Result {
	results := make([]model.Result, 0, len(tools))
	for i, tool := range tools {
		if ctx.Err() != nil {
			break
		}
		r := model.Result{ID: fmt.Sprintf("tool.%d", i), Category: "DEVELOPMENT TOOLS", Name: tool.Name, Status: model.Fail, Detail: "Not installed", Suggestion: "Install " + tool.Name + " and ensure it is on PATH."}
		if !tool.Required {
			r.Status = model.Warn
		}
		var executable string
		for _, candidate := range append([]string{tool.Command}, tool.Alternatives...) {
			if path, err := runner.LookPath(candidate); err == nil {
				executable = path
				break
			}
		}
		if executable != "" {
			r.Status, r.Detail, r.Suggestion = model.Pass, "Installed", ""
			if len(tool.VersionArgs) > 0 {
				output, err := runner.Run(ctx, executable, tool.VersionArgs, directory)
				if err != nil {
					r.Status, r.Detail = model.Warn, "Installed; version check failed ("+err.Error()+")"
				} else if match := versionPattern.FindStringSubmatch(output); len(match) > 1 {
					r.Detail = match[1]
				} else {
					r.Status, r.Detail = model.Warn, "Installed; version not recognized"
					r.Suggestion = strings.TrimSpace(tool.Command+" "+strings.Join(tool.VersionArgs, " ")) + " did not return a recognizable version."
				}
			}
		}
		results = append(results, r)
	}
	return results
}

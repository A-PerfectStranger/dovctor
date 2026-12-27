package reporter

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"unicode"

	"github.com/A-PerfectStranger/dovctor/internal/model"
	"github.com/charmbracelet/lipgloss"
)

// Clean prevents command output and project filenames from injecting terminal controls.
func Clean(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == 0x2028 || r == 0x2029 {
			return ' '
		}
		return r
	}, s)
}

func JSON(w io.Writer, r model.Report) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(r)
}

func Text(w io.Writer, r model.Report, color bool) error {
	style := func(text, colorValue string, bold bool) string {
		text = Clean(text)
		if !color {
			return text
		}
		return lipgloss.NewStyle().Foreground(lipgloss.Color(colorValue)).Bold(bold).Render(text)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "\n %s %s\n", style("Dovctor", "#E2E8F0", true), style("v"+r.Version, "#94A3B8", false))
	fmt.Fprintf(&b, " %s\n", style(r.Directory, "#94A3B8", false))
	category := ""
	for _, result := range r.Results {
		if result.Category != category {
			category = result.Category
			fmt.Fprintf(&b, "\n %s\n", style(category, "#94A3B8", true))
		}
		symbol, colorValue := "✓", "#22C55E"
		switch result.Status {
		case model.Warn:
			symbol, colorValue = "⚠", "#F59E0B"
		case model.Fail:
			symbol, colorValue = "✗", "#F87171"
		case model.Skip:
			symbol, colorValue = "–", "#94A3B8"
		}
		name := Clean(result.Name)
		padding := max(1, 24-lipgloss.Width(name))
		fmt.Fprintf(&b, " %s %s%s%s\n", style(symbol, colorValue, true), style(name, "#E2E8F0", false), strings.Repeat(" ", padding), style(result.Detail, colorValue, false))
		if result.Suggestion != "" {
			fmt.Fprintf(&b, "   %s\n", style("↳ "+result.Suggestion, "#94A3B8", false))
		}
	}
	colorValue := "#22C55E"
	if r.HealthScore < 80 {
		colorValue = "#F59E0B"
	}
	if r.HealthScore < 50 {
		colorValue = "#F87171"
	}
	fmt.Fprintf(&b, "\n %s  %s\n", style(fmt.Sprintf("Health score: %d%%", r.HealthScore), colorValue, true), style(fmt.Sprintf("%d passed · %d warnings · %d failed · %d skipped", r.Summary.Passed, r.Summary.Warnings, r.Summary.Failed, r.Summary.Skipped), "#94A3B8", false))
	fixes := 0
	for _, result := range r.Results {
		if result.Fix != nil {
			fixes++
		}
	}
	if fixes > 0 {
		fmt.Fprintf(&b, " %s\n", style(fmt.Sprintf("%d fix(es) available · run doc fix to review", fixes), "#94A3B8", false))
	}
	b.WriteByte('\n')
	_, err := io.WriteString(w, b.String())
	return err
}

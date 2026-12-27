package cmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/A-PerfectStranger/dovctor/internal/reporter"
	"github.com/A-PerfectStranger/dovctor/internal/scanner"
	"github.com/spf13/cobra"
)

type thresholdError struct{}

func (thresholdError) Error() string { return "scan findings exceeded the requested threshold" }
func (thresholdError) ExitCode() int { return 2 }

func newScanCommand(o *options) *cobra.Command {
	var format, output, failOn string
	var jsonOutput bool
	command := &cobra.Command{Use: "scan [directory]", Short: "Diagnose tools and project health without changing files", Args: cobra.MaximumNArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		if jsonOutput {
			format = "json"
		}
		if format != "text" && format != "json" {
			return fmt.Errorf("format must be text or json")
		}
		if failOn != "never" && failOn != "error" && failOn != "warning" {
			return fmt.Errorf("fail-on must be never, error, or warning")
		}
		directory, cfg, err := o.load(args)
		if err != nil {
			return err
		}
		report, err := scanner.Scan(cmd.Context(), directory, o.version, cfg, nil)
		if err != nil {
			return err
		}
		write := func(w io.Writer) error {
			if format == "json" {
				return reporter.JSON(w, report)
			}
			return reporter.Text(w, report, output == "" && o.color(cmd))
		}
		if output != "" {
			if err = writeFile(output, write); err != nil {
				return err
			}
			fmt.Fprintln(cmd.ErrOrStderr(), "Report saved to", reporter.Clean(output))
		} else if err = write(cmd.OutOrStdout()); err != nil {
			return err
		}
		if failOn != "never" && (report.Summary.Failed > 0 || (failOn == "warning" && report.Summary.Warnings > 0)) {
			return thresholdError{}
		}
		return nil
	}}
	command.Flags().StringVar(&format, "format", "text", "Report format: text or json")
	command.Flags().BoolVar(&jsonOutput, "json", false, "Print a JSON report (alias for --format json)")
	command.Flags().StringVarP(&output, "output", "o", "", "Save the report to a file")
	command.Flags().StringVar(&failOn, "fail-on", "never", "Exit 2 on findings: never, error, or warning")
	return command
}

func writeFile(path string, write func(io.Writer) error) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".dovctor-report-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if err = write(file); err != nil {
		_ = file.Close()
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

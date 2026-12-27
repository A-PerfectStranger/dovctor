package cmd

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/A-PerfectStranger/dovctor/internal/fixer"
	"github.com/A-PerfectStranger/dovctor/internal/reporter"
	"github.com/A-PerfectStranger/dovctor/internal/scanner"
	"github.com/spf13/cobra"
)

func newFixCommand(o *options) *cobra.Command {
	var yes, dryRun bool
	command := &cobra.Command{Use: "fix [directory]", Short: "Review and confirm available fixes", Long: "Scan the project, explain each available fix, and ask before applying it.\nDependency installation may execute package or project scripts. Only fix projects you trust.", Args: cobra.MaximumNArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		directory, cfg, err := o.load(args)
		if err != nil {
			return err
		}
		report, err := scanner.Scan(cmd.Context(), directory, o.version, cfg, nil)
		if err != nil {
			return err
		}
		if err = reporter.Text(cmd.OutOrStdout(), report, o.color(cmd)); err != nil {
			return err
		}
		reader := bufio.NewReader(cmd.InOrStdin())
		available, applied, failed := 0, 0, 0
		for _, result := range report.Results {
			if result.Fix == nil {
				continue
			}
			available++
			fmt.Fprintln(cmd.OutOrStdout(), reporter.Clean(result.Fix.Description))
			if result.Fix.Kind == "command" {
				parts := append([]string{result.Fix.Command}, result.Fix.Args...)
				for i, part := range parts {
					parts[i] = fmt.Sprintf("%q", reporter.Clean(part))
				}
				fmt.Fprintln(cmd.OutOrStdout(), "Command:", strings.Join(parts, " "))
			}
			if dryRun {
				continue
			}
			if !yes {
				fmt.Fprint(cmd.OutOrStdout(), "Apply this fix? [y/N] ")
				answer, readErr := readAnswer(cmd.Context(), reader)
				if readErr != nil && !errors.Is(readErr, io.EOF) {
					return readErr
				}
				answer = strings.ToLower(strings.TrimSpace(answer))
				if answer != "y" && answer != "yes" {
					fmt.Fprintln(cmd.OutOrStdout(), "Skipped.")
					continue
				}
			}
			if cmd.Context().Err() != nil {
				return cmd.Context().Err()
			}
			if err = fixer.Apply(cmd.Context(), directory, *result.Fix, cmd.OutOrStdout()); err != nil {
				failed++
				fmt.Fprintln(cmd.ErrOrStderr(), "Fix failed:", reporter.Clean(err.Error()))
			} else {
				applied++
				fmt.Fprintln(cmd.OutOrStdout(), "Applied.")
			}
		}
		if available == 0 {
			fmt.Fprintln(cmd.OutOrStdout(), "No automatic fixes available. Follow any suggestions in the scan report.")
			return nil
		}
		if dryRun {
			fmt.Fprintln(cmd.OutOrStdout(), "Dry run complete. No fixes applied.")
			return nil
		}
		if applied > 0 {
			updated, err := scanner.Scan(cmd.Context(), directory, o.version, cfg, nil)
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), "\nUpdated scan:")
			if err = reporter.Text(cmd.OutOrStdout(), updated, o.color(cmd)); err != nil {
				return err
			}
		}
		fmt.Fprintf(cmd.OutOrStdout(), "%d fix(es) applied; %d failed.\n", applied, failed)
		if failed > 0 {
			return fmt.Errorf("%d fix(es) failed", failed)
		}
		return nil
	}}
	command.Flags().BoolVarP(&yes, "yes", "y", false, "Approve all proposed fixes (may execute project scripts)")
	command.Flags().BoolVar(&dryRun, "dry-run", false, "Show proposed fixes without applying them")
	return command
}

func readAnswer(ctx context.Context, reader *bufio.Reader) (string, error) {
	type response struct {
		text string
		err  error
	}
	ready := make(chan response, 1)
	go func() {
		answer, err := reader.ReadString('\n')
		ready <- response{answer, err}
	}()
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case answer := <-ready:
		return answer.text, answer.err
	}
}

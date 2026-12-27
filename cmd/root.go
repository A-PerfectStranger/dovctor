package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/A-PerfectStranger/dovctor/internal/config"
	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"
)

type options struct {
	directory, configPath string
	noColor               bool
	version               string
}

func NewRootCommand(version string) *cobra.Command {
	o := &options{version: version}
	root := &cobra.Command{Use: "doc", Short: "Dovctor diagnoses your development environment", Long: "Dovctor checks system information, development tools, project dependencies, configuration, and TCP ports.", Version: version, SilenceErrors: true, SilenceUsage: true, CompletionOptions: cobra.CompletionOptions{DisableDefaultCmd: true}}
	root.SetVersionTemplate("Dovctor v{{.Version}}\n")
	root.PersistentFlags().StringVarP(&o.directory, "dir", "C", ".", "Project directory to inspect")
	root.PersistentFlags().StringVar(&o.configPath, "config", "", "YAML configuration file (default: <dir>/.dovctor.yaml)")
	root.PersistentFlags().BoolVar(&o.noColor, "no-color", false, "Disable ANSI colors")
	root.AddCommand(newScanCommand(o), newFixCommand(o))
	return root
}

func (o *options) load(args []string) (string, config.Config, error) {
	directory := o.directory
	if len(args) > 0 {
		directory = args[0]
	}
	directory, err := filepath.Abs(directory)
	if err != nil {
		return "", config.Config{}, err
	}
	info, err := os.Stat(directory)
	if err != nil {
		return "", config.Config{}, err
	}
	if !info.IsDir() {
		return "", config.Config{}, fmt.Errorf("not a directory: %s", directory)
	}
	cfg, err := config.Load(directory, o.configPath)
	return directory, cfg, err
}

func (o *options) color(command *cobra.Command) bool {
	_, noColor := os.LookupEnv("NO_COLOR")
	if o.noColor || noColor || os.Getenv("TERM") == "dumb" {
		return false
	}
	file, ok := command.OutOrStdout().(*os.File)
	return ok && (isatty.IsTerminal(file.Fd()) || isatty.IsCygwinTerminal(file.Fd()))
}

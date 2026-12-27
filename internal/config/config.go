package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Tool struct {
	Name         string   `yaml:"name"`
	Command      string   `yaml:"command"`
	Alternatives []string `yaml:"alternatives,omitempty"`
	VersionArgs  []string `yaml:"version_args"`
	Required     bool     `yaml:"required"`
}

type Config struct {
	Timeout string `yaml:"timeout"`
	Tools   []Tool `yaml:"tools"`
	Project struct {
		EnvFiles []string `yaml:"env_files"`
		Ports    []int    `yaml:"ports"`
	} `yaml:"project"`
}

func Default() Config {
	c := Config{Timeout: "5s", Tools: []Tool{
		{Name: "Git", Command: "git", VersionArgs: []string{"--version"}, Required: true},
		{Name: "Python", Command: "python3", Alternatives: []string{"python"}, VersionArgs: []string{"--version"}, Required: true},
		{Name: "Docker", Command: "docker", VersionArgs: []string{"--version"}, Required: true},
		{Name: "Node.js", Command: "node", VersionArgs: []string{"--version"}, Required: true},
		{Name: "Go", Command: "go", VersionArgs: []string{"version"}, Required: true},
	}}
	c.Project.Ports = []int{3000}
	return c
}

// Load overlays the defaults. Explicit empty lists disable those checks.
func Load(directory, path string) (Config, error) {
	c := Default()
	explicit := path != ""
	if !explicit {
		for _, name := range []string{".dovctor.yaml", ".dovctor.yml"} {
			candidate := filepath.Join(directory, name)
			if _, err := os.Stat(candidate); err == nil {
				path = candidate
				break
			} else if !errors.Is(err, os.ErrNotExist) {
				return c, err
			}
		}
		if path == "" {
			return c, nil
		}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return c, fmt.Errorf("read configuration: %w", err)
	}
	d := yaml.NewDecoder(bytes.NewReader(data))
	d.KnownFields(true)
	if err := d.Decode(&c); err != nil && err != io.EOF {
		return c, fmt.Errorf("parse configuration: %w", err)
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		return c, fmt.Errorf("configuration must contain a single YAML document")
	}
	return c, c.Validate()
}

func (c Config) Validate() error {
	d, err := time.ParseDuration(c.Timeout)
	if err != nil || d <= 0 || d > time.Minute {
		return fmt.Errorf("timeout must be greater than 0 and at most 1m")
	}
	names := map[string]bool{}
	for _, tool := range c.Tools {
		if strings.TrimSpace(tool.Name) == "" || strings.TrimSpace(tool.Command) == "" {
			return fmt.Errorf("each tool needs a name and command")
		}
		if names[tool.Name] {
			return fmt.Errorf("duplicate tool name %q", tool.Name)
		}
		names[tool.Name] = true
	}
	for _, p := range c.Project.Ports {
		if p < 1 || p > 65535 {
			return fmt.Errorf("invalid TCP port %d", p)
		}
	}
	for _, p := range c.Project.EnvFiles {
		if p == "." || !filepath.IsLocal(p) {
			return fmt.Errorf("env_files paths must stay inside the project: %q", p)
		}
	}
	return nil
}

func (c Config) Duration() time.Duration { d, _ := time.ParseDuration(c.Timeout); return d }

package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	for _, tc := range []struct {
		name, yaml string
		wantErr    bool
	}{
		{"defaults", "", false},
		{"override", "timeout: 2s\ntools: []\nproject:\n  ports: []\n  env_files: [.env]\n", false},
		{"typo", "project:\n  prot: [3000]", true},
		{"invalid port", "project:\n  ports: [65536]", true},
		{"invalid timeout", "timeout: 0s", true},
		{"timeout bound", "timeout: 2m", true},
		{"escape", "project:\n  env_files: [../secret]", true},
		{"documents", "timeout: 1s\n---\ntimeout: 2s", true},
		{"duplicate name", "tools:\n  - {name: git, command: git}\n  - {name: git, command: other}", true},
		{"empty command", "tools:\n  - {name: Git}", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if tc.yaml != "" {
				if err := os.WriteFile(filepath.Join(dir, ".dovctor.yaml"), []byte(tc.yaml), 0600); err != nil {
					t.Fatal(err)
				}
			}
			cfg, err := Load(dir, "")
			if (err != nil) != tc.wantErr {
				t.Fatalf("error=%v wantErr=%v", err, tc.wantErr)
			}
			if tc.name == "override" && (len(cfg.Tools) != 0 || len(cfg.Project.Ports) != 0 || cfg.Timeout != "2s") {
				t.Fatalf("override not applied: %+v", cfg)
			}
			if tc.name == "defaults" && len(cfg.Tools) != 5 {
				t.Fatalf("defaults missing: %+v", cfg)
			}
		})
	}
}

func TestExplicitMissingConfigFails(t *testing.T) {
	if _, err := Load(t.TempDir(), "does-not-exist.yaml"); err == nil {
		t.Fatal("explicit missing config was ignored")
	}
}

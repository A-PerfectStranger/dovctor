package checks

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/A-PerfectStranger/dovctor/internal/config"
	"github.com/A-PerfectStranger/dovctor/internal/model"
)

type fakeRunner struct {
	paths  map[string]string
	output string
	err    error
}

func (f fakeRunner) LookPath(name string) (string, error) {
	if path, ok := f.paths[name]; ok {
		return path, nil
	}
	return "", errors.New("not installed")
}
func (f fakeRunner) Run(context.Context, string, []string, string) (string, error) {
	return f.output, f.err
}

func put(t *testing.T, dir, name, contents string) {
	t.Helper()
	path := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestToolsVersionsAndFailures(t *testing.T) {
	for _, tc := range []struct{ output, version string }{
		{"git version 2.47.0.windows.1", "2.47.0"}, {"Python 3.13.0", "3.13.0"}, {"go version go1.25.5 linux/amd64", "1.25.5"}, {"v22.0.0", "22.0.0"}, {"Docker version 27.3.1, build abc", "27.3.1"}, {"1.2.3-beta.1", "1.2.3-beta.1"},
	} {
		t.Run(tc.output, func(t *testing.T) {
			r := Tools(context.Background(), []config.Tool{{Name: "Tool", Command: "missing", Alternatives: []string{"present"}, VersionArgs: []string{"--version"}}}, fakeRunner{paths: map[string]string{"present": "/bin/tool"}, output: tc.output}, t.TempDir())
			if r[0].Status != model.Pass || r[0].Detail != tc.version {
				t.Fatalf("unexpected result: %+v", r[0])
			}
		})
	}
	tools := []config.Tool{{Name: "Required", Command: "none", Required: true}, {Name: "Optional", Command: "none"}}
	r := Tools(context.Background(), tools, fakeRunner{}, t.TempDir())
	if r[0].Status != model.Fail || r[1].Status != model.Warn {
		t.Fatalf("unexpected missing tool statuses: %+v", r)
	}
	r = Tools(context.Background(), []config.Tool{{Name: "Broken", Command: "tool", VersionArgs: []string{"--version"}}}, fakeRunner{paths: map[string]string{"tool": "tool"}, err: context.DeadlineExceeded}, t.TempDir())
	if r[0].Status != model.Warn || !strings.Contains(r[0].Detail, "deadline") {
		t.Fatalf("timeout not surfaced: %+v", r)
	}
}

func TestProjectRecognitionAndEnvironment(t *testing.T) {
	dir := t.TempDir()
	if len(Projects(dir)) != 0 {
		t.Fatal("empty directory detected as project")
	}
	for _, name := range []string{"package.json", "pyproject.toml", "requirements.txt", "go.mod"} {
		put(t, dir, name, "")
	}
	if got := Projects(dir); !reflect.DeepEqual(got, []string{"Node.js", "Python", "Go"}) {
		t.Fatalf("unexpected projects: %v", got)
	}
	if r := Environment(dir, nil); r[0].Status != model.Skip {
		t.Fatalf(".env must not be required without template: %+v", r)
	}
	put(t, dir, ".env.example", "SECRET=\n")
	r := Environment(dir, []string{".env"})
	if len(r) != 1 || r[0].Status != model.Fail || r[0].Fix == nil {
		t.Fatalf("missing template fix: %+v", r)
	}
	put(t, dir, ".env", "SECRET=local\n")
	if r := Environment(dir, nil); r[0].Status != model.Pass || r[0].Fix != nil {
		t.Fatalf("existing env should pass: %+v", r)
	}
}

func TestNodeDependencies(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "package.json", `{"dependencies":{"react":"^19.0.0","@scope/pkg":"1.0.0"},"devDependencies":{"typescript":"*"}}`)
	put(t, dir, "package-lock.json", "{}")
	if r := Node(dir); r.Status != model.Fail || r.Fix == nil || !reflect.DeepEqual(r.Fix.Args, []string{"ci"}) {
		t.Fatalf("missing deps not detected: %+v", r)
	}
	for _, name := range []string{"react", "@scope/pkg", "typescript"} {
		put(t, dir, "node_modules/"+name+"/package.json", "{}")
	}
	if r := Node(dir); r.Status != model.Pass {
		t.Fatalf("installed deps did not pass: %+v", r)
	}
	put(t, dir, "package.json", `{"dependencies":{"../escape":"*"}}`)
	if r := Node(dir); r.Status != model.Fail || !strings.Contains(r.Detail, "Invalid") {
		t.Fatalf("unsafe name accepted: %+v", r)
	}
	put(t, dir, "package.json", "{")
	if r := Node(dir); r.Status != model.Fail {
		t.Fatal("malformed manifest accepted")
	}
}

func TestGoCacheAndReplacements(t *testing.T) {
	dir, cache := t.TempDir(), t.TempDir()
	put(t, dir, "go.mod", "module example.com/project\n\ngo 1.24.0\n\nrequire example.com/dep v1.0.0\n")
	runner := fakeRunner{paths: map[string]string{"go": "go"}, output: cache}
	if r := Go(context.Background(), dir, runner); r.Status != model.Fail || r.Fix == nil {
		t.Fatalf("missing cache undetected: %+v", r)
	}
	put(t, cache, "example.com/dep@v1.0.0/go.mod", "module example.com/dep\n")
	if r := Go(context.Background(), dir, runner); r.Status != model.Pass {
		t.Fatalf("cache not detected: %+v", r)
	}
	put(t, dir, "go.mod", "module example.com/project\n\ngo 1.24.0\n\nrequire example.com/dep v1.0.0\nreplace example.com/dep => ./local\n")
	if r := Go(context.Background(), dir, runner); r.Status != model.Fail {
		t.Fatalf("missing replacement undetected: %+v", r)
	}
	put(t, dir, "local/go.mod", "module example.com/dep\n")
	if r := Go(context.Background(), dir, runner); r.Status != model.Pass {
		t.Fatalf("local replacement not detected: %+v", r)
	}
}

func TestPythonRequirements(t *testing.T) {
	t.Setenv("VIRTUAL_ENV", "")
	dir := t.TempDir()
	put(t, dir, "requirements.txt", "requests>=2.0\n")
	runner := fakeRunner{paths: map[string]string{"python3": "python3"}}
	if r := Python(context.Background(), dir, runner); r.Status != model.Fail || r.Fix == nil || r.Fix.Args[1] != "venv" {
		t.Fatalf("missing venv not detected: %+v", r)
	}
	put(t, dir, ".venv/bin/python", "")
	put(t, dir, ".venv/Scripts/python.exe", "")
	runner.output = `{"missing":["requests>=2.0"],"unsupported":[]}`
	if r := Python(context.Background(), dir, runner); r.Status != model.Fail || r.Fix == nil || r.Fix.Args[1] != "pip" {
		t.Fatalf("missing package not detected: %+v", r)
	}
	runner.output = `{"missing":[],"unsupported":[]}`
	if r := Python(context.Background(), dir, runner); r.Status != model.Pass {
		t.Fatalf("installed packages not detected: %+v", r)
	}
	runner.output = `{"missing":[],"unsupported":["-r more.txt"]}`
	if r := Python(context.Background(), dir, runner); r.Status != model.Warn {
		t.Fatalf("unsupported requirement should warn: %+v", r)
	}
}

func TestOccupiedPort(t *testing.T) {
	for _, tc := range []struct{ network, address string }{
		{"tcp4", "127.0.0.1:0"}, {"tcp4", "0.0.0.0:0"},
		{"tcp6", "[::1]:0"}, {"tcp6", "[::]:0"},
	} {
		t.Run(tc.address, func(t *testing.T) {
			listener, err := net.Listen(tc.network, tc.address)
			if err != nil {
				if tc.network == "tcp6" {
					t.Skipf("IPv6 unavailable: %v", err)
				}
				t.Fatal(err)
			}
			defer listener.Close()
			port := listener.Addr().(*net.TCPAddr).Port
			r := Ports([]int{port, port})
			if len(r) != 1 || r[0].Status != model.Warn || !strings.Contains(r[0].Detail, "Already in use") {
				t.Fatalf("conflict not detected: %+v", r)
			}
		})
	}
}

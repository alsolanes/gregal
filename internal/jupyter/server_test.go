package jupyter

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigValidate(t *testing.T) {
	good := []Config{{}, {URL: "http://127.0.0.1:8888"}, {URL: "https://lab.example/jupyter/", Root: "/srv"}}
	for _, c := range good {
		if err := c.Validate(); err != nil {
			t.Errorf("%+v: %v", c, err)
		}
	}
	bad := []Config{{Root: "/x"}, {URL: "ftp://x"}, {URL: "http://127.0.0.1:8888/?token=abc"}, {URL: "http://u:p@127.0.0.1:8888"}}
	for _, c := range bad {
		if err := c.Validate(); err == nil {
			t.Errorf("%+v accepted", c)
		}
	}
}

func TestServerArgsUseTheProjectEnvironment(t *testing.T) {
	bare := t.TempDir()
	args := strings.Join(serverArgs(bare, 8888), " ")
	if !strings.Contains(args, "--with pandas") || !strings.Contains(args, "--ServerApp.ip=127.0.0.1") || strings.Contains(args, "token") {
		t.Fatalf("args: %s", args)
	}
	proj := t.TempDir()
	mustWrite(t, filepath.Join(proj, "pyproject.toml"), []byte("[project]\nname = \"x\"\n"), 0o644)
	if args := strings.Join(serverArgs(proj, 8888), " "); strings.Contains(args, "pandas") {
		t.Fatalf("a project keeps its own environment: %s", args)
	}
}

func mustWrite(t *testing.T, path string, data []byte, perm os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, data, perm); err != nil {
		t.Fatal(err)
	}
}

package taskfile

import (
	"os"
	"path/filepath"
	"testing"
)

// TestLoad_RepoTaskfile is an integration smoke test against the actual
// Taskfile at the repo root. It exercises Discover + Load and asserts the
// dogfood tasks parse correctly, including that internal: true is preserved
// so the TUI can filter on it.
func TestLoad_RepoTaskfile(t *testing.T) {
	repoRoot, err := findRepoRoot()
	if err != nil {
		t.Skipf("repo root not located: %v", err)
	}

	path, err := Discover(repoRoot)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}

	e, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	want := []string{"build", "default", "deps", "run", "test", "_private"}
	for _, name := range want {
		if _, ok := e.Taskfile.Tasks.Get(name); !ok {
			t.Errorf("expected task %q not found in parsed Taskfile", name)
		}
	}

	priv, ok := e.Taskfile.Tasks.Get("_private")
	if !ok {
		t.Fatal("_private task missing")
	}
	if !priv.Internal {
		t.Error("expected _private.Internal == true")
	}

	build, ok := e.Taskfile.Tasks.Get("build")
	if !ok {
		t.Fatal("build task missing")
	}
	if build.Internal {
		t.Error("expected build.Internal == false")
	}
	if build.Desc == "" {
		t.Error("expected build to have a description")
	}
}

// findRepoRoot walks up from the test file looking for go.mod.
func findRepoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", os.ErrNotExist
		}
		dir = parent
	}
}

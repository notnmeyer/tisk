package tui

import (
	"os"
	"path/filepath"
	"testing"

	tfpkg "github.com/notnmeyer/tisk/internal/taskfile"
)

// TestNew_HidesInternalTasks builds a Model from the repo's dogfood Taskfile
// and verifies internal tasks are filtered out of the list view.
func TestNew_HidesInternalTasks(t *testing.T) {
	root, err := findRepoRoot()
	if err != nil {
		t.Skipf("repo root not located: %v", err)
	}
	path, err := tfpkg.Discover(root)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	e, err := tfpkg.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	m := New(e)
	titles := map[string]bool{}
	for _, it := range m.list.Items() {
		ti, ok := it.(taskItem)
		if !ok {
			t.Fatalf("unexpected item type %T", it)
		}
		titles[ti.name] = true
	}

	if titles["_private"] {
		t.Error("_private (internal) task should be hidden from list items")
	}
	for _, name := range []string{"build", "test", "run", "default"} {
		if !titles[name] {
			t.Errorf("expected task %q in list items", name)
		}
	}
}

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

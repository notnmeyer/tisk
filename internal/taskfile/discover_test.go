package taskfile

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	upstream "github.com/go-task/task/v3/taskfile"
)

func TestDiscover_FoundInCwd(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Taskfile.yml")
	if err := os.WriteFile(path, []byte("version: '3'\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := Discover(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != path {
		t.Errorf("got %q, want %q", got, path)
	}
}

func TestDiscover_WalksUp(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "Taskfile.yml")
	if err := os.WriteFile(path, []byte("version: '3'\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	nested := filepath.Join(root, "a", "b", "c")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}

	got, err := Discover(nested)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != path {
		t.Errorf("got %q, want %q", got, path)
	}
}

func TestDiscover_AllFilenameVariants(t *testing.T) {
	for _, name := range upstream.DefaultTaskfiles {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, name)
			if err := os.WriteFile(path, []byte("version: '3'\n"), 0o644); err != nil {
				t.Fatal(err)
			}

			got, err := Discover(dir)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			// Case-insensitive compare: macOS may normalize Taskfile.yml ↔ taskfile.yml.
			if !strings.EqualFold(filepath.Base(got), name) || filepath.Dir(got) != dir {
				t.Errorf("got %q, want a sibling of %q", got, path)
			}
		})
	}
}

func TestDiscover_PreferenceOrder(t *testing.T) {
	dir := t.TempDir()
	for _, name := range upstream.DefaultTaskfiles {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("version: '3'\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	got, err := Discover(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(dir, upstream.DefaultTaskfiles[0])
	if got != want {
		t.Errorf("got %q, want %q (first preference)", got, want)
	}
}

func TestDiscover_NotFound(t *testing.T) {
	dir := t.TempDir()
	_, err := Discover(dir)
	if !errors.Is(err, ErrNoTaskfile) {
		t.Errorf("got error %v, want ErrNoTaskfile", err)
	}
}

package taskfile

import (
	"errors"
	"os"
	"path/filepath"

	upstream "github.com/go-task/task/v3/taskfile"
)

var ErrNoTaskfile = errors.New("no Taskfile found in current directory or any parent")

// Discover walks up from startDir looking for a Taskfile. It returns the
// absolute path of the first match, or ErrNoTaskfile if none is found before
// reaching the filesystem root. The filename list mirrors task's own defaults.
func Discover(startDir string) (string, error) {
	dir, err := filepath.Abs(startDir)
	if err != nil {
		return "", err
	}

	for {
		for _, name := range upstream.DefaultTaskfiles {
			candidate := filepath.Join(dir, name)
			if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
				return candidate, nil
			}
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", ErrNoTaskfile
		}
		dir = parent
	}
}

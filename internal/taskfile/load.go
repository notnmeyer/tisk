package taskfile

import (
	"io"
	"os"
	"path/filepath"

	"github.com/go-task/task/v3"
)

// Load parses the Taskfile at the given path and returns a configured Executor.
// stdout/stderr on the Executor are set to io.Discard so Setup() stays silent;
// callers that later invoke Run can swap them out before running.
func Load(taskfilePath string) (*task.Executor, error) {
	abs, err := filepath.Abs(taskfilePath)
	if err != nil {
		return nil, err
	}

	e := &task.Executor{
		Dir:        filepath.Dir(abs),
		Entrypoint: abs,
		Stdin:      os.Stdin,
		Stdout:     io.Discard,
		Stderr:     io.Discard,
	}

	if err := e.Setup(); err != nil {
		return nil, err
	}
	return e, nil
}

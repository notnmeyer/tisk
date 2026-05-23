package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/notnmeyer/tisk/internal/taskfile"
	"github.com/notnmeyer/tisk/internal/tui"
)

func main() {
	var (
		dir          string
		taskfilePath string
	)
	flag.StringVar(&dir, "d", "", "directory to start Taskfile discovery from (default: cwd)")
	flag.StringVar(&dir, "dir", "", "directory to start Taskfile discovery from (default: cwd)")
	flag.StringVar(&taskfilePath, "t", "", "explicit path to a Taskfile (skips discovery)")
	flag.StringVar(&taskfilePath, "taskfile", "", "explicit path to a Taskfile (skips discovery)")
	flag.Parse()

	path, err := resolveTaskfile(dir, taskfilePath)
	if err != nil {
		if errors.Is(err, taskfile.ErrNoTaskfile) {
			fmt.Fprintln(os.Stderr, "tisk: no Taskfile found in current directory or any parent.")
			fmt.Fprintln(os.Stderr, "  Pass --taskfile <path> or --dir <path> to point tisk at one.")
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "tisk: %v\n", err)
		os.Exit(1)
	}

	executor, err := taskfile.Load(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "tisk: failed to load %s: %v\n", path, err)
		os.Exit(1)
	}

	p := tea.NewProgram(tui.New(executor), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "tisk: %v\n", err)
		os.Exit(1)
	}
}

func resolveTaskfile(dir, taskfilePath string) (string, error) {
	if taskfilePath != "" {
		return taskfilePath, nil
	}
	if dir == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return "", err
		}
		dir = cwd
	}
	return taskfile.Discover(dir)
}

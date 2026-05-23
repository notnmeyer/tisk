package tui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/go-task/task/v3/taskfile/ast"
	tfpkg "github.com/notnmeyer/tisk/internal/taskfile"
)

// TestStartRun_StreamsOutput exercises the run path against a hermetic
// Taskfile with a known echo command. Verifies that runOutputMsg chunks
// stream through the channel and that runDoneMsg arrives with a nil error.
func TestStartRun_StreamsOutput(t *testing.T) {
	dir := t.TempDir()
	taskfile := filepath.Join(dir, "Taskfile.yml")
	contents := `version: '3'
tasks:
  greet:
    cmds:
      - echo "hello-from-tisk"
    silent: true
`
	if err := os.WriteFile(taskfile, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}

	e, err := tfpkg.Load(taskfile)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	ch := make(chan tea.Msg, 64)
	_ = startRun(ctx, e, "greet", nil, ch)

	var (
		output strings.Builder
		done   *runDoneMsg
	)
	for msg := range ch {
		switch m := msg.(type) {
		case runOutputMsg:
			output.WriteString(m.chunk)
		case runDoneMsg:
			d := m
			done = &d
		}
	}

	if done == nil {
		t.Fatal("never received runDoneMsg")
	}
	if done.err != nil {
		t.Fatalf("task failed: %v\n--- output ---\n%s", done.err, output.String())
	}
	if !strings.Contains(output.String(), "hello-from-tisk") {
		t.Errorf("expected echo output in stream, got %q", output.String())
	}
	if done.exitCode != 0 {
		t.Errorf("expected exit code 0 on success, got %d", done.exitCode)
	}
}

// TestStartRun_EmitsTaskProgress verifies that task's own progress logging
// (the "task: [name] cmd" lines) reaches the TUI when the task is NOT silent.
// This guards against the Logger-captures-stdout-at-Setup-time regression.
func TestStartRun_EmitsTaskProgress(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Taskfile.yml")
	contents := `version: '3'
tasks:
  loud:
    cmds:
      - echo loud-output
`
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
	e, err := tfpkg.Load(path)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	ch := make(chan tea.Msg, 64)
	_ = startRun(ctx, e, "loud", nil, ch)

	var output strings.Builder
	for msg := range ch {
		if m, ok := msg.(runOutputMsg); ok {
			output.WriteString(m.chunk)
		}
	}

	if !strings.Contains(output.String(), "task: [loud]") {
		t.Errorf("expected task progress line 'task: [loud] ...' in output, got %q", output.String())
	}
	if !strings.Contains(output.String(), "loud-output") {
		t.Errorf("expected command output in stream, got %q", output.String())
	}
}

// TestStartRun_PassesVars verifies that vars handed to startRun get
// substituted into the running task — i.e. they reach task.Call.Vars and
// override defaults at the call site.
func TestStartRun_PassesVars(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Taskfile.yml")
	contents := `version: '3'
tasks:
  greet:
    requires:
      vars: [WHO]
    cmds:
      - echo "hello {{.WHO}}"
    silent: true
`
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
	e, err := tfpkg.Load(path)
	if err != nil {
		t.Fatal(err)
	}

	vars := ast.NewVars()
	vars.Set("WHO", ast.Var{Value: "world"})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	ch := make(chan tea.Msg, 64)
	_ = startRun(ctx, e, "greet", vars, ch)

	var output strings.Builder
	var done *runDoneMsg
	for msg := range ch {
		switch m := msg.(type) {
		case runOutputMsg:
			output.WriteString(m.chunk)
		case runDoneMsg:
			d := m
			done = &d
		}
	}

	if done == nil {
		t.Fatal("never received runDoneMsg")
	}
	if done.err != nil {
		t.Fatalf("task failed: %v\n--- output ---\n%s", done.err, output.String())
	}
	if !strings.Contains(output.String(), "hello world") {
		t.Errorf("expected 'hello world' in output, got %q", output.String())
	}
}

// TestStartRun_FailingTask verifies that a non-zero shell exit propagates
// through TaskRunError into runDoneMsg.exitCode.
func TestStartRun_FailingTask(t *testing.T) {
	dir := t.TempDir()
	taskfile := filepath.Join(dir, "Taskfile.yml")
	contents := `version: '3'
tasks:
  boom:
    cmds:
      - exit 7
    silent: true
`
	if err := os.WriteFile(taskfile, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}

	e, err := tfpkg.Load(taskfile)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	ch := make(chan tea.Msg, 64)
	_ = startRun(ctx, e, "boom", nil, ch)

	var done *runDoneMsg
	for msg := range ch {
		if d, ok := msg.(runDoneMsg); ok {
			done = &d
		}
	}

	if done == nil {
		t.Fatal("never received runDoneMsg")
	}
	if done.err == nil {
		t.Fatal("expected error for failing task")
	}
	if done.exitCode != 7 {
		t.Errorf("expected exit code 7, got %d", done.exitCode)
	}
}

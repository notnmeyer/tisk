package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	tfpkg "github.com/notnmeyer/tisk/internal/taskfile"
)

// TestUpdate_OutputAccumulationDoesNotPanic drives Update through many
// runOutputMsg messages back-to-back. Regression for the strings.Builder
// copyCheck panic that fired when Model was returned by value across many
// updates while the Builder accumulated state.
func TestUpdate_OutputAccumulationDoesNotPanic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Taskfile.yml")
	if err := os.WriteFile(path, []byte("version: '3'\ntasks:\n  noop:\n    cmds: [echo ok]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e, err := tfpkg.Load(path)
	if err != nil {
		t.Fatal(err)
	}

	m := New(e)
	// Give the viewport a real size so SetContent doesn't no-op.
	model, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = model.(Model)

	// Prime the run state — viewOutput with a non-nil runCh — the same way
	// startTask would. We don't actually start a goroutine; we just inject
	// runOutputMsg directly.
	m.view = viewOutput
	m.running = true
	m.runCh = make(chan tea.Msg, 1)

	// Send a lot of chunks so any pointer-after-copy footgun is exercised.
	for i := 0; i < 500; i++ {
		next, _ := m.Update(runOutputMsg{chunk: "chunk\n"})
		m = next.(Model)
	}
	if got := m.output.String(); !strings.Contains(got, "chunk") {
		t.Errorf("expected accumulated output, got %q", got)
	}
}

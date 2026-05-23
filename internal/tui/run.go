package tui

import (
	"context"
	stderrors "errors"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/go-task/task/v3"
	taskerrors "github.com/go-task/task/v3/errors"
)

type runOutputMsg struct{ chunk string }

// runDoneMsg is emitted when a task finishes. exitCode is 0 on success;
// for failures we extract it from task's TaskRunError (which itself unwraps
// to mvdan/sh's interp.ExitStatus). If we can't determine an exit code (a
// non-run error like a parse or planning failure), exitCode is -1.
type runDoneMsg struct {
	err      error
	exitCode int
}

func exitCodeFor(err error) int {
	if err == nil {
		return 0
	}
	var tre *taskerrors.TaskRunError
	if stderrors.As(err, &tre) {
		return tre.TaskExitCode()
	}
	return -1
}

// chanWriter turns each Write call into a runOutputMsg on the channel. The
// channel is buffered so the task runner isn't blocked by the TUI's read rate.
type chanWriter struct{ ch chan<- tea.Msg }

func (w chanWriter) Write(p []byte) (int, error) {
	// Copy: the caller may reuse p before our consumer reads the message.
	chunk := make([]byte, len(p))
	copy(chunk, p)
	w.ch <- runOutputMsg{chunk: string(chunk)}
	return len(p), nil
}

// startRun spawns a goroutine that runs the named task through the executor
// and returns a Cmd that blocks on the first message. Output flows into ch.
func startRun(ctx context.Context, e *task.Executor, name string, ch chan tea.Msg) tea.Cmd {
	go func() {
		defer close(ch)
		w := chanWriter{ch: ch}
		e.Stdout = w
		e.Stderr = w
		err := e.Run(ctx, &task.Call{Task: name})
		ch <- runDoneMsg{err: err, exitCode: exitCodeFor(err)}
	}()
	return waitForMsg(ch)
}

func waitForMsg(ch chan tea.Msg) tea.Cmd {
	return func() tea.Msg {
		msg, ok := <-ch
		if !ok {
			return nil
		}
		return msg
	}
}

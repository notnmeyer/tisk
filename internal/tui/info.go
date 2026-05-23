package tui

import "github.com/go-task/task/v3/taskfile/ast"

// info backs the viewInfo state — read-only view of a task with a cursor
// for navigating deps. stack holds the breadcrumb of tasks the user drilled
// through, so `esc` pops back to the previous info page (or to the list if
// the stack is empty).
type info struct {
	taskName string
	desc     string
	deps     []string
	cmds     []string
	cursor   int
	stack    []string
}

func newInfo(taskName string, t *ast.Task, stack []string) info {
	return info{
		taskName: taskName,
		desc:     t.Desc,
		deps:     extractDeps(t),
		cmds:     extractCmds(t),
		stack:    stack,
	}
}

// extractDeps returns the names of a task's immediate dependencies.
// Parameterized deps (with vars or for-each) collapse to just the task name.
func extractDeps(t *ast.Task) []string {
	if t == nil {
		return nil
	}
	out := make([]string, 0, len(t.Deps))
	for _, d := range t.Deps {
		if d == nil || d.Task == "" {
			continue
		}
		out = append(out, d.Task)
	}
	return out
}

func (i *info) cursorUp() {
	if len(i.deps) == 0 {
		return
	}
	i.cursor--
	if i.cursor < 0 {
		i.cursor = len(i.deps) - 1
	}
}

func (i *info) cursorDown() {
	if len(i.deps) == 0 {
		return
	}
	i.cursor++
	if i.cursor >= len(i.deps) {
		i.cursor = 0
	}
}

func (i *info) selectedDep() (string, bool) {
	if len(i.deps) == 0 || i.cursor < 0 || i.cursor >= len(i.deps) {
		return "", false
	}
	return i.deps[i.cursor], true
}

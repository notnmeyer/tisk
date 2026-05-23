package tui

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/go-task/task/v3/taskfile/ast"
)

// Chrome around the output viewport: header line, blank, help line.
const outputChromeLines = 3

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.list.SetSize(msg.Width, msg.Height)
		m.viewport.Width = msg.Width
		m.viewport.Height = msg.Height - outputChromeLines
		m.help.Width = msg.Width
		return m, nil

	case tea.KeyMsg:
		// ctrl+z suspends from any view so the user can `fg` back into tisk.
		// Bubble Tea puts the terminal in raw mode, which swallows ctrl+z by
		// default — we have to forward it explicitly via tea.Suspend.
		if msg.String() == "ctrl+z" {
			return m, tea.Suspend
		}
		switch m.view {
		case viewList:
			return m.updateListKeys(msg)
		case viewInfo:
			return m.updateInfoKeys(msg)
		case viewVarInput:
			return m.updateFormKeys(msg)
		case viewOutput:
			return m.updateOutputKeys(msg)
		}

	case runOutputMsg:
		m.output.WriteString(msg.chunk)
		m.viewport.SetContent(m.output.String())
		m.viewport.GotoBottom()
		return m, waitForMsg(m.runCh)

	case runDoneMsg:
		m.running = false
		m.runErr = msg.err
		m.exitCode = msg.exitCode
		m.cancel = nil
		return m, nil
	}

	// Default: route through whichever component owns the current view.
	var cmd tea.Cmd
	switch m.view {
	case viewList:
		m.list, cmd = m.list.Update(msg)
	case viewOutput:
		m.viewport, cmd = m.viewport.Update(msg)
	case viewVarInput:
		cmd = m.form.update(msg)
	}
	return m, cmd
}

func (m Model) updateListKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// While the user is typing a filter, defer everything to the list.
	if m.list.FilterState() == list.Filtering {
		var cmd tea.Cmd
		m.list, cmd = m.list.Update(msg)
		return m, cmd
	}

	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "i":
		sel, ok := m.list.SelectedItem().(taskItem)
		if !ok {
			return m, nil
		}
		t, ok := m.executor.Taskfile.Tasks.Get(sel.name)
		if !ok {
			return m, nil
		}
		m.view = viewInfo
		m.info = newInfo(sel.name, t, nil)
		return m, nil
	case "enter":
		sel, ok := m.list.SelectedItem().(taskItem)
		if !ok {
			return m, nil
		}
		return m.launchTask(sel.name)
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

// launchTask either runs the task immediately or pops the var-input form,
// depending on whether the task declares requires.vars or references CLI_ARGS.
// Used from both the list and info views.
func (m Model) launchTask(name string) (tea.Model, tea.Cmd) {
	t, ok := m.executor.Taskfile.Tasks.Get(name)
	if !ok {
		return m, nil
	}
	if needsForm(t) {
		m.view = viewVarInput
		m.form = newForm(name, t, m.history[name])
		return m, nil
	}
	return m.startTask(name, nil)
}

func (m Model) updateInfoKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "esc":
		return m.popInfo()
	case "up", "k":
		m.info.cursorUp()
		return m, nil
	case "down", "j":
		m.info.cursorDown()
		return m, nil
	case "i":
		depName, ok := m.info.selectedDep()
		if !ok {
			return m, nil
		}
		t, exists := m.executor.Taskfile.Tasks.Get(depName)
		if !exists {
			// Dep isn't a task in this file (e.g. external include).
			return m, nil
		}
		newStack := append(append([]string(nil), m.info.stack...), m.info.taskName)
		m.info = newInfo(depName, t, newStack)
		return m, nil
	case "enter":
		return m.launchTask(m.info.taskName)
	}
	return m, nil
}

// popInfo navigates back one level in the info breadcrumb. With an empty
// stack we return to the task list.
func (m Model) popInfo() (tea.Model, tea.Cmd) {
	if len(m.info.stack) == 0 {
		m.view = viewList
		return m, nil
	}
	prev := m.info.stack[len(m.info.stack)-1]
	newStack := m.info.stack[:len(m.info.stack)-1]
	t, ok := m.executor.Taskfile.Tasks.Get(prev)
	if !ok {
		m.view = viewList
		return m, nil
	}
	m.info = newInfo(prev, t, newStack)
	return m, nil
}

func (m Model) updateFormKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.view = viewList
		return m, nil
	case "tab":
		m.form.focus(m.form.focused + 1)
		return m, nil
	case "shift+tab":
		m.form.focus(m.form.focused - 1)
		return m, nil
	case "enter":
		if missing := m.form.missingRequired(); len(missing) > 0 {
			m.form.hint = fmt.Sprintf("missing required: %s", strings.Join(missing, ", "))
			return m, nil
		}
		vars := m.form.buildVars()
		m.history[m.form.taskName] = m.form.values()
		return m.startTask(m.form.taskName, vars)
	}

	cmd := m.form.update(msg)
	return m, cmd
}

func (m Model) updateOutputKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		if m.running && m.cancel != nil {
			m.cancel()
			return m, nil
		}
		return m, tea.Quit
	case "esc", "q":
		if !m.running {
			m.view = viewList
		}
		return m, nil
	}

	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

func (m Model) startTask(name string, vars *ast.Vars) (tea.Model, tea.Cmd) {
	m.view = viewOutput
	m.running = true
	m.runName = name
	m.runErr = nil
	m.output.Reset()
	m.viewport.SetContent("")

	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	m.runCh = make(chan tea.Msg, 256)
	return m, startRun(ctx, m.executor, name, vars, m.runCh)
}

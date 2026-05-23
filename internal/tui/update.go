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
		switch m.view {
		case viewList:
			return m.updateListKeys(msg)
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
	case "enter":
		sel, ok := m.list.SelectedItem().(taskItem)
		if !ok {
			return m, nil
		}
		t, ok := m.executor.Taskfile.Tasks.Get(sel.name)
		if !ok {
			return m, nil
		}
		if needsForm(t) {
			m.view = viewVarInput
			m.form = newForm(sel.name, t, m.history[sel.name])
			return m, nil
		}
		return m.startTask(sel.name, nil)
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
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

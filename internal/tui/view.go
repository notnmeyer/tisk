package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/lipgloss"
)

var (
	statusOK     = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))  // green
	statusFail   = lipgloss.NewStyle().Foreground(lipgloss.Color("196")) // red
	statusActive = lipgloss.NewStyle().Foreground(lipgloss.Color("214")) // amber
)

func (m Model) View() string {
	if m.view == viewOutput {
		return m.outputView()
	}
	return m.list.View()
}

func (m Model) outputView() string {
	header := fmt.Sprintf("▶ %s  (%s)\n", m.runName, m.statusText())
	help := m.help.ShortHelpView(m.outputBindings())
	return header + m.viewport.View() + "\n" + help
}

func (m Model) statusText() string {
	switch {
	case m.running:
		return statusActive.Render("running")
	case m.runErr == nil:
		return statusOK.Render("done · exit 0")
	case m.exitCode > 0:
		return statusFail.Render(fmt.Sprintf("failed · exit %d", m.exitCode))
	default:
		// exitCode == -1: couldn't pull a code from the error chain
		// (e.g. canceled, parse error, planning failure).
		return statusFail.Render(fmt.Sprintf("failed: %v", m.runErr))
	}
}

func (m Model) outputBindings() []key.Binding {
	if m.running {
		return []key.Binding{m.keys.Up, m.keys.Down, m.keys.Cancel}
	}
	return []key.Binding{m.keys.Up, m.keys.Down, m.keys.Back, m.keys.Quit}
}

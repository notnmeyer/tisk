package tui

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/lipgloss"
)

// templateRefRE matches Go-template variable references like {{.FOO}},
// {{ .FOO }}, or {{.FOO.Bar}} — anything starting with `.` between {{ }}.
var templateRefRE = regexp.MustCompile(`\{\{\s*\.[^{}]+?\s*\}\}`)

var (
	statusOK     = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))  // green
	statusFail   = lipgloss.NewStyle().Foreground(lipgloss.Color("196")) // red
	statusActive = lipgloss.NewStyle().Foreground(lipgloss.Color("214")) // amber

	formTitle    = lipgloss.NewStyle().Bold(true)
	formRequired = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	formOptional = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	formHint     = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	formSection  = lipgloss.NewStyle().Foreground(lipgloss.Color("245")).Bold(true)
	formCmd      = lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
	formTplRef   = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
)

func (m Model) View() string {
	switch m.view {
	case viewOutput:
		return m.outputView()
	case viewVarInput:
		return m.formView()
	case viewInfo:
		return m.infoView()
	default:
		return m.list.View()
	}
}

func (m Model) infoView() string {
	var b strings.Builder

	if len(m.info.stack) > 0 {
		crumbs := append(append([]string(nil), m.info.stack...), m.info.taskName)
		b.WriteString(formSection.Render("ℹ " + strings.Join(crumbs, " ← ")))
	} else {
		b.WriteString(formTitle.Render("ℹ " + m.info.taskName))
	}
	b.WriteString("\n")
	if m.info.desc != "" {
		b.WriteString(formCmd.Render(m.info.desc))
		b.WriteString("\n")
	}
	b.WriteString("\n")

	if len(m.info.deps) > 0 {
		b.WriteString(formSection.Render("Deps:"))
		b.WriteString("\n")
		for i, dep := range m.info.deps {
			prefix := "  "
			line := dep
			if i == m.info.cursor {
				prefix = "▸ "
				line = formTplRef.Render(dep)
			}
			b.WriteString(prefix)
			b.WriteString(line)
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	if len(m.info.cmds) > 0 {
		b.WriteString(formSection.Render("Commands:"))
		b.WriteString("\n")
		for _, c := range m.info.cmds {
			b.WriteString("  ")
			b.WriteString(highlightTemplateRefs(c))
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	b.WriteString(m.help.ShortHelpView(m.infoBindings()))
	return b.String()
}

func (m Model) infoBindings() []key.Binding {
	if len(m.info.deps) > 0 {
		return []key.Binding{m.infoKeys.Up, m.infoKeys.Down, m.infoKeys.Drill, m.infoKeys.Run, m.infoKeys.Back}
	}
	return []key.Binding{m.infoKeys.Run, m.infoKeys.Back}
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
		return statusFail.Render(fmt.Sprintf("failed: %v", m.runErr))
	}
}

func (m Model) outputBindings() []key.Binding {
	if m.running {
		return []key.Binding{m.keys.Up, m.keys.Down, m.keys.Cancel}
	}
	return []key.Binding{m.keys.Up, m.keys.Down, m.keys.Back, m.keys.Quit}
}

func (m Model) formView() string {
	var b strings.Builder

	b.WriteString(formTitle.Render(fmt.Sprintf("Run: %s", m.form.taskName)))
	b.WriteString("\n\n")

	// Field name column width — line them up.
	width := 0
	for _, f := range m.form.fields {
		if l := len(f.name); l > width {
			width = l
		}
	}

	for _, f := range m.form.fields {
		label := fmt.Sprintf("  %-*s  ", width, f.name)
		tag := formOptional.Render("(optional)")
		if f.required {
			tag = formRequired.Render("(required)")
		}
		b.WriteString(label)
		b.WriteString(f.input.View())
		b.WriteString("  ")
		b.WriteString(tag)
		b.WriteString("\n")
	}

	if len(m.form.cmds) > 0 {
		b.WriteString("\n")
		b.WriteString(formSection.Render("Commands:"))
		b.WriteString("\n")
		for _, c := range m.form.cmds {
			b.WriteString("  ")
			b.WriteString(highlightTemplateRefs(c))
			b.WriteString("\n")
		}
	}

	if m.form.hint != "" {
		b.WriteString("\n")
		b.WriteString(formHint.Render(m.form.hint))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(m.help.ShortHelpView(m.formBindings()))
	return b.String()
}

// highlightTemplateRefs styles any `{{...}}` template reference inside a cmd
// string. The non-template parts are dimmed; the refs themselves pop in amber
// so users can spot where their form input lands in the executed command.
func highlightTemplateRefs(cmd string) string {
	idx := templateRefRE.FindAllStringIndex(cmd, -1)
	if len(idx) == 0 {
		return formCmd.Render(cmd)
	}

	var b strings.Builder
	last := 0
	for _, pair := range idx {
		start, end := pair[0], pair[1]
		if start > last {
			b.WriteString(formCmd.Render(cmd[last:start]))
		}
		b.WriteString(formTplRef.Render(cmd[start:end]))
		last = end
	}
	if last < len(cmd) {
		b.WriteString(formCmd.Render(cmd[last:]))
	}
	return b.String()
}

func (m Model) formBindings() []key.Binding {
	if len(m.form.fields) > 1 {
		return []key.Binding{m.formKeys.Submit, m.formKeys.Next, m.formKeys.Prev, m.formKeys.Cancel}
	}
	return []key.Binding{m.formKeys.Submit, m.formKeys.Cancel}
}

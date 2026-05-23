package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/go-task/task/v3/taskfile/ast"
)

// cliArgsVarName is task's built-in for the args passed after `--` on the CLI.
const cliArgsVarName = "CLI_ARGS"

type formField struct {
	name     string
	required bool
	input    textinput.Model
}

type form struct {
	taskName string
	fields   []formField
	focused  int
	// cmds is the task's command list, captured at form construction so the
	// view layer can render context next to the inputs. Each entry is either
	// a shell command (e.g. `echo {{.ENV}}`) or a "→ task: <name>" marker for
	// task-call cmds.
	cmds []string
	// hint is shown above the help bar — used for "missing required" warnings.
	hint string
}

// needsForm reports whether running task t should pop the var-input modal.
// Triggers: any requires.vars, or any cmd that references {{.CLI_ARGS}}.
func needsForm(t *ast.Task) bool {
	if t == nil {
		return false
	}
	if t.Requires != nil && len(t.Requires.Vars) > 0 {
		return true
	}
	return referencesCLIArgs(t)
}

func referencesCLIArgs(t *ast.Task) bool {
	if t == nil {
		return false
	}
	for _, c := range t.Cmds {
		if c == nil {
			continue
		}
		if strings.Contains(c.Cmd, cliArgsVarName) {
			return true
		}
	}
	return false
}

// newForm builds a form for the given task, pre-filling values from prev
// (per-task session memory). The first field starts focused.
func newForm(taskName string, t *ast.Task, prev map[string]string) form {
	var fields []formField

	if t.Requires != nil {
		for _, v := range t.Requires.Vars {
			fields = append(fields, makeField(v.Name, true, prev[v.Name]))
		}
	}
	if referencesCLIArgs(t) {
		fields = append(fields, makeField(cliArgsVarName, false, prev[cliArgsVarName]))
	}

	if len(fields) > 0 {
		fields[0].input.Focus()
	}
	return form{taskName: taskName, fields: fields, cmds: extractCmds(t)}
}

// extractCmds flattens a task's cmds into displayable strings. Shell commands
// pass through verbatim; cmds that invoke another task (`task:` form) are
// rendered with a → marker so users can tell them apart from shell strings.
func extractCmds(t *ast.Task) []string {
	if t == nil {
		return nil
	}
	out := make([]string, 0, len(t.Cmds))
	for _, c := range t.Cmds {
		if c == nil {
			continue
		}
		switch {
		case c.Task != "":
			out = append(out, "→ task: "+c.Task)
		case c.Cmd != "":
			out = append(out, c.Cmd)
		}
	}
	return out
}

func makeField(name string, required bool, initial string) formField {
	ti := textinput.New()
	ti.Prompt = ""
	ti.CharLimit = 1024
	ti.Width = 48
	if initial != "" {
		ti.SetValue(initial)
		ti.CursorEnd()
	}
	return formField{name: name, required: required, input: ti}
}

// focus shifts focus to field i (wrapping). Other fields are blurred.
func (f *form) focus(i int) {
	if len(f.fields) == 0 {
		return
	}
	i = ((i % len(f.fields)) + len(f.fields)) % len(f.fields)
	for j := range f.fields {
		if j == i {
			f.fields[j].input.Focus()
		} else {
			f.fields[j].input.Blur()
		}
	}
	f.focused = i
}

// values returns the current input values keyed by var name.
func (f *form) values() map[string]string {
	m := make(map[string]string, len(f.fields))
	for _, fld := range f.fields {
		m[fld.name] = fld.input.Value()
	}
	return m
}

// missingRequired returns names of any required fields left empty.
func (f *form) missingRequired() []string {
	var missing []string
	for _, fld := range f.fields {
		if fld.required && strings.TrimSpace(fld.input.Value()) == "" {
			missing = append(missing, fld.name)
		}
	}
	return missing
}

// buildVars constructs an *ast.Vars to hand to task.Call. Optional fields
// with empty values are omitted so task's defaults still apply.
func (f *form) buildVars() *ast.Vars {
	vars := ast.NewVars()
	for _, fld := range f.fields {
		val := fld.input.Value()
		if !fld.required && val == "" {
			continue
		}
		vars.Set(fld.name, ast.Var{Value: val})
	}
	return vars
}

// update forwards the message to the focused input.
func (f *form) update(msg tea.Msg) tea.Cmd {
	if len(f.fields) == 0 {
		return nil
	}
	var cmd tea.Cmd
	f.fields[f.focused].input, cmd = f.fields[f.focused].input.Update(msg)
	return cmd
}

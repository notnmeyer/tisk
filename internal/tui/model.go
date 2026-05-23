package tui

import (
	"context"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/go-task/task/v3"
	"github.com/go-task/task/v3/taskfile/ast"
)

type viewState int

const (
	viewList viewState = iota
	viewInfo
	viewVarInput
	viewOutput
)

type taskItem struct {
	name string
	desc string
}

func (i taskItem) Title() string       { return i.name }
func (i taskItem) Description() string { return i.desc }
func (i taskItem) FilterValue() string { return i.name }

type Model struct {
	executor *task.Executor
	list     list.Model
	viewport viewport.Model
	help     help.Model
	keys     outputKeys
	formKeys formKeys
	infoKeys infoKeys

	width, height int

	view     viewState
	running  bool
	runName  string
	runErr   error
	exitCode int // valid only when running == false and a run has completed
	// output is a pointer because strings.Builder is unsafe to copy after
	// the first write — Bubble Tea returns Model by value on every Update,
	// which would otherwise trigger Builder.copyCheck() panics.
	output *strings.Builder
	runCh  chan tea.Msg
	cancel context.CancelFunc

	form    form
	info    info
	history map[string]map[string]string // per-task last-used var values
}

func New(executor *task.Executor) Model {
	items := buildItems(executor.Taskfile.Tasks)

	delegate := list.NewDefaultDelegate()
	l := list.New(items, delegate, 0, 0)
	l.Title = "tisk — " + executor.Entrypoint
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	l.AdditionalShortHelpKeys = func() []key.Binding {
		return []key.Binding{
			key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "run")),
			key.NewBinding(key.WithKeys("i"), key.WithHelp("i", "info")),
		}
	}

	return Model{
		executor: executor,
		list:     l,
		viewport: viewport.New(0, 0),
		help:     help.New(),
		keys:     newOutputKeys(),
		formKeys: newFormKeys(),
		infoKeys: newInfoKeys(),
		output:   &strings.Builder{},
		history:  map[string]map[string]string{},
	}
}

func buildItems(tasks *ast.Tasks) []list.Item {
	if tasks == nil {
		return nil
	}

	var names []string
	byName := map[string]*ast.Task{}
	for name, tk := range tasks.All(nil) {
		if tk.Internal {
			continue
		}
		names = append(names, name)
		byName[name] = tk
	}
	sort.Strings(names)

	items := make([]list.Item, 0, len(names))
	for _, name := range names {
		items = append(items, taskItem{name: name, desc: byName[name].Desc})
	}
	return items
}

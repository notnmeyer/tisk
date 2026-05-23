package tui

import (
	"os"
	"path/filepath"
	"testing"

	tfpkg "github.com/notnmeyer/tisk/internal/taskfile"
)

// taskfileForInfoTests writes a small dep graph:
//
//	deploy ── [build, test]
//	build  ── [deps]
//	deps, test — leaf tasks
func taskfileForInfoTests(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "Taskfile.yml")
	contents := `version: '3'
tasks:
  deploy:
    desc: deploy to the cluster
    deps: [build, test]
    requires:
      vars: [ENV]
    cmds:
      - echo "deploying {{.ENV}}"
      - task: notify

  build:
    desc: compile the app
    deps: [deps]
    cmds:
      - go build .

  test:
    desc: run the test suite
    cmds:
      - go test ./...

  deps:
    desc: pull dependencies
    cmds:
      - go mod tidy

  notify:
    cmds:
      - echo notify
`
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestNewInfo_DepsAndCmds(t *testing.T) {
	path := taskfileForInfoTests(t)
	e, err := tfpkg.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	task, _ := e.Taskfile.Tasks.Get("deploy")

	i := newInfo("deploy", task, nil)
	if got, want := i.deps, []string{"build", "test"}; !equalStrings(got, want) {
		t.Errorf("deps = %v, want %v", got, want)
	}
	if got, want := i.cmds, []string{`echo "deploying {{.ENV}}"`, "→ task: notify"}; !equalStrings(got, want) {
		t.Errorf("cmds = %v, want %v", got, want)
	}
	if i.desc != "deploy to the cluster" {
		t.Errorf("desc = %q", i.desc)
	}
}

func TestInfo_CursorWraps(t *testing.T) {
	path := taskfileForInfoTests(t)
	e, err := tfpkg.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	task, _ := e.Taskfile.Tasks.Get("deploy")
	i := newInfo("deploy", task, nil)

	if _, ok := i.selectedDep(); !ok {
		t.Fatal("expected initial selection")
	}
	if dep, _ := i.selectedDep(); dep != "build" {
		t.Errorf("initial dep = %q, want build", dep)
	}
	i.cursorDown()
	if dep, _ := i.selectedDep(); dep != "test" {
		t.Errorf("after down, dep = %q, want test", dep)
	}
	i.cursorDown()
	if dep, _ := i.selectedDep(); dep != "build" {
		t.Errorf("after wrap, dep = %q, want build", dep)
	}
	i.cursorUp()
	if dep, _ := i.selectedDep(); dep != "test" {
		t.Errorf("after up-wrap, dep = %q, want test", dep)
	}
}

func TestInfo_LeafHasNoDeps(t *testing.T) {
	path := taskfileForInfoTests(t)
	e, err := tfpkg.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	task, _ := e.Taskfile.Tasks.Get("test")

	i := newInfo("test", task, nil)
	if len(i.deps) != 0 {
		t.Errorf("expected leaf task to have no deps, got %v", i.deps)
	}
	if _, ok := i.selectedDep(); ok {
		t.Error("selectedDep on leaf should return ok=false")
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

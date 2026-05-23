package tui

import (
	"os"
	"path/filepath"
	"testing"

	tfpkg "github.com/notnmeyer/tisk/internal/taskfile"
)

func TestNeedsForm(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Taskfile.yml")
	contents := `version: '3'
tasks:
  plain:
    cmds:
      - echo hi

  with_required:
    requires:
      vars: [ENV]
    cmds:
      - echo "deploying to $ENV"

  with_cli_args:
    cmds:
      - go test ./... {{.CLI_ARGS}}

  with_both:
    requires:
      vars: [TARGET]
    cmds:
      - deploy --to $TARGET {{.CLI_ARGS}}
`
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}

	e, err := tfpkg.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	cases := []struct {
		name string
		want bool
	}{
		{"plain", false},
		{"with_required", true},
		{"with_cli_args", true},
		{"with_both", true},
	}
	for _, c := range cases {
		task, ok := e.Taskfile.Tasks.Get(c.name)
		if !ok {
			t.Fatalf("task %q not found in fixture", c.name)
		}
		if got := needsForm(task); got != c.want {
			t.Errorf("needsForm(%q) = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestForm_CapturesCmds(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Taskfile.yml")
	contents := `version: '3'
tasks:
  helper:
    cmds:
      - echo helper

  pipeline:
    requires:
      vars: [ENV]
    cmds:
      - echo "phase 1 {{.ENV}}"
      - task: helper
      - echo "phase 2 {{.CLI_ARGS}}"
`
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
	e, err := tfpkg.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	task, _ := e.Taskfile.Tasks.Get("pipeline")

	f := newForm("pipeline", task, nil)
	want := []string{
		`echo "phase 1 {{.ENV}}"`,
		"→ task: helper",
		`echo "phase 2 {{.CLI_ARGS}}"`,
	}
	if len(f.cmds) != len(want) {
		t.Fatalf("got %d cmds, want %d (%v)", len(f.cmds), len(want), f.cmds)
	}
	for i, w := range want {
		if f.cmds[i] != w {
			t.Errorf("cmd[%d] = %q, want %q", i, f.cmds[i], w)
		}
	}
}

func TestHighlightTemplateRefs_Regex(t *testing.T) {
	cases := []struct {
		in   string
		want []string // expected matches
	}{
		{"echo {{.ENV}}", []string{"{{.ENV}}"}},
		{"echo {{ .ENV }}", []string{"{{ .ENV }}"}},
		{"go test ./... {{.CLI_ARGS}} {{.FOO}}", []string{"{{.CLI_ARGS}}", "{{.FOO}}"}},
		{"no refs here", nil},
		{"{{.A.B.C}}", []string{"{{.A.B.C}}"}},
	}
	for _, c := range cases {
		got := templateRefRE.FindAllString(c.in, -1)
		if len(got) != len(c.want) {
			t.Errorf("%q: got %v, want %v", c.in, got, c.want)
			continue
		}
		for i, w := range c.want {
			if got[i] != w {
				t.Errorf("%q: match[%d] = %q, want %q", c.in, i, got[i], w)
			}
		}
	}
}

func TestForm_BuildVarsAndValidation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Taskfile.yml")
	contents := `version: '3'
tasks:
  deploy:
    requires:
      vars: [ENV]
    cmds:
      - echo "deploying $ENV {{.CLI_ARGS}}"
`
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
	e, err := tfpkg.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	task, _ := e.Taskfile.Tasks.Get("deploy")

	f := newForm("deploy", task, nil)
	if len(f.fields) != 2 {
		t.Fatalf("expected 2 fields (ENV + CLI_ARGS), got %d", len(f.fields))
	}
	if !f.fields[0].required || f.fields[0].name != "ENV" {
		t.Errorf("first field should be required ENV, got %+v", f.fields[0])
	}
	if f.fields[1].required || f.fields[1].name != "CLI_ARGS" {
		t.Errorf("second field should be optional CLI_ARGS, got %+v", f.fields[1])
	}

	// Empty ENV fails validation.
	if missing := f.missingRequired(); len(missing) != 1 || missing[0] != "ENV" {
		t.Errorf("expected ENV missing, got %v", missing)
	}

	// Fill ENV, leave CLI_ARGS empty.
	f.fields[0].input.SetValue("prod")
	if missing := f.missingRequired(); len(missing) != 0 {
		t.Errorf("no missing required expected, got %v", missing)
	}

	vars := f.buildVars()
	if v, ok := vars.Get("ENV"); !ok {
		t.Error("ENV not set in buildVars output")
	} else if v.Value != "prod" {
		t.Errorf("ENV value = %v, want \"prod\"", v.Value)
	}
	// Empty optional CLI_ARGS should be omitted so task's default applies.
	if _, ok := vars.Get("CLI_ARGS"); ok {
		t.Error("empty optional CLI_ARGS should not be set in buildVars")
	}

	// Session memory round-trip.
	got := f.values()
	if got["ENV"] != "prod" {
		t.Errorf("values()[ENV] = %q, want prod", got["ENV"])
	}
}

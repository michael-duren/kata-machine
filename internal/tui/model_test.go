package tui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/michael-duren/kata-machine/internal/katas"
	"github.com/michael-duren/kata-machine/internal/practice"
)

type env struct {
	root  string
	now   time.Time
	pass  map[string]bool
	fail  error
	runs  [][]string
	edits []string
}

func newEnv(t *testing.T) *env {
	return &env{root: filepath.Join(t.TempDir(), "practice"), now: time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC), pass: map[string]bool{}}
}

func (e *env) deps() Deps {
	return Deps{
		Root: e.root,
		Now:  func() time.Time { return e.now },
		Intn: func(n int) int { return n - 1 },
		Run: func(_ context.Context, _ string, out io.Writer, _ string, args ...string) error {
			e.runs = append(e.runs, args)
			if e.fail != nil {
				return e.fail
			}
			failed := false
			for _, a := range args {
				if pkg, ok := strings.CutPrefix(a, "./"); ok {
					if e.pass[pkg] {
						_, _ = fmt.Fprintf(out, "ok  \tpractice/%s\t0.001s\n", pkg)
					} else {
						_, _ = fmt.Fprintf(out, "--- FAIL: TestThing (0.00s)\n    %s_test.go:9: wrong answer\nFAIL\nFAIL\tpractice/%s\t0.001s\n", pkg, pkg)
						failed = true
					}
				}
			}
			if failed {
				return &exec.ExitError{}
			}
			return nil
		},
		Editor: func(path string) *exec.Cmd {
			e.edits = append(e.edits, path)
			return exec.Command("true")
		},
	}
}

func press(t *testing.T, m Model, keys ...string) (Model, tea.Cmd) {
	t.Helper()
	var cmd tea.Cmd
	for _, k := range keys {
		var next tea.Model
		code := rune(k[0])
		if len(k) > 1 {
			code = map[string]rune{"enter": tea.KeyEnter, "esc": tea.KeyEscape, "space": tea.KeySpace, "down": tea.KeyDown, "up": tea.KeyUp}[k]
		}
		msg := tea.KeyPressMsg{Code: code}
		if len(k) == 1 {
			msg.Text = k
		}
		next, cmd = m.Update(msg)
		m = next.(Model)
	}
	return m, cmd
}

func run(t *testing.T, m Model, cmd tea.Cmd) Model {
	t.Helper()
	if cmd == nil {
		t.Fatal("expected a command")
	}
	next, _ := m.Update(cmd())
	return next.(Model)
}

func view(m Model) string {
	return m.View().Content
}

func contains(t *testing.T, got string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(got, w) {
			t.Errorf("view missing %q:\n%s", w, got)
		}
	}
}

func TestPickerSelectAndDrill(t *testing.T) {
	e := newEnv(t)
	m := New(t.Context(), e.deps())
	if m.Init() == nil {
		t.Fatal("Init returned no tick")
	}
	all := katas.All()
	contains(t, view(m), "> [ ] "+all[0].ID, all[0].Section, "w warmup")
	m, _ = press(t, m, "space", "j", "k", "up", "j", "space", "j", "space", "space")
	contains(t, view(m), "[x] "+all[0].ID, "> [ ] "+all[2].ID)
	m, _ = press(t, m, "enter")
	if m.screen != drillScreen {
		t.Fatalf("enter did not start a drill; status %q", m.status)
	}
	contains(t, view(m), "drill  clock not started  0/2 passed", "· "+all[0].ID, "· "+all[1].ID, "press s or e", "s start clock")
	if m.ws.State.Drill.Variants != nil {
		t.Fatalf("picker drill used variants: %v", m.ws.State.Drill.Variants)
	}
	m, _ = press(t, m, "t")
	contains(t, view(m), "clock not started; press s")
	e.now = e.now.Add(time.Minute)
	m, _ = press(t, m, "s")
	contains(t, view(m), "drill  0s  0/2 passed", "clock started")
	e.now = e.now.Add(5 * time.Second)
	m, _ = press(t, m, "s")
	contains(t, view(m), "drill  5s")
	if _, err := os.Stat(filepath.Join(e.root, all[0].Pkg, all[0].Pkg+".go")); err != nil {
		t.Fatal("stub not written")
	}

	if err := os.WriteFile(filepath.Join(e.root, all[0].Pkg, all[0].Pkg+".go"), []byte("package x // mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m, _ = press(t, m, "esc", "enter")
	contains(t, view(m), "unfinished work in", "press y")
	m, _ = press(t, m, "n")
	if len(m.ws.State.Drill.Templates) != 2 || m.status != "kept the current drill" {
		t.Fatalf("n should keep the drill: %v %q", m.ws.State.Drill.Templates, m.status)
	}
	m, _ = press(t, m, "enter", "y")
	if got := m.ws.State.Drill.Templates; len(got) != 1 || got[0] != all[2].ID {
		t.Fatalf("drill with nothing selected = %v; want cursor template", got)
	}
}

func TestSectionSelectAndFocusWarmup(t *testing.T) {
	e := newEnv(t)
	m := New(t.Context(), e.deps())
	m, _ = press(t, m, "w")
	if m.screen != pickScreen || !strings.Contains(m.status, "no focus") {
		t.Fatalf("warmup without focus: screen %v status %q", m.screen, m.status)
	}
	m, _ = press(t, m, "d")
	if m.status != practice.ErrNoDrill.Error() {
		t.Fatalf("d without drill: %q", m.status)
	}
	first := katas.All()[0].Section
	m, _ = press(t, m, "s")
	for _, k := range katas.InSection(first) {
		if !m.selected[k.ID] {
			t.Fatalf("s did not select %s", k.ID)
		}
	}
	m, _ = press(t, m, "s")
	if m.selected[katas.InSection(first)[0].ID] {
		t.Fatal("second s did not clear the section")
	}
	m, _ = press(t, m, "f")
	contains(t, view(m), first+"  ★ focus", "focus: "+first)
	m, _ = press(t, m, "w")
	if got := len(m.ws.State.Drill.Templates); got != min(warmupSize, len(katas.InSection(first))) {
		t.Fatalf("warmup drilled %d templates", got)
	}
	vs, err := katas.InSection(first)[0].Variants()
	if err != nil || len(vs) == 0 {
		t.Fatalf("first template has no variants: %v", err)
	}
	contains(t, view(m), "just "+vs[len(vs)-1].Name)
	if got := m.ws.State.Drill.Variant(katas.InSection(first)[0].ID); got != vs[len(vs)-1].Name {
		t.Fatalf("warmup variant = %q", got)
	}
	m, _ = press(t, m, "esc", "f")
	if len(m.ws.State.Focus) != 0 {
		t.Fatalf("f did not toggle focus off: %v", m.ws.State.Focus)
	}
	back := New(t.Context(), e.deps())
	if back.screen != drillScreen {
		t.Fatal("reopening with a drill should land on the drill view")
	}
}

func TestDrillTestAndEdit(t *testing.T) {
	e := newEnv(t)
	ws, err := practice.Open(e.root)
	if err != nil {
		t.Fatal(err)
	}
	uf, _ := katas.Find("union-find")
	tr, _ := katas.Find("trie")
	if err := ws.Drill([]katas.Kata{uf, tr}, nil, true, e.now); err != nil {
		t.Fatal(err)
	}
	m := New(t.Context(), e.deps())
	m, _ = press(t, m, "?")
	contains(t, view(m), "## What it is for", "? guide")
	m, _ = press(t, m, "?")
	if m.guide != "" {
		t.Fatal("? did not close the guide")
	}
	m, _ = press(t, m, "?", "esc")
	if m.guide != "" || m.screen != drillScreen {
		t.Fatal("esc should close the guide first")
	}
	m, _ = press(t, m, "?", "j")
	if m.guide != "" {
		t.Fatal("moving should close the guide")
	}
	m, _ = press(t, m, "k")
	m, cmd := press(t, m, "e")
	if cmd == nil || m.ws.State.Drill.Started.IsZero() {
		t.Fatal("e did not start the clock and open the editor")
	}
	e.now = e.now.Add(time.Minute)
	m, _ = press(t, m, "p")
	contains(t, view(m), "1m0s (paused)", "clock paused; press p to resume", "p pause/resume")
	e.now = e.now.Add(10 * time.Minute)
	contains(t, view(m), "1m0s (paused)")
	m, _ = press(t, m, "p")
	contains(t, view(m), "drill  1m0s  ", "clock resumed")
	if strings.Contains(view(m), "(paused)") {
		t.Fatal("still shown as paused after resume")
	}
	e.now = e.now.Add(-time.Minute)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = next.(Model)
	next, cmd = m.Update(tickMsg(e.now))
	m = next.(Model)
	if cmd == nil {
		t.Fatal("tick did not reschedule")
	}

	e.now = e.now.Add(3 * time.Minute)
	e.pass["unionfind"] = true
	m, cmd = press(t, m, "t")
	if !m.testing {
		t.Fatal("not marked testing")
	}
	if blocked, _ := press(t, m, "j"); blocked.dcursor != 0 {
		t.Fatal("keys not blocked while testing")
	}
	m = run(t, m, cmd)
	contains(t, view(m), "✓ union-find", "3m0s  new best", "✗ trie", "wrong answer", "drill  3m0s  1/2 passed")
	if strings.Contains(view(m), "ok  \tpractice") {
		t.Fatal("passing output shown")
	}

	m, cmd = press(t, m, "j", "e")
	if cmd == nil {
		t.Fatal("e returned no command")
	}
	next, cmd = m.Update(editedMsg{id: "trie"})
	m = next.(Model)
	e.pass["trie"] = true
	e.now = e.now.Add(time.Minute)
	m = run(t, m, cmd)
	if got := strings.Join(e.runs[len(e.runs)-1], " "); got != "test -count=1 ./trie" {
		t.Fatalf("edit+test ran %q", got)
	}
	contains(t, view(m), "✓ trie", "1m0s  new best", "all templates passed", "(best 3m0s)")
	if m.output != nil {
		t.Fatalf("output kept after passing: %v", m.output)
	}

	next, _ = m.Update(editedMsg{id: "trie", err: errors.New("exit 1")})
	m = next.(Model)
	contains(t, view(m), "editor: exit 1")

	e.fail = errors.New("go missing")
	m, cmd = press(t, m, "t")
	m = run(t, m, cmd)
	contains(t, view(m), "go missing")

	m.deps.Editor = nil
	m, _ = press(t, m, "e")
	contains(t, view(m), "no editor configured")

	m.ws.State.Drill = nil
	m.deps.Editor = e.deps().Editor
	if m = m.start(); m.status != practice.ErrNoDrill.Error() {
		t.Fatalf("start without drill status = %q", m.status)
	}
	if _, cmd := press(t, m, "q"); cmd == nil {
		t.Fatal("q did not quit")
	}
}

func TestOpenError(t *testing.T) {
	e := newEnv(t)
	if err := os.MkdirAll(e.root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(e.root, "state.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := New(t.Context(), Deps{Root: e.root})
	contains(t, view(m), "state.json")
	m, _ = press(t, m, "j")
	if m.cursor != 0 {
		t.Fatal("keys handled without a workspace")
	}
	if _, cmd := press(t, m, "q"); cmd == nil {
		t.Fatal("q did not quit")
	}
}

func TestFailureLines(t *testing.T) {
	out := "=== RUN   TestA\nok  \tpractice/a\t0.1s\n\n--- FAIL: TestB\n    b_test.go:3: bad\nFAIL\n"
	got := failureLines(out)
	if len(got) != 2 || !strings.Contains(got[1], "bad") {
		t.Fatalf("failureLines = %q", got)
	}
	long := strings.Repeat("x\n", 20)
	if len(failureLines(long)) != outputRows {
		t.Fatal("output not capped")
	}
}

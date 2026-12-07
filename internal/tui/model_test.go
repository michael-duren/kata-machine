package tui

import (
	"errors"
	"strconv"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/michael-duren/kata-machine/internal/katas"
	"github.com/michael-duren/kata-machine/internal/practice"
)

func update(t *testing.T, m tea.Model, msg tea.Msg) (Model, tea.Cmd) {
	t.Helper()
	next, cmd := m.Update(msg)
	model, ok := next.(Model)
	if !ok {
		t.Fatalf("Update returned %T", next)
	}
	return model, cmd
}

func press(t *testing.T, m Model, keys ...tea.KeyPressMsg) Model {
	t.Helper()
	for _, k := range keys {
		m, _ = update(t, m, k)
	}
	return m
}

func key(r rune) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: r, Text: string(r)}
}

var space = tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}

func selectedIDs(m Model) []string {
	var out []string
	for i, s := range m.selected {
		if s {
			out = append(out, m.items[i].ID)
		}
	}
	return out
}

func TestQuit(t *testing.T) {
	for _, k := range []tea.KeyPressMsg{key('q'), {Code: tea.KeyEscape}, {Code: 'c', Mod: tea.ModCtrl}} {
		_, cmd := New(nil).Update(k)
		if cmd == nil {
			t.Fatalf("%s produced no command", k.String())
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Fatalf("%s: expected quit message", k.String())
		}
	}
}

func TestInitialView(t *testing.T) {
	m := New(nil)
	if m.Init() != nil {
		t.Fatal("Init should start no command")
	}
	view := m.View().Content
	first := katas.All()[0]
	for _, want := range []string{"0/" + strconv.Itoa(len(katas.All())) + " selected", "hints on", first.Category, "> [ ] " + first.ID, "enter create"} {
		if !strings.Contains(view, want) {
			t.Errorf("view missing %q:\n%s", want, view)
		}
	}
}

func TestMoveAndSelect(t *testing.T) {
	m := press(t, New(nil), key('k'), space, key('j'), key('j'), space)
	all := katas.All()
	got := selectedIDs(m)
	if len(got) != 2 || got[0] != all[0].ID || got[1] != all[2].ID {
		t.Fatalf("selected = %v", got)
	}
	m = press(t, m, key('G'))
	if m.cursor != len(all)-1 {
		t.Fatalf("G cursor = %d", m.cursor)
	}
	m = press(t, m, key('j'))
	if m.cursor != len(all)-1 {
		t.Fatalf("cursor moved past end: %d", m.cursor)
	}
	m = press(t, m, key('g'), key('x'))
	if m.selected[0] {
		t.Fatal("x did not toggle the first kata off")
	}
}

func TestCategoryAndAll(t *testing.T) {
	m := press(t, New(nil), key('c'))
	want := katas.InCategory(katas.All()[0].Category)
	if got := selectedIDs(m); len(got) != len(want) {
		t.Fatalf("category select = %v; want %d katas", got, len(want))
	}
	m = press(t, m, key('c'))
	if got := selectedIDs(m); len(got) != 0 {
		t.Fatalf("second c should clear the category: %v", got)
	}
	m = press(t, m, key('a'))
	if got := selectedIDs(m); len(got) != len(katas.All()) {
		t.Fatalf("a selected %d", len(got))
	}
	m = press(t, m, key('a'))
	if got := selectedIDs(m); len(got) != 0 {
		t.Fatalf("second a should clear: %v", got)
	}
}

func TestCreate(t *testing.T) {
	var gotKatas []katas.Kata
	var gotHints bool
	m := New(func(ks []katas.Kata, hints bool) (practice.Day, error) {
		gotKatas, gotHints = ks, hints
		return practice.Day{Number: 4, Dir: "practice/day4", Katas: []string{ks[0].ID}}, nil
	})
	m, cmd := update(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd != nil || !strings.Contains(m.status, "Nothing selected") {
		t.Fatalf("enter with nothing selected: cmd=%v status=%q", cmd, m.status)
	}
	m = press(t, m, space, key('h'))
	m, cmd = update(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("enter produced no command")
	}
	m, _ = update(t, m, cmd())
	if len(gotKatas) != 1 || gotKatas[0].ID != katas.All()[0].ID || gotHints {
		t.Fatalf("create got %v hints=%v", gotKatas, gotHints)
	}
	if !strings.Contains(m.status, "Created day 4") || len(selectedIDs(m)) != 0 {
		t.Fatalf("status=%q selected=%v", m.status, selectedIDs(m))
	}
	if !strings.Contains(m.View().Content, "hints off") {
		t.Fatal("view does not show hints off")
	}
}

func TestCreateFailure(t *testing.T) {
	m := New(func([]katas.Kata, bool) (practice.Day, error) { return practice.Day{}, errors.New("disk full") })
	m = press(t, m, space)
	m, cmd := update(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})
	m, _ = update(t, m, cmd())
	if m.status != "Error: disk full" || len(selectedIDs(m)) != 1 {
		t.Fatalf("status=%q selected=%v", m.status, selectedIDs(m))
	}
	unavailable := press(t, New(nil), space)
	unavailable, cmd = update(t, unavailable, tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd != nil || !strings.Contains(unavailable.status, "not available") {
		t.Fatalf("nil create: cmd=%v status=%q", cmd, unavailable.status)
	}
}

func TestWindowClipsAndScrolls(t *testing.T) {
	m, cmd := update(t, New(nil), tea.WindowSizeMsg{Width: 30, Height: 12})
	if cmd != nil || m.width != 30 || m.height != 12 {
		t.Fatalf("model size = %dx%d", m.width, m.height)
	}
	m = press(t, m, key('G'))
	lines := strings.Split(strings.TrimSuffix(m.View().Content, "\n"), "\n")
	if len(lines) > 12 {
		t.Fatalf("view has %d lines for height 12", len(lines))
	}
	found := false
	for _, line := range lines {
		if len([]rune(line)) > 30 {
			t.Fatalf("line %q exceeds width", line)
		}
		if strings.HasPrefix(line, "> ") {
			found = true
		}
	}
	if !found {
		t.Fatalf("cursor not visible after scrolling:\n%s", m.View().Content)
	}
	m, _ = update(t, m, tea.WindowSizeMsg{Width: -1, Height: -1})
	if m.width != 0 || m.height != 0 {
		t.Fatalf("negative size kept: %dx%d", m.width, m.height)
	}
}

func TestUnrelatedMessage(t *testing.T) {
	type other struct{}
	before := New(nil)
	after, cmd := update(t, before, other{})
	if cmd != nil || after.View().Content != before.View().Content {
		t.Fatal("unrelated message changed state")
	}
	after, cmd = update(t, before, key('z'))
	if cmd != nil || after.View().Content != before.View().Content {
		t.Fatal("unbound key changed state")
	}
}

// Package tui implements the terminal interface: a template picker with focus marks, and the current drill with timing.
package tui

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"os/exec"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/michael-duren/kata-machine/internal/katas"
	"github.com/michael-duren/kata-machine/internal/practice"
)

const (
	pickHelp   = "j/k move  space select  s section  f focus  w warmup  enter drill  d drill view  q quit"
	drillHelp  = "j/k move  ? guide  s start clock  p pause/resume  e edit+test (starts clock)  t test all  esc picker  q quit"
	outputRows = 6
	warmupSize = 2
)

// Deps are the outside-world hooks the model needs; Intn(n) picks a warm-up variant index below n.
type Deps struct {
	Root   string
	Run    practice.Runner
	Now    func() time.Time
	Editor func(path string) *exec.Cmd
	Intn   func(int) int
}

type screen int

const (
	pickScreen screen = iota
	drillScreen
)

type tickMsg time.Time

type testedMsg struct {
	passed map[string]bool
	output string
	err    error
}

type editedMsg struct {
	id  string
	err error
}

// Model is the TUI state; construct it with New.
type Model struct {
	ctx      context.Context
	deps     Deps
	ws       *practice.Workspace
	all      []katas.Kata
	selected map[string]bool
	screen   screen
	cursor   int
	dcursor  int
	status   string
	output   []string
	testing  bool
	guide    string
	pending  []katas.Kata
	one      bool
	width    int
}

// New opens the workspace under deps.Root, starting on the drill view if a drill exists.
func New(ctx context.Context, deps Deps) Model {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	if deps.Run == nil {
		deps.Run = practice.Exec
	}
	if deps.Intn == nil {
		deps.Intn = rand.IntN
	}
	m := Model{ctx: ctx, deps: deps, all: katas.All(), selected: map[string]bool{}}
	ws, err := practice.Open(deps.Root)
	if err != nil {
		m.status = err.Error()
		return m
	}
	m.ws = ws
	if ws.State.Drill != nil {
		m.screen = drillScreen
	}
	return m
}

// Init starts the clock.
func (m Model) Init() tea.Cmd {
	return tick()
}

func tick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}

// Update handles keys, the clock, editor exits, and test results.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
	case tickMsg:
		return m, tick()
	case editedMsg:
		if msg.err != nil {
			m.status = "editor: " + msg.err.Error()
			return m, nil
		}
		return m.test([]string{msg.id})
	case testedMsg:
		return m.tested(msg), nil
	case tea.KeyPressMsg:
		return m.key(msg.String())
	}
	return m, nil
}

func (m Model) key(k string) (tea.Model, tea.Cmd) {
	if k == "q" || k == "ctrl+c" {
		return m, tea.Quit
	}
	if m.ws == nil || m.testing {
		return m, nil
	}
	if m.screen == drillScreen {
		return m.drillKey(k)
	}
	return m.pickKey(k)
}

func (m Model) pickKey(k string) (tea.Model, tea.Cmd) {
	if m.pending != nil {
		ks := m.pending
		m.pending = nil
		if k == "y" {
			return m.replace(ks), nil
		}
		m.status = "kept the current drill"
		return m, nil
	}
	cur := m.all[m.cursor]
	switch k {
	case "j", "down":
		m.cursor = min(m.cursor+1, len(m.all)-1)
	case "k", "up":
		m.cursor = max(m.cursor-1, 0)
	case "space", " ":
		m.selected[cur.ID] = !m.selected[cur.ID]
	case "s":
		section := katas.InSection(cur.Section)
		on := !slices.ContainsFunc(section, func(k katas.Kata) bool { return m.selected[k.ID] })
		for _, k := range section {
			m.selected[k.ID] = on
		}
	case "f":
		focus := slices.Clone(m.ws.State.Focus)
		if i := slices.Index(focus, cur.Section); i >= 0 {
			focus = slices.Delete(focus, i, i+1)
		} else {
			focus = append(focus, cur.Section)
		}
		m.status = "focus: " + strings.Join(focus, ", ")
		if err := m.ws.SetFocus(focus); err != nil {
			m.status = err.Error()
		}
	case "w":
		plan, err := m.ws.Warmup(practice.WarmupRequest{Count: warmupSize})
		if err != nil {
			m.status = err.Error()
			return m, nil
		}
		return m.drill(plan.Katas, true), nil
	case "enter":
		var ks []katas.Kata
		for _, k := range m.all {
			if m.selected[k.ID] {
				ks = append(ks, k)
			}
		}
		if len(ks) == 0 {
			ks = []katas.Kata{cur}
		}
		return m.drill(ks, false), nil
	case "d":
		if m.ws.State.Drill == nil {
			m.status = practice.ErrNoDrill.Error()
			return m, nil
		}
		m.screen = drillScreen
	}
	return m, nil
}

func (m Model) drill(ks []katas.Kata, one bool) Model {
	m.one = one
	if edited, err := m.ws.Unfinished(); err != nil {
		if errors.Is(err, practice.ErrUnfinished) {
			m.pending = ks
			m.status = fmt.Sprintf("unfinished work in %s; press y to replace it, any other key to keep it",
				strings.Join(edited, ", "))
			return m
		}
		m.status = err.Error()
		return m
	}
	return m.replace(ks)
}

func (m Model) replace(ks []katas.Kata) Model {
	var variants map[string]string
	if m.one {
		var err error
		if variants, err = practice.RandomVariants(ks, m.deps.Intn); err != nil {
			m.status = err.Error()
			return m
		}
	}
	if err := m.ws.Drill(ks, variants, true, m.deps.Now()); err != nil {
		m.status = err.Error()
		return m
	}
	m.selected = map[string]bool{}
	m.screen, m.dcursor, m.output = drillScreen, 0, nil
	m.status = fmt.Sprintf("drill: %d templates in %s; press s or e to start the clock", len(ks), m.ws.Root)
	return m
}

func (m Model) drillKey(k string) (tea.Model, tea.Cmd) {
	ids := m.ws.State.Drill.Templates
	switch k {
	case "j", "down":
		m.dcursor, m.guide = min(m.dcursor+1, len(ids)-1), ""
	case "k", "up":
		m.dcursor, m.guide = max(m.dcursor-1, 0), ""
	case "esc":
		if m.guide != "" {
			m.guide = ""
			return m, nil
		}
		m.screen = pickScreen
	case "?":
		if m.guide != "" {
			m.guide = ""
			return m, nil
		}
		k, _ := katas.Find(ids[m.dcursor])
		g, err := k.Guide()
		if err != nil {
			m.status = err.Error()
			return m, nil
		}
		m.guide = string(g)
	case "s":
		m = m.start()
	case "p":
		m = m.togglePause()
	case "t":
		if m.ws.State.Drill.Started.IsZero() {
			m.status = "clock not started; press s"
			return m, nil
		}
		return m.test(nil)
	case "e", "enter":
		if m.deps.Editor == nil {
			m.status = "no editor configured"
			return m, nil
		}
		if m = m.start(); m.ws.State.Drill.Started.IsZero() {
			return m, nil
		}
		id := ids[m.dcursor]
		k, _ := katas.Find(id)
		path := m.ws.Dir(k) + "/" + k.Pkg + ".go"
		return m, tea.ExecProcess(m.deps.Editor(path), func(err error) tea.Msg { return editedMsg{id: id, err: err} })
	}
	return m, nil
}

func (m Model) start() Model {
	running, err := m.ws.Start(m.deps.Now())
	switch {
	case err != nil:
		m.status = err.Error()
	case !running:
		m.status = "clock started"
	}
	return m
}

func (m Model) togglePause() Model {
	now := m.deps.Now()
	if !m.ws.State.Drill.Paused.IsZero() {
		if _, err := m.ws.Resume(now); err != nil {
			m.status = err.Error()
			return m
		}
		m.status = "clock resumed"
		return m
	}
	if _, err := m.ws.Pause(now); err != nil {
		m.status = err.Error()
		return m
	}
	m.status = "clock paused; press p to resume"
	return m
}

func (m Model) test(ids []string) (tea.Model, tea.Cmd) {
	m.testing = true
	m.status = "testing…"
	ws, run, ctx := m.ws, m.deps.Run, m.ctx
	return m, func() tea.Msg {
		var buf bytes.Buffer
		passed, err := ws.RunTests(ctx, run, &buf, ids, false)
		return testedMsg{passed: passed, output: buf.String(), err: err}
	}
}

func (m Model) tested(msg testedMsg) Model {
	m.testing = false
	if msg.err != nil {
		m.status = msg.err.Error()
		return m
	}
	rep, err := m.ws.Record(msg.passed, m.deps.Now())
	if err != nil {
		m.status = err.Error()
		return m
	}
	m.output = nil
	if slices.ContainsFunc(rep.Results, func(r practice.Result) bool { return !r.Passed }) {
		m.output = failureLines(msg.output)
	}
	m.status = strings.TrimRight(rep.Summary(), "\n")
	return m
}

func failureLines(out string) []string {
	var keep []string
	for _, l := range strings.Split(out, "\n") {
		t := strings.TrimSpace(l)
		if t == "" || strings.HasPrefix(t, "ok ") || t == "FAIL" || strings.HasPrefix(t, "=== RUN") {
			continue
		}
		keep = append(keep, l)
	}
	return keep[:min(len(keep), outputRows)]
}

// View renders the current screen.
func (m Model) View() tea.View {
	var b strings.Builder
	b.WriteString("kata-machine\n\n")
	switch {
	case m.ws == nil:
	case m.screen == drillScreen:
		m.drillView(&b)
	default:
		m.pickView(&b)
	}
	if m.status != "" {
		b.WriteString("\n" + m.status + "\n")
	}
	for _, l := range m.output {
		b.WriteString("  " + l + "\n")
	}
	help := pickHelp
	if m.screen == drillScreen {
		help = drillHelp
	}
	b.WriteString("\n" + help + "\n")
	return tea.NewView(b.String())
}

func (m Model) pickView(b *strings.Builder) {
	section := ""
	for i, k := range m.all {
		if k.Section != section {
			section = k.Section
			mark := ""
			if slices.Contains(m.ws.State.Focus, section) {
				mark = "  ★ focus"
			}
			fmt.Fprintf(b, "%s%s\n", section, mark)
		}
		cursor, sel := "  ", "[ ]"
		if i == m.cursor {
			cursor = "> "
		}
		if m.selected[k.ID] {
			sel = "[x]"
		}
		fmt.Fprintf(b, "%s%s %-18s %s%s\n", cursor, sel, k.ID, k.Title, best(m.ws, k.ID))
	}
}

func (m Model) drillView(b *strings.Builder) {
	d := m.ws.State.Drill
	clock := "clock not started"
	if !d.Started.IsZero() {
		clock = d.Elapsed(m.deps.Now()).Round(time.Second).String()
	}
	if !d.Paused.IsZero() {
		clock += " (paused)"
	}
	fmt.Fprintf(b, "drill  %s  %d/%d passed\n\n", clock, len(d.Solved), len(d.Templates))
	for i, id := range d.Templates {
		cursor, mark := "  ", "·"
		if i == m.dcursor {
			cursor = "> "
		}
		if _, ok := d.Solved[id]; ok {
			mark = "✓"
		}
		k, _ := katas.Find(id)
		title := k.Title
		if v := d.Variant(id); v != "" {
			title = "just " + v
		}
		fmt.Fprintf(b, "%s%s %-18s %s%s\n", cursor, mark, id, title, best(m.ws, d.Label(id)))
	}
	if m.guide != "" {
		b.WriteString("\n" + m.guide)
	}
}

func best(ws *practice.Workspace, id string) string {
	if r, ok := ws.State.History[id]; ok && r.Best > 0 {
		return fmt.Sprintf("  (best %s)", r.Best.Round(time.Second))
	}
	return ""
}

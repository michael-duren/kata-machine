// Package tui implements the application's terminal interface: a kata picker that creates practice days.
package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/michael-duren/kata-machine/internal/katas"
	"github.com/michael-duren/kata-machine/internal/practice"
)

const (
	help       = "j/k move  space pick  c category  a all  h hints  enter create  q quit"
	chromeRows = 4
)

// CreateFunc writes a practice day for the chosen katas; hints keeps "Template:" notes in the stubs.
type CreateFunc func(ks []katas.Kata, hints bool) (practice.Day, error)

type createdMsg struct {
	day practice.Day
	err error
}

// Model is the picker state; construct it with New.
type Model struct {
	items    []katas.Kata
	selected []bool
	cursor   int
	hints    bool
	create   CreateFunc
	status   string
	width    int
	height   int
}

// New returns a picker over every kata that calls create when the user confirms a selection.
func New(create CreateFunc) Model {
	items := katas.All()
	return Model{
		items:    items,
		selected: make([]bool, len(items)),
		hints:    true,
		create:   create,
		status:   "Pick katas for today's session.",
	}
}

// Init starts no commands.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update applies msg and returns the next model and command.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		return m.key(msg.String())
	case tea.WindowSizeMsg:
		m.width, m.height = max(msg.Width, 0), max(msg.Height, 0)
	case createdMsg:
		if msg.err != nil {
			m.status = "Error: " + msg.err.Error()
			break
		}
		m.status = fmt.Sprintf("Created day %d (%d katas) in %s. Run: kata-machine test", msg.day.Number, len(msg.day.Katas), msg.day.Dir)
		m.selected = make([]bool, len(m.items))
	}
	return m, nil
}

func (m Model) key(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "q", "esc", "ctrl+c":
		return m, tea.Quit
	case "down", "j":
		m.cursor = min(m.cursor+1, len(m.items)-1)
	case "up", "k":
		m.cursor = max(m.cursor-1, 0)
	case "g", "home":
		m.cursor = 0
	case "G", "end":
		m.cursor = len(m.items) - 1
	case "space", "x":
		m.selected[m.cursor] = !m.selected[m.cursor]
	case "c":
		m.toggle(func(k katas.Kata) bool { return k.Category == m.items[m.cursor].Category })
	case "a":
		m.toggle(func(katas.Kata) bool { return true })
	case "h":
		m.hints = !m.hints
	case "enter":
		return m.confirm()
	}
	return m, nil
}

func (m *Model) toggle(match func(katas.Kata) bool) {
	all := true
	for i, k := range m.items {
		if match(k) && !m.selected[i] {
			all = false
		}
	}
	for i, k := range m.items {
		if match(k) {
			m.selected[i] = !all
		}
	}
}

func (m Model) confirm() (tea.Model, tea.Cmd) {
	var chosen []katas.Kata
	for i, k := range m.items {
		if m.selected[i] {
			chosen = append(chosen, k)
		}
	}
	if len(chosen) == 0 {
		m.status = "Nothing selected: press space to pick a kata, c for a category, a for all."
		return m, nil
	}
	if m.create == nil {
		m.status = "Creating days is not available."
		return m, nil
	}
	create, hints := m.create, m.hints
	m.status = fmt.Sprintf("Creating day with %d katas...", len(chosen))
	return m, func() tea.Msg {
		day, err := create(chosen, hints)
		return createdMsg{day: day, err: err}
	}
}

// View renders the kata list around the cursor plus status and key help, clipped to the window.
func (m Model) View() tea.View {
	lines, cursorLine := m.listLines()
	if m.height > chromeRows {
		visible := m.height - chromeRows
		start := min(max(cursorLine-visible/2, 0), max(len(lines)-visible, 0))
		lines = lines[start:min(start+visible, len(lines))]
	}
	count := 0
	for _, s := range m.selected {
		if s {
			count++
		}
	}
	hints := "on"
	if !m.hints {
		hints = "off"
	}
	header := fmt.Sprintf("kata-machine  %d/%d selected  hints %s", count, len(m.items), hints)
	out := append([]string{header, ""}, lines...)
	out = append(out, m.status, help)
	if m.width > 0 {
		for i, line := range out {
			if r := []rune(line); len(r) > m.width {
				out[i] = string(r[:m.width])
			}
		}
	}
	return tea.NewView(strings.Join(out, "\n") + "\n")
}

func (m Model) listLines() ([]string, int) {
	var lines []string
	cursorLine := 0
	category := ""
	for i, k := range m.items {
		if k.Category != category {
			category = k.Category
			lines = append(lines, category)
		}
		pointer, box := "  ", "[ ]"
		if i == m.cursor {
			pointer = "> "
			cursorLine = len(lines)
		}
		if m.selected[i] {
			box = "[x]"
		}
		lines = append(lines, fmt.Sprintf("%s%s %-20s %s", pointer, box, k.ID, k.Title))
	}
	return lines, cursorLine
}

// Package teakit provides shared Bubble Tea components with one set of key
// conventions for terminal tools.
package teakit

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// Decision is the answer to the leave question. Pending means unanswered.
type Decision int

const (
	Pending Decision = iota
	Stay
	Leave
	Interrupt
)

// LeaveConfig supplies wording for the default view and extra answer keys.
// Hint replaces the default key line. StayKeys and LeaveKeys hold exact
// tea.Key names (for example "y" or "q"); anything else is left alone for
// the host. Built-ins always win.
type LeaveConfig struct {
	Title      string
	Body       string
	StayLabel  string
	LeaveLabel string
	Hint       string
	StayKeys   []string
	LeaveKeys  []string
}

// LeaveModel is an embeddable leave question. It never quits the program;
// the owner reads Decision and decides what follows.
type LeaveModel struct {
	cfg      LeaveConfig
	cursor   int
	decision Decision
}

// NewLeave returns a question starting on the stay option.
func NewLeave(cfg LeaveConfig) LeaveModel {
	cfg.StayLabel, cfg.LeaveLabel = cmp.Or(cfg.StayLabel, "Stay"), cmp.Or(cfg.LeaveLabel, "Leave")
	cfg.Hint = cmp.Or(cfg.Hint, "↑/↓ k/j move · 1/2 or enter choose · esc leave")
	cfg.StayKeys = slices.Clone(cfg.StayKeys)
	cfg.LeaveKeys = slices.Clone(cfg.LeaveKeys)
	return LeaveModel{cfg: cfg}
}

// Init performs no I/O.
func (m LeaveModel) Init() tea.Cmd { return nil }

// Update answers Esc with Leave, Ctrl+C with Interrupt, and Enter or a number
// with its option. q and Q leave as Esc does unless StayKeys holds them.
func (m LeaveModel) Update(msg tea.Msg) (LeaveModel, tea.Cmd) {
	if m.decision != Pending {
		return m, nil
	}
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m, nil
	}
	switch name := key.String(); name {
	case "ctrl+c":
		m.decision = Interrupt
	case "esc", "2":
		m.decision = Leave
	case "1":
		m.decision = Stay
	case "enter":
		if m.cursor == 0 {
			m.decision = Stay
		} else {
			m.decision = Leave
		}
	case "up", "k":
		m.cursor = 0
	case "down", "j":
		m.cursor = 1
	default:
		switch {
		case slices.Contains(m.cfg.StayKeys, name):
			m.decision = Stay
		case slices.Contains(m.cfg.LeaveKeys, name), name == "q" || name == "Q":
			m.decision = Leave
		}
	}
	return m, nil
}

// View renders title, body, and a numbered two-option list. The first
// option always stays.
func (m LeaveModel) View() string {
	var rows []string
	if m.cfg.Title != "" {
		rows = append(rows, Header.Render(Warning.Render(m.cfg.Title)))
	}
	if m.cfg.Body != "" {
		rows = append(rows, m.cfg.Body)
	}
	if len(rows) > 0 {
		rows = append(rows, "")
	}
	for i, label := range [...]string{m.cfg.StayLabel, m.cfg.LeaveLabel} {
		row := fmt.Sprintf("  %d. %s", i+1, label)
		if i == m.cursor {
			row = Focus.Render(">" + row[1:])
		}
		rows = append(rows, row)
	}
	return strings.Join(append(rows, "", Muted.Render(m.cfg.Hint)), "\n")
}

// Cursor returns the highlighted option's zero-based index: 0 for stay, 1 for
// leave. A host that draws its own question can use it to show what Enter does.
func (m LeaveModel) Cursor() int { return m.cursor }

// Decision reports the answer, or Pending while unanswered.
func (m LeaveModel) Decision() Decision { return m.decision }

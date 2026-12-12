package teakit

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
)

// MultiSelect is a question with numbered options, one per line, that takes
// any number of them. n is refused where it would uncheck a prerequisite of a
// read-only checked row. Use it as a Step's Screen; after the step, Checked is
// the answer.
type MultiSelect struct {
	Title string
	// Body is the explanation under the title; nil for none.
	Body    func(width int) string
	Options []Option
	// After draws separators after the last option.
	After []string
	// JumpDepth is the depth left and right jump between, counting unnamed groups;
	// 0 means root groups.
	JumpDepth int
	// Checked has one entry per option in input order, set in place. Opening
	// or submitting does not repair it.
	Checked []bool
	// Origins records which options were checked directly and which
	// automatically, in input order, set in place. Checked seeds the
	// showing; an already checked row with no origin is direct.
	Origins []CheckOrigin
	// LockDependencies refuses to uncheck a required option instead of
	// cascading the removal to its dependents.
	LockDependencies bool
	// Accept, when set, checks the answer on submission, enter's or a
	// container's. Its error is shown under the options until the next key.
	Accept func(checked []bool) error
	Cursor int
	Hint   string
	// Search, when set, is the placeholder of a search box above the options,
	// which narrows them by their label, note, Keywords, and groups, as a
	// container's search box does. The focus starts in it.
	Search string
	// SearchHint replaces Hint while the search box has the focus.
	SearchHint string

	listState
	hidden      []bool // the options a container's search hides; nil for none
	outerSubmit bool   // a container's Submit item submits it; enter does what space does
	contained   bool   // a container checks it on submission, so enter does not
}

func (m *MultiSelect) list() list {
	return list{listState: &m.listState, options: m.Options, after: m.After, cursor: &m.Cursor,
		search: m.Search, depth: m.JumpDepth, hidden: m.hidden,
		checks: &checkList{checked: m.Checked, origins: &m.Origins, lock: m.LockDependencies, accept: m.Accept}}
}

func (m *MultiSelect) start() {
	m.outerSubmit, m.contained = false, false
	m.list().start()
}

func (m *MultiSelect) resize(int)                   {}
func (m *MultiSelect) edit(msg tea.Msg) tea.Cmd     { return m.list().edit(msg) }
func (m *MultiSelect) entering() bool               { return m.list().entering() }
func (m *MultiSelect) loses() bool                  { return false }
func (m *MultiSelect) land(last bool)               { m.list().land(last) }
func (m *MultiSelect) seeks() bool                  { return m.Search != "" }
func (m *MultiSelect) items(w int, f bool) paneRows { return m.list().items(w, f) }

func (m *MultiSelect) hold(held bool)               { m.outerSubmit, m.contained = held, true }
func (m *MultiSelect) reviewed(*Group) []reviewPage { return nil }
func (m *MultiSelect) accepted() bool               { return m.list().accepted() }
func (m *MultiSelect) linked() Page                 { return nil }
func (m *MultiSelect) opened() (Screen, func())     { return nil, nil }
func (m *MultiSelect) held() string                 { return fmt.Sprint(m.Checked) }

func (m *MultiSelect) tally(widest bool) tally { return checkTally(m.Options, m.Checked, widest) }

func (m *MultiSelect) narrow(qs []query) (int, bool) {
	m.hidden = hide(m.Options, qs)
	return reach(m.Options, qs)
}

// checkTally counts the options shown and those checked, or that can be.
func checkTally(options []Option, checked []bool, widest bool) tally {
	var t tally
	for i, o := range options {
		if !o.Excluded {
			t.total++
			if widest || checked[i] {
				t.checked++
			}
		}
	}
	return t
}

func (m *MultiSelect) press(msg tea.KeyPressMsg, e edges, room func() int) (outcome, tea.Cmd) {
	l := m.list()
	if l.find.open {
		return l.pressBox(msg, e)
	}
	if msg.String() == "enter" && m.outerSubmit || msg.String() == "x" {
		msg = tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}
	}
	r := l.press(msg, e, room)
	if r.entered && (m.contained || l.accepted()) {
		return answered, nil
	}
	return r.out, r.cmd
}

func (m *MultiSelect) chrome() chrome {
	hint := m.Hint
	if m.find.open && m.SearchHint != "" {
		hint = m.SearchHint
	}
	return chrome{title: m.Title, body: m.Body, hint: hint, message: m.message, keepEmpty: true}
}

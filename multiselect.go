package teakit

import tea "charm.land/bubbletea/v2"

// MultiSelect is a question with numbered options, one per line, that takes
// any number of them. Space checks or unchecks the option at the cursor, a
// number only moves there, and enter answers. Use it as a Step's Screen;
// after the step, Checked is the answer. Left and right jump between groups.
// Options that do not fit the terminal scroll with the cursor.
type MultiSelect struct {
	Title string
	// Body is the explanation under the title; nil for none.
	Body    func(width int) string
	Options []Option
	// After draws separators after the last option.
	After []string
	// JumpDepth is the depth Left/Right jump between; 0 means root groups.
	JumpDepth int
	// Checked has one entry per option in input order, set in place.
	Checked []bool
	// Accept, when set, checks the answer on enter. Its error is shown under
	// the options until the next key.
	Accept func(checked []bool) error
	Cursor int
	Hint   string

	typed   string // the first digit of a two-digit option number
	invalid string // why Accept rejected the answer
}

func (m *MultiSelect) start()               { m.invalid = "" }
func (m *MultiSelect) resize(int)           {}
func (m *MultiSelect) edit(tea.Msg) tea.Cmd { return nil }
func (m *MultiSelect) typing() bool         { return false }
func (m *MultiSelect) loses() bool          { return false }

func (m *MultiSelect) press(msg tea.KeyPressMsg, back bool, _ func() int) (outcome, tea.Cmd) {
	key := msg.String()
	if out := paneEdge(key, back); out != kept {
		return out, nil
	}
	m.invalid = ""
	optionsTree(m.Options, false).navigate(key, &m.Cursor, &m.typed, m.JumpDepth)
	switch {
	case key == "enter" && m.accepted():
		return answered, nil
	case key == "space" && len(m.Options) > 0:
		m.Checked[m.Cursor] = !m.Checked[m.Cursor]
	}
	return kept, nil
}

// accepted runs Accept on the answer and keeps why it was rejected.
func (m *MultiSelect) accepted() bool {
	if m.Accept == nil {
		return true
	}
	if err := m.Accept(m.Checked); err != nil {
		m.invalid = err.Error()
		return false
	}
	return true
}

func (m *MultiSelect) chrome() chrome {
	return chrome{title: m.Title, body: m.Body, hint: m.Hint, message: m.invalid, keepEmpty: true}
}

func (m *MultiSelect) items(width int) paneRows {
	l := optionList{options: m.Options, after: m.After, checked: m.Checked, cursor: m.Cursor}
	return l.items(width)
}

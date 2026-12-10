package teakit

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// MultiSelect is a question with numbered options, one per line, that takes
// any number of them. Space checks or unchecks the option at the cursor, a
// number only moves there, and enter answers. Use it as a Step's Screen;
// after the step, Checked is the answer. PgUp and PgDn jump between groups,
// or move a page without them.
// a checks every option that is not read-only, and n clears direct choices.
// Options that do not fit the terminal scroll with the cursor.
type MultiSelect struct {
	Title string
	// Body is the explanation under the title; nil for none.
	Body    func(width int) string
	Options []Option
	// After draws separators after the last option.
	After []string
	// JumpDepth is the depth PgUp/PgDn jump between; 0 means root groups.
	JumpDepth int
	// Checked has one entry per option in input order, set in place.
	Checked []bool
	// Origins records direct and retained automatic choices in input order,
	// set in place. Checked seeds the showing; an already checked row with no
	// origin is direct.
	Origins []CheckOrigin
	// LockDependencies refuses to uncheck a required option instead of
	// cascading the removal to its dependents.
	LockDependencies bool
	// Accept, when set, checks the answer on enter. Its error is shown under
	// the options until the next key.
	Accept func(checked []bool) error
	Cursor int
	Hint   string

	typed       string // the first digit of a two-digit option number
	message     message
	hidden      []bool // the options a search hides; nil for none
	outerSubmit bool   // a container's Submit item submits it; enter does what space does
}

func (m *MultiSelect) tree() groupTree { return optionsTree(shown(m.Options, m.hidden), false) }

func (m *MultiSelect) start() {
	m.message, m.outerSubmit = message{}, false
	m.Cursor = m.tree().visibleFocus(m.Cursor)
	if len(m.Origins) != len(m.Options) {
		origins := make([]CheckOrigin, len(m.Options))
		copy(origins, m.Origins)
		m.Origins = origins
	}
	for i, o := range m.Options {
		if o.Excluded {
			continue
		}
		if !m.Checked[i] {
			m.Origins[i] = CheckOrigin{}
		} else if m.Origins[i] == (CheckOrigin{}) {
			m.Origins[i].Direct = true
		}
	}
}

func (m *MultiSelect) resize(int)           {}
func (m *MultiSelect) edit(tea.Msg) tea.Cmd { return nil }
func (m *MultiSelect) entering() bool       { return false }
func (m *MultiSelect) loses() bool          { return false }

func (m *MultiSelect) land(last bool) { m.Cursor = m.tree().end(last, m.Cursor) }

func (m *MultiSelect) press(msg tea.KeyPressMsg, e edges, room func() int) (outcome, tea.Cmd) {
	key := msg.String()
	if out := paneEdge(key, e); out != kept {
		return out, nil
	}
	m.message = message{}
	if key == "enter" && m.outerSubmit {
		key = "space"
	}
	tree := m.tree()
	m.Cursor = tree.visibleFocus(m.Cursor)
	if out := listEdge(key, e, slices.Index(tree.stops, m.Cursor), len(tree.stops)); out != kept {
		return out, nil
	}
	page := 0
	if groupDirection(key) != 0 {
		page = pageSize(room())
	}
	tree.navigate(key, &m.Cursor, &m.typed, m.JumpDepth, page)
	switch {
	case key == "enter" && m.accepted():
		return answered, nil
	case key == "space" && len(tree.stops) > 0, key == "a", key == "n":
		m.changeChecks(key)
	}
	return kept, nil
}

func (m *MultiSelect) changeChecks(key string) {
	i := m.Cursor
	if key == "space" && m.Options[i].ReadOnly != "" {
		m.message = message{Error, m.Options[i].ReadOnly}
		return
	}
	if err := checkOrder(m.Options); err != nil {
		m.message = message{Error, err.Error()}
		return
	}
	p := copyChecks(m.Checked, m.Origins)
	var err error
	switch key {
	case "a":
		for j, o := range m.Options {
			if !o.Excluded && o.ReadOnly == "" && !o.Unfocusable {
				p.origins[j].Direct = true
			}
		}
		err = p.close(m.Options, nil)
	case "n":
		expand := make([]bool, len(m.Options))
		for j, o := range m.Options {
			if !o.Excluded && o.ReadOnly == "" && !o.Unfocusable {
				p.origins[j].Direct = false
			}
			expand[j] = p.origins[j].Auto
		}
		err = p.close(m.Options, expand)
		if err == nil {
			err = p.clearRefusal(m.Options, m.Checked)
		}
	case "space":
		if m.Checked[i] {
			if m.LockDependencies {
				if names := requiredBy(m.Options, m.Checked, i); len(names) > 0 {
					m.message = message{Error, m.Options[i].Label + " stays checked: required by " + strings.Join(names, ", ") + "."}
					return
				}
			}
			p.remove(m.Options, i, !m.LockDependencies)
		} else {
			p.origins[i].Direct = true
			expand := make([]bool, len(m.Options))
			expand[i] = true
			err = p.close(m.Options, expand)
		}
	}
	var also []string
	if key == "space" && err == nil {
		for j, o := range m.Options {
			if j != i && m.Checked[j] != p.checked[j] {
				also = append(also, o.Label)
			}
		}
	}
	if err == nil {
		err = p.publish(m.Options, m.Checked, m.Origins)
	}
	if err != nil {
		m.message = message{Error, err.Error()}
		return
	}
	stays := false
	for j, o := range m.Options {
		stays = stays || !o.Excluded && m.Origins[j].Auto
	}
	switch {
	case key == "n" && stays:
		m.message = message{Warning, "Cleared your choices; automatic choices stay until unchecked."}
	case len(also) > 0:
		verb := "unchecked"
		if m.Checked[i] {
			verb = "checked"
		}
		m.message = message{Warning, "Also " + verb + " " + strings.Join(also, ", ") + "."}
	}
}

// accepted runs Accept on the answer and keeps why it was rejected.
func (m *MultiSelect) accepted() bool {
	if m.Accept == nil {
		return true
	}
	if err := m.Accept(m.Checked); err != nil {
		m.message = message{Error, err.Error()}
		return false
	}
	return true
}

func (m *MultiSelect) chrome() chrome {
	return chrome{title: m.Title, body: m.Body, hint: m.Hint, message: m.message, keepEmpty: true}
}

func (m *MultiSelect) items(width int, focus bool) paneRows {
	l := optionList{options: shown(m.Options, m.hidden), after: m.After, checked: m.Checked, cursor: m.Cursor, blurred: !focus}
	if checkOrder(m.Options) == nil {
		l.why = m.why
	}
	return l.items(width)
}

func (m *MultiSelect) why(i int) string {
	if m.Checked[i] {
		if names := requiredBy(m.Options, m.Checked, i); len(names) > 0 {
			why := "required by " + strings.Join(names, ", ")
			if m.LockDependencies {
				why += "; locked"
			}
			return why
		}
		if m.Origins[i].Auto && !m.Origins[i].Direct {
			return "auto"
		}
	} else if deps := m.Options[i].Requires; len(deps) > 0 {
		names := make([]string, 0, len(deps))
		for _, dep := range deps {
			names = append(names, m.Options[dep].Label)
		}
		return "requires " + strings.Join(names, ", ")
	}
	return ""
}

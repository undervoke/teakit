package teakit

import (
	"strings"

	tea "charm.land/bubbletea/v2"
)

// Screen is what a Step shows: a *Select, a *Lanes, a *KeyBinding, or a Page.
type Screen interface {
	pane
}

// Page is what a tab of a container shows: a *MultiSelect, *Choices, *Form,
// *Diff, or another container, a *Tabs or *LeftTabs. A Select answers on
// enter and ends the screen, so it is a Screen of its own and no Page.
type Page interface {
	pane
	// land moves the cursor to the first item, or to the last, as the focus
	// wraps around into the page.
	land(last bool)
}

type pane interface {
	start()
	resize(width int)
	chrome() chrome
	// items lays out the pane at width, before its room is allotted. Without
	// focus, the item at the cursor is drawn like the others.
	items(width int, focus bool) paneRows
	// press handles a key or passes it out through e. room supplies the
	// allotted rows only for keys that need them.
	press(msg tea.KeyPressMsg, e edges, room func() int) (outcome, tea.Cmd)
	edit(tea.Msg) tea.Cmd
	// entering reports that printable keys go into text.
	entering() bool
	// loses reports that leaving the pane loses changes made in it, so
	// leaving it asks first.
	loses() bool
}

// typed reports that a letter goes into text in p, as it does on a form's
// shut text field, which typing opens, so q and Q do not go out as Esc does.
func typed(p pane) bool {
	switch p := p.(type) {
	case *Form:
		if p.at < len(p.Fields) {
			if _, text := p.Fields[p.at].Field.(*InputField); text {
				return true
			}
		}
	case container:
		s := p.shelf()
		if at, ok := s.acting(); ok {
			return typed(at.away)
		}
		if s.find.open {
			return true
		}
		return !s.bar && s.review == nil && s.page() != nil && typed(s.page())
	}
	return p.entering()
}

// edges are the ways out of a pane that what holds it offers.
type edges struct {
	level bool // backspace returns to the containing tabs
	up    bool // up on the first item goes to the tabs above
	down  bool // down on the last item goes to the outermost tabs
	left  bool // left goes to the column of tabs on the left
	tabs  bool // left and right switch to the tab before or after
}

type outcome int

const (
	kept outcome = iota
	answered
	outEsc
	outUp
	outDown
	outLeft
	outPrev   // the tab before
	outNext   // the tab after
	outCancel // leave, as from the Cancel of a submit tab
	outLink   // open the page of the link at the cursor
	outOpen   // show the screen of the action tab
)

// paneEdge is where keys leave a pane with no fields to move between or undo.
func paneEdge(key string, e edges) outcome {
	switch {
	case key == "esc" || key == "backspace" && e.level:
		return outEsc
	case (key == "left" || key == "h") && e.left:
		return outLeft
	case (key == "left" || key == "h") && e.tabs:
		return outPrev
	case (key == "right" || key == "l") && e.tabs:
		return outNext
	}
	return kept
}

// listEdge is where up and down leave a list with the cursor at pos of n.
func listEdge(key string, e edges, pos, n int) outcome {
	switch {
	case (key == "up" || key == "k") && e.up && pos <= 0:
		return outUp
	case (key == "down" || key == "j") && e.down && pos >= n-1:
		return outDown
	}
	return kept
}

type message struct {
	role Role
	text string
}

// chrome is the text around the items, with the pane's current hint.
type chrome struct {
	title        string
	prefix, side string // before the title and beside its last line
	body         func(width int) string
	field        string // a line being typed, above the message
	message      message
	note         func(width int) string // shown, Muted, without a message
	hint         string
	keepEmpty    bool // option lists reserve a title and hint row
}

func (c chrome) draw(width int, items func(int) paneRows) frame {
	var f frame
	if c.keepEmpty || c.title != "" || c.prefix != "" {
		var title string
		if c.prefix != "" {
			title = indented(c.prefix, c.title, width)
		} else {
			title = Wrap(c.title, width)
		}
		f.above = beside(strings.Split(Header.Render(title), "\n"), c.side, width)
	}
	if c.body != nil {
		f.above = append(f.above, strings.Split(c.body(width), "\n")...)
	}
	if items != nil {
		f.items = items(width)
		f.room = len(f.items.all)
		if len(f.above) > 0 && f.room > 0 {
			f.above = append(f.above, "")
		}
	}
	msg := c.message
	if msg.text == "" && c.note != nil {
		msg = message{Muted, c.note(width)}
	}
	if c.field != "" || msg.text != "" {
		f.below = append(f.below, "")
	}
	if c.field != "" {
		f.below = append(f.below, clip(c.field, width))
	}
	if msg.text != "" {
		f.below = append(f.below, strings.Split(msg.role.Render(Wrap(msg.text, width)), "\n")...)
	}
	if c.keepEmpty || c.hint != "" {
		f.below = append(f.below, "")
		f.below = append(f.below, strings.Split(Muted.Render(Wrap(c.hint, width)), "\n")...)
	}
	return f
}

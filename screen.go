package teakit

import (
	"strings"

	tea "charm.land/bubbletea/v2"
)

// Screen is what a ScreenStack shows: a *Select, a *KeyBinding, a *Form, or
// a Page.
type Screen interface {
	pane
}

// Page is what a tab of a container shows: a *MultiSelect, *Rows,
// *Fieldset, *Diff, or another container, a *Tabs, *LeftTabs, or *Split. A
// Select completes on its pick, so it is a Screen of its own and no Page. A
// container reaches its pages only through these methods.
type Page interface {
	pane
	// land moves the cursor to the first item, or to the last, as the focus
	// wraps around into the page.
	land(last bool)
	// reviewed returns the lists whose rows a confirmation lists and whose
	// keys compete, each under a group inside g, which stands for its tab.
	reviewed(g *Group) []reviewPage
	// accepted checks what the page holds again, on its completion and on
	// the submission of the Form that holds it, and reports whether it
	// passes; one that does not moves the cursor to why.
	accepted() bool
	// linked returns the page that a link followed with outLink names.
	linked() Page
	// opened returns the screen that outOpen asks to open over the stack,
	// and what runs on its completion; nil for none.
	opened() (Screen, func())
	// tally counts what the page's tab label shows, and widest the largest
	// count it can reach.
	tally(widest bool) tally
	// narrow hides the rows that miss qs, and returns how many pass, without
	// the filters inside the page, and whether the page stays shown: a page
	// that a container's filter does not narrow always does.
	narrow(qs []query) (n int, stays bool)
	// filterAt returns the search filter of the place in the page that holds
	// the focus, which / calls and esc releases first; nil where there is
	// none, so that / calls the container's.
	filterAt() *searchFilter
	// held returns what the page holds, to tell when a preview is out of
	// date.
	held() string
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
	// entering reports that printable keys go into text, so q and Q do not
	// go out as Esc does.
	entering() bool
	// loses reports that leaving the pane loses changes made in it, so
	// leaving it asks first.
	loses() bool
}

// edges are the ways out of a pane that what holds it offers.
type edges struct {
	level bool // backspace returns to the containing tabs
	up    bool // up on the first item goes to the tabs above
	down  bool // down on the last item goes to the outermost tabs
	left  bool // left on the top item goes to the column of tabs on the left
}

type outcome int

const (
	kept outcome = iota
	// completed reports that the pane's selection is complete: the holder
	// that acts on it checks the pane, then goes on.
	completed
	// submitted asks the Form that holds the pane to go on from its step,
	// from a SubmitRow or SubmitField the tool placed; it passes through
	// containers, where completed stays.
	submitted
	outEsc
	outUp
	outDown
	outLeft
	outCancel    // leave, as from a LeaveRow
	outLink      // open the page of the link at the cursor
	outOpen      // open a screen over the stack: an action tab's, or the one Page.opened returns
	outAsk       // open a Form's leave question over the stack
	outInterrupt // a Form left on ctrl+c
)

// paneEdge is where keys leave a pane.
func paneEdge(key string, e edges) outcome {
	switch {
	case key == "esc" || key == "backspace" && e.level:
		return outEsc
	}
	return kept
}

// listEdge is where up, down, and left leave a list with the cursor at pos
// of n. Left leaves only from the top, where moving by group has nowhere
// further to go.
func listEdge(key string, e edges, pos, n int) outcome {
	switch {
	case (key == "up" || key == "k") && e.up && pos <= 0:
		return outUp
	case (key == "down" || key == "j") && e.down && pos >= n-1:
		return outDown
	case (key == "left" || key == "h") && e.left && pos <= 0:
		return outLeft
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

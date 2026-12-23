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

// Page is what a tab of a container shows: a *Select, *MultiSelect, *Rows,
// *Fieldset, *ScrollViewer, or another container, a *Tabs, *LeftTabs, *Split,
// or *Sequence.
// A container reaches its pages only through these methods.
type Page interface {
	pane
	// land moves the cursor to the first item, or to the last, as the focus
	// wraps around into the page.
	land(last bool)
	// linked returns the page that a link followed with outLink names.
	linked() Page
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
	// held returns what the page holds, to tell when it changed.
	held() string
	// scrolls reports that the page scrolls long content, so that it keeps
	// the keys that move by page or to an end.
	scrolls() bool
	// nested returns the tabs of a page that is itself a Tabs or a LeftTabs,
	// which the container around it lays out in one frame with its own.
	nested() (shelf, bool)
	// open gives the focus to page p below this one, and reports whether it
	// is there.
	open(p Page) bool
	// callFilter, releaseFilter, and switchNearest act on the nearest tabs
	// around the focus below this page, and report whether any took the key.
	callFilter() bool
	releaseFilter() bool
	switchNearest(left, back bool) bool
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
	// accepted checks what the pane holds again, on its completion and on
	// the submission of the Form that holds it, and reports whether it
	// passes; one that does not moves the cursor to why.
	accepted() bool
	// opened returns the screen that outOpen asks to open over the stack,
	// and what runs on its completion; nil for none. returned tells the pane
	// that a screen over it closed.
	opened() (Screen, func())
	returned() tea.Cmd
	// reviewed returns the lists whose rows Form.Changes lists and whose
	// keys compete, each under a group inside g, which stands for its tab.
	reviewed(g *Group) []reviewPage
	// begin starts what the pane runs in the background, and stop ends it.
	// deliver reports whether msg is the end of it, and the outcome that has.
	begin() tea.Cmd
	stop()
	deliver(msg tea.Msg) (outcome, tea.Cmd, bool)
	// passing reports that the pane begins each time it shows, so that going
	// back passes over it.
	passing() bool
}

// blankScreen and blank hold what a screen or a page may have none of: screens
// to open, background work, links, and pages inside. The compiler asks each
// kind for the rest, much of which could be forgotten without a sign.
type (
	blankScreen struct{}
	blank       struct{ blankScreen }
)

func (blankScreen) opened() (Screen, func())                 { return nil, nil }
func (blankScreen) returned() tea.Cmd                        { return nil }
func (blankScreen) begin() tea.Cmd                           { return nil }
func (blankScreen) stop()                                    {}
func (blankScreen) deliver(tea.Msg) (outcome, tea.Cmd, bool) { return kept, nil, false }
func (blankScreen) passing() bool                            { return false }

func (blank) linked() Page                 { return nil }
func (blank) scrolls() bool                { return false }
func (blank) nested() (shelf, bool)        { return shelf{}, false }
func (blank) open(Page) bool               { return false }
func (blank) callFilter() bool             { return false }
func (blank) releaseFilter() bool          { return false }
func (blank) switchNearest(_, _ bool) bool { return false }

// edges are the ways out of a pane that what holds it offers.
type edges struct {
	level bool // backspace returns to the containing tabs
	up    bool // up on the first item goes to the tabs above
	down  bool // down on the last item goes to the outermost tabs
	left  bool // left on the top item goes to the column of tabs on the left
	form  bool // a declared item's Enter goes to the enclosing Form
	step  bool // the pane is a Form's step itself, not a page inside one
}

type outcome int

const (
	kept outcome = iota
	// completed reports that the pane's selection is complete: the holder
	// that acts on it checks the pane, then goes on.
	completed
	// submitted and outBack pass through containers, where completed stays
	// and outEsc may only move the focus out of a page.
	submitted
	outBack
	outEsc
	outUp
	outDown
	outLeft
	outLink      // open the page of the link at the cursor
	outOpen      // open a screen over the stack: an action tab's, or the one Page.opened returns
	outAsk       // open a Form's leave question over the stack
	outInterrupt // a Form left on ctrl+c
)

// paneEdge is where keys leave a pane.
func paneEdge(key string, e edges) outcome {
	if key == "esc" || key == "backspace" && e.level {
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
	title     string
	prefix    string // before the title
	body      func(width int) string
	field     string // a line being typed, above the message
	message   message
	note      func(width int) string // shown, Muted, without a message
	hint      string
	keepEmpty bool // option lists reserve a title and hint row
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
		f.above = strings.Split(Header.Render(title), "\n")
	}
	if c.body != nil {
		// A body with nothing to say takes no row.
		if body := c.body(width); body != "" {
			f.above = append(f.above, strings.Split(body, "\n")...)
		}
	}
	if items != nil {
		f.items = items(width)
		f.room = len(f.items.all)
		if len(f.above) > 0 && f.room > 0 && !f.items.apart {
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

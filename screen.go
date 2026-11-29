package teakit

import (
	"strings"

	tea "charm.land/bubbletea/v2"
)

// Screen is what a Step shows: a *Select, *MultiSelect, *Choices, *Form, or
// *Diff.
type Screen interface {
	pane
}

type pane interface {
	start()
	resize(width int)
	chrome() chrome
	// items lays out the pane at width, before its room is allotted.
	items(width int) paneRows
	// press handles a key or passes it out. room supplies the allotted rows
	// only for keys that need them.
	press(msg tea.KeyPressMsg, back bool, room func() int) (outcome, tea.Cmd)
	edit(tea.Msg) tea.Cmd
	// typing reports that Esc goes back when a previous screen exists.
	typing() bool
	// loses reports that leaving needs confirmation, even without Unsaved.
	loses() bool
}

type outcome int

const (
	kept outcome = iota
	answered
	outEsc
	outBack
)

// paneEdge is where keys leave a pane with no fields to move between or undo.
func paneEdge(key string, back bool) outcome {
	switch {
	case key == "esc":
		return outEsc
	case key == "shift+tab" && back:
		return outBack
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
	if msg.text != "" {
		f.below = append(f.below, "")
		f.below = append(f.below, strings.Split(msg.role.Render(Wrap(msg.text, width)), "\n")...)
	}
	if c.keepEmpty || c.hint != "" {
		f.below = append(f.below, "")
		f.below = append(f.below, strings.Split(Muted.Render(Wrap(c.hint, width)), "\n")...)
	}
	return f
}

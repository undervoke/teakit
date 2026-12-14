package teakit

import (
	"fmt"
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// ScrollContent draws terminal rows for the given width and may name heads
// to pin and jump to. Anchors are nonempty, disjoint, and in row order.
type ScrollContent interface {
	ScrollRows(width int) ([]string, []Anchor)
}

// Anchor spans the rows of a head, from Start up to but not including End.
type Anchor struct{ Start, End int }

// RenderScroll draws content as text, without scrolling, for a Body or for
// printing. Widths below 1 default to 80 columns.
func RenderScroll(content ScrollContent, width int) string {
	if width < 1 {
		width = 80
	}
	rows, _ := content.ScrollRows(width)
	return strings.Join(rows, "\n")
}

// ScrollViewer scrolls content and pins its current anchor, if any. Enter
// completes it. Use it as a standalone screen, a form step, or a page.
type ScrollViewer struct {
	Title   string
	Body    func(width int) string
	Hint    string
	Content ScrollContent

	width int
	rows  []string
	heads []Anchor
	top   int
	past  bool // an anchor jump may land beyond the last full page
}

func (v *ScrollViewer) start() { v.land(false) }

func (v *ScrollViewer) resize(width int) {
	v.width = width
	v.rows, v.heads = v.Content.ScrollRows(max(width, 1))
}

func (v *ScrollViewer) edit(tea.Msg) tea.Cmd         { return nil }
func (v *ScrollViewer) entering() bool               { return false }
func (v *ScrollViewer) loses() bool                  { return false }
func (v *ScrollViewer) reviewed(*Group) []reviewPage { return nil }
func (v *ScrollViewer) accepted() bool               { return true }
func (v *ScrollViewer) linked() Page                 { return nil }
func (v *ScrollViewer) opened() (Screen, func())     { return nil, nil }
func (v *ScrollViewer) tally(bool) tally             { return tally{} }
func (v *ScrollViewer) narrow([]query) (int, bool)   { return 0, true }
func (v *ScrollViewer) filterAt() *searchFilter      { return nil }
func (v *ScrollViewer) held() string                 { return "" }
func (v *ScrollViewer) scrolls() bool                { return true }

func (v *ScrollViewer) land(last bool) {
	v.top, v.past = 0, false
	if last {
		v.top = len(v.rows)
	}
}

func (v *ScrollViewer) press(msg tea.KeyPressMsg, e edges, room func() int) (outcome, tea.Cmd) {
	key := msg.String()
	if out := paneEdge(key, e); out != kept {
		return out, nil
	}
	switch key {
	case "enter":
		// A held Enter must not skip the viewer after advancing to it.
		if !msg.IsRepeat {
			return completed, nil
		}
	case "up", "k", "down", "j", "pgup", "pgdown", "home", "g", "end", "G", "left", "h", "right", "l":
		height := max(room(), 1)
		last := v.firstTop(len(v.rows), height)
		top := v.at(last)
		if top == 0 {
			switch {
			case e.up && (key == "up" || key == "k"):
				return outUp, nil
			case e.left && groupDirection(key) < 0:
				return outLeft, nil
			}
		}
		if last > 0 {
			v.scroll(key, top, last, height)
		}
	}
	return kept, nil
}

func (v *ScrollViewer) scroll(key string, top, last, room int) {
	switch key {
	case "up", "k":
		top--
	case "down", "j":
		top = max(top, min(top+1, last))
	case "pgup":
		top = v.firstTop(top, room)
	case "pgdown":
		top = max(top, min(v.plan(top, room).to, last))
	case "home", "g":
		top = 0
	case "end", "G":
		top = last
	default:
		i := v.anchor(top)
		switch groupDirection(key) {
		case -1:
			if i >= 0 {
				top = v.heads[max(i-1, 0)].Start
			}
		case 1:
			if i+1 < len(v.heads) {
				top = v.heads[i+1].Start
			}
		}
	}
	v.top, v.past = max(top, 0), top > last
}

func (v *ScrollViewer) at(last int) int {
	if last > 0 && v.past && len(v.heads) > 0 {
		last = max(last, v.heads[len(v.heads)-1].Start)
	}
	return min(v.top, last)
}

func (v *ScrollViewer) anchor(top int) int {
	return sort.Search(len(v.heads), func(i int) bool { return v.heads[i].Start > top }) - 1
}

// plan keeps the part of the active head already passed, leaving room for
// at least one new row even when the head itself is taller than the box.
func (v *ScrollViewer) plan(top, room int) rowWindow {
	pinned := 0
	var heads []span
	if i := v.anchor(top); i >= 0 && v.heads[i].Start < top {
		h := v.heads[i]
		pinned = min(min(h.End, top)-h.Start, room-1)
		heads = []span{{h.Start, h.Start + pinned}}
	}
	w := planWindow(len(v.rows), top, room, pinned, heads)
	if w.to < len(v.rows) && room >= 3 && room-pinned > 1 {
		w.to--
	}
	return w
}

// firstTop finds the earliest top whose window reaches end, exclusive.
// Start no earlier than a full page before end: pins can only shorten it.
func (v *ScrollViewer) firstTop(end, room int) int {
	top := max(end-room, 0)
	for top < end && v.plan(top, room).to < end {
		top++
	}
	return top
}

func (v *ScrollViewer) window(room int) []string {
	if room <= 0 {
		return nil
	}
	w := v.plan(v.at(v.firstTop(len(v.rows), room)), room)
	shown := w.draw(v.rows)
	if rest := len(v.rows) - w.to; rest > 0 && room >= 3 && len(shown) < room {
		shown = append(shown, Muted.Render(fmt.Sprintf("  ↓ %d more lines", rest)))
	}
	return append(shown, make([]string, room-len(shown))...)
}

func (v *ScrollViewer) chrome() chrome {
	return chrome{title: v.Title, body: v.Body, hint: v.Hint}
}

func (v *ScrollViewer) items(width int, _ bool) paneRows {
	if v.width != width {
		v.resize(width)
	}
	return paneRows{v.rows, v.window}
}

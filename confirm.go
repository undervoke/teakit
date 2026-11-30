package teakit

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// Confirmation lists the rows that change before the values are submitted.
// Left and right choose between Submit and Back, and enter or space runs the
// chosen one. Up and down scroll the list; esc, backspace, and shift+tab go
// back to the rows as they were.
type Confirmation struct {
	Title string
	// Note, when set, returns text below a row of a page, or "" for none. A
	// row with a note is listed even when it keeps its value.
	Note func(page *Choices, row int) string
	Hint string
}

// review is a confirmation while it is up. It takes no focus.
type review struct {
	Confirmation
	pages []reviewPage
	top   int  // the line at the top, when they do not all fit
	back  bool // Back is chosen instead of Submit
}

// reviewPage is a page whose rows a confirmation lists, under group, which
// stands for the tabs it is in; nil for none.
type reviewPage struct {
	group *Group
	c     *Choices
}

// press handles a key, and reports whether it submits the values, or closes
// the confirmation.
func (v *review) press(msg tea.KeyPressMsg, width int, room func() int) (submit, closed bool) {
	switch msg.String() {
	case "esc", "backspace", "shift+tab":
		return false, true
	case "up", "k":
		v.top = max(v.top-1, 0)
	case "down", "j":
		list, _ := reviewList(room())
		v.top = min(v.top+1, max(len(v.lines(width))-list, 0))
	case "left", "right", "h", "l", "[", "]":
		v.back = !v.back
	case "enter", "space":
		// A key held down does not go through both screens.
		if msg.IsRepeat {
			break
		}
		return !v.back, v.back
	}
	return false, false
}

// reviewList returns how many lines of the list room rows show above the
// buttons, and whether a blank row comes between.
func reviewList(room int) (int, bool) {
	if room < 3 {
		return max(room-1, 0), false
	}
	return room - 2, true
}

// rows keeps the buttons below the lines, which scroll; the last row of the
// lines counts those below.
func (v *review) rows(width int) paneRows {
	lines := v.lines(width)
	submit, back := Focus.Render("❯ Submit"), "  Back"
	if v.back {
		submit, back = "  Submit", Focus.Render("❯ Back")
	}
	buttons := submit + "  " + back
	return paneRows{
		all: append(slices.Clone(lines), "", buttons),
		window: func(room int) []string {
			list, gap := reviewList(room)
			top := max(min(v.top, len(lines)-list), 0)
			shown := slices.Clone(lines[top : top+list])
			if rest := len(lines) - top - list; rest > 0 && list >= 3 {
				shown[list-1] = Muted.Render(fmt.Sprintf("  ↓ %d more lines", rest+1))
			}
			if gap {
				shown = append(shown, "")
			}
			return append(shown, buttons)
		},
	}
}

func (v *review) note(c *Choices, i int) string {
	if v.Note == nil {
		return ""
	}
	return v.Note(c, i)
}

// lines lists the rows that change, and those with a note, under the headers
// of their tabs and groups, each with its value before and after.
func (v *review) lines(width int) []string {
	type listed struct {
		path []*Group
		c    *Choices
		i    int
	}
	var rows []listed
	label := 0
	for _, p := range v.pages {
		var head []*Group
		for g := p.group; g != nil; g = g.parent {
			head = append([]*Group{g}, head...)
		}
		t := p.c.tree()
		for _, i := range t.order {
			if p.c.changed(i) || v.note(p.c, i) != "" {
				path := slices.Concat(head, t.paths[i])
				rows = append(rows, listed{path, p.c, i})
				label = max(label, ansi.StringWidth(p.c.Rows[i].Label)+indentOf(path))
			}
		}
	}
	if len(rows) == 0 {
		return []string{Muted.Render("No changes.")}
	}
	label = min(label, width/2)
	var lines []string
	var previous []*Group
	for _, row := range rows {
		path := row.path
		common := 0
		for common < min(len(path), len(previous)) && path[common] == previous[common] {
			common++
		}
		if common == 0 && len(lines) > 0 && (len(path) > 0 || len(previous) > 0) {
			lines = append(lines, "")
		}
		pad := ""
		for depth, g := range path {
			if g.Label == "" {
				continue
			}
			if depth >= common {
				lines = append(lines, strings.Split(Subhead.Render(indented(pad, g.Label, width)), "\n")...)
			}
			pad += groupIndent
		}
		c, i := row.c, row.i
		line := pad + fit(c.Rows[i].Label, label-len(pad))
		was := c.show(i, c.Rows[i].current())
		if c.changed(i) {
			line += Muted.Render(was+" → ") + Warning.Render(c.show(i, c.value[i]))
		} else {
			line += was
		}
		lines = append(lines, clip(line, width))
		if text := v.note(c, i); text != "" {
			for _, row := range strings.Split(Wrap(text, max(width-len(pad)-2, 1)), "\n") {
				lines = append(lines, pad+"  "+Muted.Render(row))
			}
		}
		previous = path
	}
	return lines
}

package teakit

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// confirm handles a key on the confirmation, which takes no focus.
func (c *Choices) confirm(msg tea.KeyPressMsg, room func() int) outcome {
	v := c.review
	switch msg.String() {
	case "esc", "shift+tab":
		c.review = nil
	case "up", "k":
		v.top = max(v.top-1, 0)
	case "down", "j":
		list, _ := reviewList(room())
		v.top = min(v.top+1, max(len(c.reviewLines(c.width))-list, 0))
	case "left", "right", "h", "l", "[", "]":
		v.back = !v.back
	case "enter", "space":
		// A key held down does not go through both screens.
		if msg.IsRepeat {
			break
		}
		if !v.back {
			return answered
		}
		c.review = nil
	}
	return kept
}

// reviewList returns how many lines of the list room rows show above the
// buttons, and whether a blank row comes between.
func reviewList(room int) (int, bool) {
	if room < 3 {
		return max(room-1, 0), false
	}
	return room - 2, true
}

// reviewRows keeps the buttons below the lines, which scroll; the last row of
// the lines counts those below.
func (c *Choices) reviewRows(width int) paneRows {
	v := c.review
	lines := c.reviewLines(width)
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

// reviewLines lists the rows that change, and those with a note, under the
// headers of their groups, each with its value before and after.
func (c *Choices) reviewLines(width int) []string {
	t := c.tree()
	note := func(i int) string { return column(c.review.Notes, i) }
	var rows []int
	label := 0
	for _, i := range t.order {
		if c.changed(i) || note(i) != "" {
			rows = append(rows, i)
			label = max(label, ansi.StringWidth(c.Rows[i].Label)+indentOf(t.paths[i]))
		}
	}
	if len(rows) == 0 {
		return []string{Muted.Render("No changes.")}
	}
	label = min(label, width/2)
	var lines []string
	var previous []*Group
	for _, i := range rows {
		path := t.paths[i]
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
		r := c.Rows[i]
		line := pad + fit(r.Label, label-len(pad))
		was := c.show(i, r.current())
		if c.changed(i) {
			line += Muted.Render(was+" → ") + Warning.Render(c.show(i, c.value[i]))
		} else {
			line += was
		}
		lines = append(lines, clip(line, width))
		if text := note(i); text != "" {
			for _, row := range strings.Split(Wrap(text, max(width-len(pad)-2, 1)), "\n") {
				lines = append(lines, pad+"  "+Muted.Render(row))
			}
		}
		previous = path
	}
	return lines
}

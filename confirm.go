package teakit

import (
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Confirmation lists the rows that change, at a container's submit item.
type Confirmation struct {
	Title string
	// Note, when set, returns text below a row of a page, or "" for none. A
	// row with a note is listed even when it keeps its value.
	Note func(page *Rows, row int) string
}

// review is the list of a confirmation.
type review struct {
	Confirmation
	pages []reviewPage
}

// reviewPage is a page whose rows a confirmation lists, under group, which
// stands for the tabs it is in; nil for none.
type reviewPage struct {
	group *Group
	c     *Rows
}

func (v *review) note(c *Rows, i int) string {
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
		c    *Rows
		i    int
	}
	var rows []listed
	label := 0
	for _, p := range v.pages {
		var head []*Group
		for g := p.group; g != nil; g = g.parent {
			head = append([]*Group{g}, head...)
		}
		t := p.c.allTree()
		for _, i := range t.order {
			if p.c.changed(i) || v.note(p.c, i) != "" {
				path := slices.Concat(head, t.paths[i])
				rows = append(rows, listed{path, p.c, i})
				label = max(label, ansi.StringWidth(p.c.Rows[i].option().Label)+indentOf(path))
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
		line := pad + fit(c.Rows[i].option().Label, label-len(pad))
		was := c.show(i, c.current(i))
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

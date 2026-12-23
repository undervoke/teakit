package teakit

import (
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// minColumn is the narrowest a field is drawn beside the others.
const minColumn = 20

// Border is how pages or fields shown together are framed. The columns are
// the two pages one above the other in a Sequence.
type Border int

const (
	// BorderDivider draws a line between the columns and no frame.
	BorderDivider Border = iota
	// BorderFrame draws one frame around the columns, with lines between
	// them that stop short of it.
	BorderFrame
	// BorderGrid draws one frame around the columns, joined by the lines
	// between them.
	BorderGrid
	// BorderBoxes draws a frame around each column, heavy around the one
	// with the cursor.
	BorderBoxes
)

var squareBox = box{"─", "│", "┌", "┐", "└", "┘"}

// spare returns the cells the border takes beside n columns.
func (b Border) spare(n int) int {
	switch b {
	case BorderDivider:
		return 3 * (n - 1)
	case BorderBoxes:
		return 4 * n
	}
	return 3*(n-1) + 4
}

// frames reports whether the border takes a row above and below the
// columns.
func (b Border) frames() bool { return b != BorderDivider }

// join lays the rows of the columns side by side within the border; focus
// is the column with the cursor, or -1.
func (b Border) join(cols [][]string, widths []int, focus int) []string {
	if b == BorderBoxes {
		return boxes(cols, widths, focus)
	}
	var out []string
	for y := range cols[0] {
		cells := make([]string, len(cols))
		for k := range cols {
			cells[k] = cols[k][y]
		}
		row := strings.Join(cells, " "+squareBox.v+" ")
		if b.frames() {
			row = squareBox.v + " " + row + " " + squareBox.v
		}
		out = append(out, row)
	}
	if !b.frames() {
		return out
	}
	rules := make([]string, len(widths))
	for k, w := range widths {
		rules[k] = squareBox.rule(w + 2)
	}
	top, bottom := strings.Join(rules, "─"), strings.Join(rules, "─")
	if b == BorderGrid {
		top, bottom = strings.Join(rules, "┬"), strings.Join(rules, "┴")
	}
	out = append([]string{squareBox.tl + top + squareBox.tr}, out...)
	return append(out, squareBox.bl+bottom+squareBox.br)
}

// rows returns the rows the border takes with two pages one above the other.
func (b Border) rows() int {
	switch b {
	case BorderDivider:
		return 1
	case BorderBoxes:
		return 4
	}
	return 3
}

// stack lays two pages one above the other within the border; focus is the
// page with the cursor, or -1.
func (b Border) stack(pages [2][]string, width, focus int) []string {
	if b.frames() {
		for _, rows := range pages {
			for y := range rows {
				rows[y] = padTo(rows[y], width)
			}
		}
	}
	widths := []int{width}
	if b == BorderBoxes {
		return slices.Concat(boxes([][]string{pages[0]}, widths, focus), boxes([][]string{pages[1]}, widths, focus-1))
	}
	out := slices.Concat(pages[0], []string{squareBox.rule(width)}, pages[1])
	if !b.frames() {
		return out
	}
	out = b.join([][]string{out}, widths, -1)
	if b == BorderGrid {
		out[len(pages[0])+1] = "├" + squareBox.rule(width+2) + "┤"
	}
	return out
}

// boxes frames each column of rows in a box of its own.
func boxes(cols [][]string, widths []int, focus int) []string {
	out := make([]string, len(cols[0])+2)
	for k, col := range cols {
		b := squareBox
		if k == focus {
			b = heavyBox
		}
		out[0] += b.tl + b.rule(widths[k]+2) + b.tr
		for y, row := range col {
			out[y+1] += b.v + " " + row + " " + b.v
		}
		out[len(out)-1] += b.bl + b.rule(widths[k]+2) + b.br
	}
	return out
}

// fieldColumn is a field drawn beside the others, and its width.
type fieldColumn struct{ field, width int }

// columns shares width among the fields shown, each taking what it needs as
// first drawn in the showing, so that a filter or a pick does not move the
// columns, or returns nil where a column would be narrower than minColumn.
func (f *Fieldset) columns(width int) []fieldColumn {
	fields := f.tree().order
	n := len(fields)
	avail := width - f.Border.spare(n)
	if n == 0 || avail < n*minColumn {
		return nil
	}
	if f.needs == nil || f.needsAt != width {
		f.needs, f.needsAt = map[int]int{}, width
	}
	need := make([]int, n)
	for k, i := range fields {
		if w, ok := f.needs[i]; ok {
			need[k] = w
			continue
		}
		field := f.Fields[i].Field
		field.resize(avail)
		rows, _, _ := field.draw(avail, false)
		need[k] = minColumn
		for _, row := range rows {
			need[k] = max(need[k], ansi.StringWidth(row))
		}
		f.needs[i] = need[k]
	}
	cols := make([]fieldColumn, n)
	for k, w := range shareWidths(need, avail) {
		cols[k] = fieldColumn{fields[k], w}
	}
	return cols
}

// shareWidths shares avail among needs that fit together at the least:
// each takes what it needs, the widest narrowed first where they do not
// fit, and any rest is shared.
func shareWidths(need []int, avail int) []int {
	n := len(need)
	limit := slices.Max(need)
	sum := func() int {
		total := 0
		for _, w := range need {
			total += min(w, limit)
		}
		return total
	}
	for sum() > avail {
		limit--
	}
	widths := make([]int, n)
	for i, w := range need {
		widths[i] = min(w, limit)
	}
	narrowed := limit < slices.Max(need)
	for k, left := 0, avail-sum(); left > 0; k = (k + 1) % n {
		if !narrowed || need[k] > limit {
			widths[k]++
			left--
		}
	}
	return widths
}

// across lays the columns side by side.
func (f *Fieldset) across(cols []fieldColumn, focus bool) paneRows {
	type drawn struct {
		rows         []string
		cursor, head int
		here         bool
	}
	fields := make([]drawn, len(cols))
	height := 0
	for k, c := range cols {
		field := f.Fields[c.field].Field
		field.resize(c.width)
		here := focus && c.field == f.at
		rows, cursor, head := field.draw(c.width, here)
		fields[k] = drawn{rows, cursor, head, here}
		height = max(height, len(rows))
	}
	focused := slices.IndexFunc(fields, func(d drawn) bool { return d.here })
	widths := make([]int, len(cols))
	for k, c := range cols {
		widths[k] = c.width
	}
	// lay draws the columns in height rows, the border's included.
	lay := func(height int) []string {
		inner := height
		if f.Border.frames() {
			inner -= 2
		}
		if inner < 1 {
			return make([]string, height)
		}
		cells := make([][]string, len(cols))
		for k, c := range cols {
			d := fields[k]
			for _, row := range f.window(c.field, d.rows, d.head, d.cursor, d.here, inner) {
				cells[k] = append(cells[k], padTo(row, c.width))
			}
		}
		return f.Border.join(cells, widths, focused)
	}
	if f.Border.frames() {
		height += 2
	}
	return paneRows{all: lay(height), window: lay}
}

// window returns height rows of a field's column: its first head rows, then
// the rows below from where the column last showed them, moved as little as
// keeps the cursor in view where the field has it. With the cursor in the
// head, the rows below show from the first one. Where the head would leave
// less than three rows, only its first row stays.
func (f *Fieldset) window(field int, rows []string, head, cursor int, here bool, height int) []string {
	if len(rows) <= height {
		return append(rows, make([]string, height-len(rows))...)
	}
	if height < 2 {
		return rows[:height]
	}
	if f.tops == nil {
		f.tops = map[int]int{}
	}
	lead := 0
	if height-head < 3 {
		if cursor < head {
			lead = 1 // the top of the filter's box
		}
		head = 1
	}
	body, room := rows[head:], height-head
	top := f.tops[field]
	if here {
		at := cursor - head
		top = max(min(top, at-lead), at-room+1)
	}
	top = max(min(top, len(body)-room), 0)
	f.tops[field] = top
	return slices.Concat(rows[:head], body[top:top+room])
}

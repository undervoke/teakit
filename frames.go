package teakit

import (
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// box holds the lines of a frame.
type box struct{ h, v, tl, tr, bl, br string }

var (
	heavyBox = box{"━", "┃", "┏", "┓", "┗", "┛"}
	lightBox = box{"─", "│", "╭", "╮", "╰", "╯"}
)

func (b box) rule(n int) string { return strings.Repeat(b.h, max(n, 0)) }

func spaces(n int) string { return strings.Repeat(" ", max(n, 0)) }

// padTo clips or pads text to cells.
func padTo(text string, cells int) string {
	text = clip(text, cells)
	return text + spaces(cells-ansi.StringWidth(text))
}

// cap returns a top border cells wide with title at its left.
func (b box) cap(title string, cells int, role Role) string {
	title = clip(title, cells-6)
	return b.tl + b.h + " " + role.Render(title) + " " + b.rule(cells-5-ansi.StringWidth(title)) + b.tr
}

// level is how a container on the active path is drawn.
type level struct {
	shelf
	barred     bool // a row of tabs, in place of a frame or a column
	cursor     bool // the tabs show the cursor: they have the focus
	box        box
	width      int // what the level is given
	indent     int // a row of tabs' indentation
	cells      int // a column's width
	head, foot int // rows above and below what it holds
	find       int // the rows of the search box above it
}

// layout fits the active path in a box. Columns give way to rows of tabs from
// the inside out, then the tab frames all together.
type layout struct {
	levels []level
	outer  bool // the root column's frame, with the title on its top border
	titled bool // the title above a root column that gave way
	spacer bool // a blank row between the rows of tabs and the page
	total  int  // the rows of the box; -1 for as many as it takes
	inner  int  // the width left for the page
	room   int  // the rows left for the page; -1 for as many as it takes
	page   frame
}

func (s shelf) layout(width, room int) layout {
	path := s.path()
	l := layout{levels: make([]level, len(path)), total: room}
	outside := false // a level outside has the focus
	for k, p := range path {
		// A column inside keeps bar set while the tabs around it have the
		// focus, but shows no cursor.
		l.levels[k] = level{shelf: p, cursor: p.bar && !outside}
		outside = outside || p.bar || p.find.open
	}
	for !l.fit(width, room) {
		k := len(l.levels) - 1
		for k >= 0 && (l.levels[k].barred || !l.levels[k].left) {
			k--
		}
		if k >= 0 {
			l.levels[k].barred = true
			continue
		}
		if l.levels[0].barred {
			break
		}
		for k := range l.levels {
			l.levels[k].barred = true
		}
	}
	// The levels fit above as if every column showed its page, so that
	// showing one does not turn a column into a row of tabs. A column without
	// its panel ends the path.
	for k, v := range l.levels {
		if !v.barred && v.folded() {
			l.levels = l.levels[:k+1]
			return l
		}
	}
	focus := !slices.ContainsFunc(path, func(level shelf) bool { return level.bar || level.find.open })
	l.page = l.levels[len(l.levels)-1].block(l.inner, l.room, focus)
	return l
}

// fit plans the widths from the outside in, then the rows.
func (l *layout) fit(width, room int) bool {
	w, pad, heavy, framed := width, 0, true, false
	l.outer = false
	for k := range l.levels {
		v := &l.levels[k]
		v.width, v.find = w, 0
		if v.search != "" {
			v.find = 3
		}
		switch {
		case v.barred:
			v.indent, pad = pad, pad+2
			v.head, v.foot = 1, 0
		case !v.left:
			v.box = lightBox
			if heavy {
				v.box = heavyBox
			}
			w, pad, framed = w-4, 0, true
			v.head, v.foot = 3, 1
		default:
			if k == 0 && v.frame {
				l.outer = true
				v.width -= 4
			}
			if v.width < 40 {
				return false
			}
			v.box, v.cells = lightBox, min(v.columnWidth(), v.width/3)
			w, pad, framed = v.width-v.cells-4, 0, true
			v.head, v.foot = 1, 1
		}
		if !v.left {
			heavy = false
		}
	}
	l.inner = w
	if framed && w < 12 {
		return false
	}
	root := l.levels[0]
	l.titled = root.left && root.frame && !l.outer && root.title != ""
	l.spacer = l.levels[len(l.levels)-1].barred
	l.room = -1
	if room < 0 {
		return true
	}
	// Frames take all their rows or none. Then the focused row of tabs, a row
	// of the page, the other rows of tabs from the outside in, and the rest.
	avail := room
	take := func(n int) bool {
		if avail < n {
			return false
		}
		avail -= n
		return true
	}
	focused := -1
	for k, v := range l.levels {
		if v.cursor {
			focused = k
		}
		if !take(v.find) || !v.barred && !take(v.head+v.foot) {
			return false
		}
	}
	if l.outer && !take(2) {
		return false
	}
	l.titled = l.titled && take(2)
	bar := func(k int) {
		if v := &l.levels[k]; v.barred {
			v.head = 0
			if take(1) {
				v.head = 1
			}
		}
	}
	if focused >= 0 {
		bar(focused)
	}
	page := 0
	if take(1) {
		page = 1
	}
	for k := range l.levels {
		if k != focused {
			bar(k)
		}
	}
	l.spacer = l.spacer && take(1)
	l.room = page + avail
	for _, v := range l.levels {
		if v.left && !v.barred && l.room < 3 {
			return false
		}
	}
	return l.room >= 1 || l.levels[0].barred
}

// block lays out what the innermost container shows: its page, with the
// page's title and body, or the rows of a submit tab. Without focus, neither
// shows its cursor.
func (s shelf) block(width, room int, focus bool) frame {
	p := s.page()
	if p == nil {
		return s.submitBlock(width, room, focus)
	}
	if room == 0 {
		return frame{}
	}
	c := p.chrome()
	f := chrome{title: c.title, body: c.body}.draw(width, func(width int) paneRows { return p.items(width, focus) })
	return f.fit(nil, room)
}

// draw composes the levels around the page, from the inside out.
func (l layout) draw() []string {
	block := l.page.lines()
	for k := len(l.levels) - 1; k >= 0; k-- {
		v := l.levels[k]
		switch {
		case v.barred:
			if k == len(l.levels)-1 && l.spacer {
				block = append([]string{""}, block...)
			}
			if v.head > 0 {
				block = append([]string{v.barRow()}, block...)
			}
		case !v.left:
			block = v.folder(block)
		default:
			block = v.column(block, l.capacity(k))
		}
		if v.find > 0 {
			var box []string
			for _, row := range v.shelf.find.lines(v.width-v.indent, v.shelf.find.open) {
				box = append(box, spaces(v.indent)+row)
			}
			block = append(box, block...)
		}
	}
	root := l.levels[0]
	switch {
	case l.outer:
		width := root.width + 4
		rows := []string{lightBox.cap(root.title, width, Header)}
		for _, row := range block {
			rows = append(rows, lightBox.v+" "+row+" "+lightBox.v)
		}
		block = append(rows, lightBox.bl+lightBox.rule(width-2)+lightBox.br)
	case l.titled:
		block = append([]string{Header.Render(clip(root.title, root.width)), ""}, block...)
	}
	return block
}

// capacity returns the rows inside level k, or -1 for as many as it takes.
func (l layout) capacity(k int) int {
	if l.total < 0 {
		return -1
	}
	n := l.total
	for _, v := range l.levels[:k+1] {
		n -= v.head + v.foot + v.find
	}
	if l.outer {
		n -= 2
	}
	if l.titled {
		n -= 2
	}
	return n
}

// folder draws a frame whose top opens onto the active tab. An action tab
// has no frame, and its box closes on its own.
func (v level) folder(block []string) []string {
	b, w := v.box, v.width
	row, left, right := v.barLine(w, true)
	if _, acts := v.page().(action); acts {
		rows := []string{spaces(left) + b.tl + b.rule(right-left-1) + b.tr, row, spaces(left) + b.bl + b.rule(right-left-1) + b.br}
		for _, r := range block {
			rows = append(rows, "  "+r)
		}
		return append(rows, "")
	}
	edge := max(w-1, right)
	open := b.v
	if left > 0 {
		open = b.tl + b.rule(left-1) + b.br
	}
	open += spaces(right - left - 1)
	if right == edge {
		open += b.v
	} else {
		open += b.bl + b.rule(edge-right-1) + b.tr
	}
	rows := []string{spaces(left) + b.tl + b.rule(right-left-1) + b.tr, row, open}
	for _, r := range block {
		rows = append(rows, b.v+" "+padTo(r, w-4)+" "+b.v)
	}
	return append(rows, b.bl+b.rule(w-2)+b.br)
}

// barRow draws the tabs as a row of their own, indented.
func (v level) barRow() string {
	row, _, _ := v.barLine(v.width-v.indent, false)
	return spaces(v.indent) + clip(row, v.width-v.indent)
}

// barLine draws the tabs in cols cells. The active tab and the submit entry
// always show, the neighbors of the active one join while they fit, and < and
// > stand for those left out. Framed, every tab has a free cell on each side
// for the walls around the active one, which left and right return.
func (v level) barLine(cols int, framed bool) (string, int, int) {
	pad := " "
	if framed && v.box == heavyBox {
		pad = "  "
	}
	shown := v.shownEntries()
	n, at := len(shown), slices.Index(shown, *v.active)
	text, cells := make([]string, n), make([]int, n)
	box, total := 0, n-1
	if framed {
		box, total = 1, n+1
	}
	for k := range n {
		label := v.label(shown[k], false)
		text[k] = pad + label + pad
		if k == at && v.cursor {
			text[k] = spaces(len(pad)-1) + "❯ " + label + " "
		}
		cells[k] = ansi.StringWidth(text[k])
		total += cells[k]
	}
	m := n
	if v.submit != "" {
		m = n - 1
	}
	first, last := 0, m-1
	if total > cols && m > 0 {
		cols -= box
		if m < n {
			cols -= cells[m] + 1
		}
		first = min(at, m-1)
		last = first
		used := cells[first] + 2 + 4*box
		grew := true
		if at == m && used > cols {
			first, grew = m, false
		}
		for grew {
			grew = false
			if last < m-1 && used+1+cells[last+1] <= cols {
				last++
				used += 1 + cells[last]
				grew = true
			}
			if first > 0 && used+1+cells[first-1] <= cols {
				first--
				used += 1 + cells[first]
				grew = true
			}
		}
	}
	var row strings.Builder
	cell, wall, left, right := 0, false, -1, -1
	gap := func() {
		if wall {
			row.WriteString(v.box.v)
		} else {
			row.WriteString(" ")
		}
		cell++
		wall = false
	}
	tab := func(k int) {
		t := text[k]
		if k == at {
			t = Focus.Render(t)
			if framed {
				left, right, wall = cell-1, cell+cells[k], true
			}
		}
		row.WriteString(t)
		cell += cells[k]
	}
	if first > 0 {
		row.WriteString(Muted.Render("<"))
		cell = 1
		if framed {
			row.WriteString(" ")
			cell = 2
		}
	}
	if framed {
		wall = first == at
		gap()
	}
	for k := first; k <= last; k++ {
		if k > first {
			wall = wall || framed && k == at
			gap()
		}
		tab(k)
	}
	if last < m-1 {
		if framed {
			gap()
			row.WriteString(" ")
			cell++
		}
		row.WriteString(Muted.Render(">"))
		cell++
	}
	if m < n {
		// A gap parts the submit entry from the tabs before it; with none
		// shown, the opening gap is its wall.
		if m > 0 {
			wall = wall || framed && m == at
			gap()
		}
		tab(m)
	}
	if framed {
		gap()
	}
	return strings.TrimRight(row.String(), " "), left, right
}

// columnLine is a row of a column: a blank, a section's heading, a tab, the
// active tab between the top and bottom of its box, or the submit item.
type columnLine struct {
	kind columnKind
	i    int // the section or the entry
}

type columnKind int

const (
	columnBlank columnKind = iota
	columnHead
	columnTab
	columnActive
	columnTop
	columnBottom
	columnSubmit
	columnFavorites
)

// columnLines lists the column's rows, and which of them the active tab, or
// the box around it, starts at.
func (v level) columnLines() ([]columnLine, int) {
	var lines []columnLine
	head, active := -1, 0
	// Favorites head the column even when there are none.
	if v.starred != "" {
		lines = append(lines, columnLine{kind: columnFavorites})
		head = -2
	}
	for _, i := range v.order() {
		if v.skips(i) {
			continue
		}
		if i == len(v.tabs) {
			lines = append(lines, columnLine{kind: columnBlank})
			if i == *v.active {
				active = len(lines)
			}
			lines = append(lines, columnLine{columnSubmit, i})
			continue
		}
		section := v.section[i]
		if v.favorite(i) {
			section = -2
		}
		if section != head {
			head = section
			if len(lines) > 0 {
				lines = append(lines, columnLine{kind: columnBlank})
			}
			if head >= 0 && v.heads[head] != "" {
				lines = append(lines, columnLine{columnHead, head})
			}
		}
		switch {
		case i == *v.active && v.panel():
			active = len(lines)
			lines = append(lines, columnLine{kind: columnTop}, columnLine{columnActive, i}, columnLine{kind: columnBottom})
		case i == *v.active:
			active = len(lines)
			lines = append(lines, columnLine{columnActive, i})
		default:
			lines = append(lines, columnLine{columnTab, i})
		}
	}
	return lines, active
}

// columnWidth fits the widest label the column can show, with its largest
// count, so that changes do not move the panel.
func (v level) columnWidth() int {
	cells := 0
	for k, label := range v.heads {
		cells = max(cells, 2+ansi.StringWidth(label+v.sectionTally(k, true).String())+2)
	}
	if v.starred != "" {
		cells = max(cells, 2+ansi.StringWidth(v.starred)+2)
	}
	for i := range v.entries() {
		indent := 4
		if i == len(v.tabs) {
			indent = 2
		}
		cells = max(cells, indent+ansi.StringWidth(v.label(i, true))+2)
		// Any tab may become a favorite, which names its section.
		if v.starred != "" && i < len(v.tabs) {
			cells = max(cells, 4+ansi.StringWidth(v.favoriteLabel(i, true, 1<<16))+2)
		}
	}
	return cells
}

// favoriteLabel returns tab i's label as a favorite in cells: its section's
// label before it, since tabs of different sections may share a label. The
// section's label gives way first, down to its first character.
func (v level) favoriteLabel(i int, widest bool, cells int) string {
	section, rest := v.heads[v.section[i]], " - "+v.label(i, widest)
	if section == "" {
		return v.label(i, widest)
	}
	if ansi.StringWidth(section+rest) > cells {
		// Three cells hold any first character with the ellipsis.
		section = clip(section, max(cells-ansi.StringWidth(rest), 3))
	}
	return section + rest
}

func (v level) sectionTally(k int, widest bool) tally {
	var t tally
	for i, tab := range v.tabs {
		if v.section[i] == k {
			t.add(tab.Page.tally(widest))
		}
	}
	return t
}

// column draws the column beside a panel around block, which grows to the
// column's rows while there is room. The column scrolls to keep the active
// tab in view. With no page beside it, each tab's description takes the
// panel's place.
func (v level) column(block []string, capacity int) []string {
	b, cells := v.box, v.cells
	width := v.width - cells - 4
	bare := !v.panel()
	described := bare && v.page() != nil
	lines, active := v.columnLines()
	limit := len(lines)
	if capacity >= 0 {
		limit = min(limit, capacity)
	}
	for len(block) < limit {
		block = append(block, "")
	}
	span, side := 3, b.v
	if bare {
		span, side = 1, " "
	}
	off := max(active+span-len(block), 0)
	top, bottom := spaces(width+4), spaces(width+4)
	if !bare {
		top = b.cap(v.tabs[*v.active].Label, width+4, Muted)
		bottom = b.bl + b.rule(width+2) + b.br
	}
	rows := []string{spaces(cells) + top}
	for r, row := range block {
		line := columnLine{kind: columnBlank}
		if off+r < len(lines) {
			line = lines[off+r]
		}
		if described {
			row = ""
			if line.kind == columnTab || line.kind == columnActive {
				row = Muted.Render(clip(v.tabs[line.i].Description, width))
			}
		}
		rows = append(rows, v.columnCell(line, bare)+padTo(row, width)+" "+side)
	}
	return append(rows, spaces(cells)+bottom)
}

// columnCell draws a column row with the panel's wall beside it, if there is
// a panel.
func (v level) columnCell(line columnLine, bare bool) string {
	b, cells := v.box, v.cells
	wall := b.v
	if bare {
		wall = " "
	}
	indent, role, label := 4, Role(-1), ""
	switch line.kind {
	case columnTop:
		return b.tl + b.rule(cells-1) + b.br + " "
	case columnBottom:
		return b.bl + b.rule(cells-1) + b.tr + " "
	case columnHead:
		indent, role, label = 2, Subhead, v.heads[line.i]+v.sectionTally(line.i, false).String()
	case columnFavorites:
		indent, role, label = 2, Subhead, v.starred
	case columnSubmit:
		indent, label = 2, v.label(line.i, false)
	case columnTab, columnActive:
		label = v.label(line.i, false)
		if v.favorite(line.i) {
			label = v.favoriteLabel(line.i, false, cells-indent-2)
		}
	default:
		return spaces(cells) + wall + " "
	}
	label = clip(label, cells-indent-2)
	lead, seg := spaces(indent-1), " "+label+" "
	if line.kind == columnActive {
		role = Focus
		if !bare {
			wall, lead = " ", b.v+lead[1:]
		}
	}
	focused := v.cursor && (line.kind == columnActive || line.kind == columnSubmit && line.i == *v.active)
	if focused {
		lead, seg, role = lead[:len(lead)-1], "❯ "+label+" ", Focus
	}
	rest := spaces(cells - ansi.StringWidth(lead+seg))
	if role >= 0 {
		seg = role.Render(seg)
	}
	return lead + seg + rest + wall + " "
}

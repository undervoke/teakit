package teakit

import (
	"fmt"
	"slices"
	"strings"
)

// paneRows lays out a pane's items and draws their window when they do not fit.
type paneRows struct {
	all    []string
	window func(room int) []string
	apart  bool // the first row sets the rows apart from the text above
}

func (r paneRows) draw(room int) []string {
	if room < len(r.all) {
		return r.window(room)
	}
	return r.all
}

// under lays r out below top, which stays as r scrolls.
func (r paneRows) under(top []string) paneRows {
	if len(top) == 0 {
		return r
	}
	return paneRows{
		all: slices.Concat(top, r.all),
		window: func(room int) []string {
			if room <= len(top) {
				return r.draw(room)
			}
			return slices.Concat(top, r.draw(room-len(top)))
		},
	}
}

// frame fits chrome and items in the host's height.
type frame struct {
	above, below []string
	items        paneRows
	room         int
}

// fit sets the room for items, making space by cutting the top rows of
// the text above first and then the bottom rows of the hint.
func (f frame) fit(head []string, height int) frame {
	f.above = slices.Concat(head, f.above)
	room := height - len(f.above) - len(f.below)
	if height <= 0 || room >= len(f.items.all) {
		return f
	}
	least := min(len(f.items.all), 5) // three rows between the two counts
	cutAbove := min(max(least-room, 0), len(f.above))
	f.above = f.above[cutAbove:]
	room += cutAbove
	cutBelow := min(max(least-room, 0), len(f.below))
	f.below = f.below[:len(f.below)-cutBelow]
	f.room = room + cutBelow
	return f
}

func (f frame) lines() []string {
	return slices.Concat(f.above, f.items.draw(f.room), f.below)
}

func (f frame) view() string { return strings.Join(f.lines(), "\n") }

// rows holds the numbered options or form fields. Item i's own rows are
// items[from[i]:to[i]].
type rows struct {
	items    []string
	from, to []int
	cursor   int      // the item the cursor is on
	row      int      // the row of items the cursor is on
	lead     int      // how many rows above row show with it where they fit
	groups   []*Group // the context of each row, including headers and separators
	heads    map[*Group]span
}

// add appends the next item.
func (r *rows) add(g *Group, item []string) {
	r.from = append(r.from, len(r.items))
	r.addLines(g, item...)
	r.to = append(r.to, len(r.items))
}

func (r *rows) addLines(g *Group, lines ...string) {
	r.items = append(r.items, lines...)
	for range lines {
		r.groups = append(r.groups, g)
	}
}

func (r *rows) header(g *Group, lines []string) {
	if r.heads == nil {
		r.heads = make(map[*Group]span)
	}
	r.heads[g] = span{len(r.items), len(r.items) + len(lines)}
	r.addLines(g, lines...)
}

func (r *rows) separator(g *Group, labels []string, width int) {
	for _, label := range labels {
		if label == "" {
			label = strings.Repeat("─", min(width, 15))
		}
		r.addLines(g, strings.Split(Muted.Render(Wrap(label, width)), "\n")...)
	}
}

// window returns room of the items' rows, those around the cursor's item, or
// around the cursor's row when the item does not fit. With three rows or
// more, the first and last of them count the items that begin outside the
// rows between.
func (r rows) window(room int) []string {
	if len(r.from) == 0 {
		return r.items[:room] // trailing separators on an empty list
	}
	count := 0
	if room >= 3 {
		count = 1
	}
	top := (r.from[r.cursor] + r.to[r.cursor] - room) / 2
	top = max(min(top, r.row-r.lead-count), r.row-room+1+count)
	top = max(min(top, len(r.items)-room), 0)
	if len(r.heads) > 0 {
		return r.groupWindow(top, room, count)
	}
	end := top + room
	shown := planWindow(len(r.items), top, room, 0, nil).draw(r.items)
	if count == 0 {
		return shown
	}
	before, after := r.hidden(top, end-1)
	if top > 0 && before > 0 {
		shown[0] = more("↑", before)
	}
	if end < len(r.items) && after > 0 {
		shown[room-1] = more("↓", after)
	}
	return shown
}

func (r rows) hidden(top, bottom int) (int, int) {
	var before, after int
	for i, row := range r.from {
		switch {
		case i == r.cursor:
		case row <= top:
			before++
		case row >= bottom:
			after++
		}
	}
	return before, after
}

func more(dir string, n int) string {
	return Muted.Render(fmt.Sprintf("  %s %d more", dir, n))
}

func (r rows) groupWindow(top, room, count int) []string {
	for {
		var heads []span
		for g := r.groups[top]; g != nil; g = g.parent {
			if h, ok := r.heads[g]; ok && h.from < top {
				heads = append(heads, span{h.from, min(h.to, top)})
			}
		}
		before, _ := r.hidden(top-1, len(r.items))
		up := 0
		if count > 0 && before > 0 {
			up = 1
		}
		reserve := 0
		if r.cursor+1 < len(r.from) {
			reserve = count
		}
		w := planWindow(len(r.items), top, room-up, room-up-reserve-1, heads)
		_, after := r.hidden(top-1, w.to-1)
		down := count > 0 && after > 0 && w.to < len(r.items)
		// A pinned header can shorten the body. Advance until the focused
		// row fits, and reconsider the ancestors of the new top each time.
		if r.row >= w.to || down && r.row == w.to-1 && top < r.row {
			top += max(1, r.row-w.to+1)
			continue
		}
		shown := w.draw(r.items)
		if down && r.row != w.to-1 {
			shown[len(shown)-1] = more("↓", after)
		}
		if up > 0 {
			shown = append([]string{more("↑", before)}, shown...)
		}
		return shown
	}
}

// span is the rows from one up to another.
type span struct{ from, to int }

type rowWindow struct {
	span
	heads []span // nearest first
}

// planWindow spends up to capacity on pinned rows, nearest first, and the
// remaining room on contiguous rows starting at top.
func planWindow(total, top, room, capacity int, heads []span) rowWindow {
	w := rowWindow{span: span{from: top}}
	for _, h := range heads {
		if capacity == 0 {
			break
		}
		n := min(h.to-h.from, capacity)
		w.heads = append(w.heads, span{h.from, h.from + n})
		room, capacity = room-n, capacity-n
	}
	w.to = min(top+room, total)
	return w
}

func (w rowWindow) draw(lines []string) []string {
	var shown []string
	for i := len(w.heads) - 1; i >= 0; i-- {
		h := w.heads[i]
		shown = append(shown, lines[h.from:h.to]...)
	}
	return append(shown, lines[w.from:w.to]...)
}

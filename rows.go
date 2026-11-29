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
}

func (r paneRows) draw(room int) []string {
	if room < len(r.all) {
		return r.window(room)
	}
	return r.all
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
	cursor   int // the item the cursor is on
	row      int // the row of items the cursor is on
}

// add appends the next item.
func (r *rows) add(item []string) {
	r.from = append(r.from, len(r.items))
	r.items = append(r.items, item...)
	r.to = append(r.to, len(r.items))
}

// window returns room of the items' rows, those around the cursor's item, or
// around the cursor's row when the item does not fit. With three rows or
// more, the first and last of them count the items that begin outside the
// rows between.
func (r rows) window(room int) []string {
	count := 0
	if room >= 3 {
		count = 1
	}
	top := (r.from[r.cursor] + r.to[r.cursor] - room) / 2
	top = max(min(top, r.row-count), r.row-room+1+count)
	top = max(min(top, len(r.items)-room), 0)
	end := top + room
	shown := slices.Clone(r.items[top:end])
	if count == 0 {
		return shown
	}
	var before, after int
	for i, row := range r.from {
		switch {
		case i == r.cursor:
		case row <= top:
			before++
		case row >= end-1:
			after++
		}
	}
	if top > 0 && before > 0 {
		shown[0] = Muted.Render(fmt.Sprintf("  ↑ %d more", before))
	}
	if end < len(r.items) && after > 0 {
		shown[room-1] = Muted.Render(fmt.Sprintf("  ↓ %d more", after))
	}
	return shown
}

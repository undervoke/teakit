package teakit

import (
	"fmt"
	"slices"
	"strings"
)

// Group holds items and child groups. A nil group places an item at the root;
// an empty Label adds neither a header nor indentation, but still separates
// its run and is a jump target. Groups and direct items show in
// first-appearance order among siblings.
type Group struct {
	Label string
	// Tail places the group after the ordinary groups and items at its level.
	Tail bool

	parent *Group
}

// Child makes a group inside g.
func (g *Group) Child(label string) *Group { return &Group{Label: label, parent: g} }

// labels returns the labels of g and of the groups around it, from the
// outermost in, without the empty ones.
func (g *Group) labels() []string {
	if g == nil {
		return nil
	}
	if g.Label == "" {
		return g.parent.labels()
	}
	return append(g.parent.labels(), g.Label)
}

const groupIndent = "  "

// indent is how far an item of g is drawn in.
func (g *Group) indent() int { return len(groupIndent) * len(g.labels()) }

// Option is a numbered option. Before draws separators before this option
// and any headers it introduces; an empty string draws a line.
type Option struct {
	Label  string
	Group  *Group
	Before []string
	// Form gives Enter to the enclosing Form instead of the item; the zero
	// value or an item outside a Form keeps its usual keys.
	Form FormRole
	// Note follows the label, in the Muted role.
	Note string
	// ReadOnly is why this option cannot be changed or picked anew. It can
	// still be focused, and a select field can keep an existing pick.
	ReadOnly string
	// Excluded omits the option from display without shifting input indices,
	// and cannot satisfy a prerequisite.
	Excluded bool
	// Keywords is text that a search filter matches the option by besides
	// its label, note, and groups; it is not shown.
	Keywords string
	// Unfocusable shows the option while the cursor passes over it, so it is
	// never picked or changed, and checking all leaves it as it is. A list of
	// only such options takes no cursor, as an empty one. It has no number
	// unless ReadOnly says why it cannot be picked; that number picks nothing.
	Unfocusable bool
	// Requires holds indices of earlier options that a checkbox needs
	// checked, or that a ToggleRow needs on.
	Requires []int
}

// option is how a row, which embeds its Option, gives it to Rows.
func (o *Option) option() *Option { return o }

// groupTree keeps display positions separate from input indices.
type groupTree struct {
	order   []int
	stops   []int      // the items of order the cursor stops at
	numbers []int      // the items of order that show a number
	paths   [][]*Group // by input index, from the root down
}

func buildTree(n int, group func(int) *Group, include func(int) bool) groupTree {
	t := groupTree{order: make([]int, 0, n), paths: make([][]*Group, n)}
	type entry struct {
		group *Group
		item  int
	}
	children := make(map[*Group][]entry)
	paths := map[*Group][]*Group{nil: nil}
	var link func(*Group) []*Group
	link = func(g *Group) []*Group {
		if path, found := paths[g]; found {
			return path
		}
		path := append(slices.Clone(link(g.parent)), g)
		paths[g] = path
		children[g.parent] = append(children[g.parent], entry{group: g})
		return path
	}
	for i := range n {
		if include != nil && !include(i) {
			continue
		}
		g := group(i)
		t.paths[i] = link(g)
		children[g] = append(children[g], entry{item: i})
	}
	var walk func(*Group)
	walk = func(g *Group) {
		for _, e := range children[g] {
			switch {
			case e.group == nil:
				t.order = append(t.order, e.item)
			case !e.group.Tail:
				walk(e.group)
			}
		}
		for _, e := range children[g] {
			if e.group != nil && e.group.Tail {
				walk(e.group)
			}
		}
	}
	walk(nil)
	t.stops, t.numbers = t.order, t.order
	return t
}

// addLast puts a pane's own final item outside the group tree.
func (t *groupTree) addLast() {
	t.stops = append(slices.Clone(t.stops), len(t.paths))
	t.numbers = append(slices.Clone(t.numbers), len(t.paths))
	t.order = append(t.order, len(t.paths))
	t.paths = append(t.paths, nil)
}

func optionsTree(options []Option, input bool) groupTree {
	n := len(options)
	if input && n > 0 {
		n--
	}
	t := buildTree(n, func(i int) *Group { return options[i].Group }, func(i int) bool { return !options[i].Excluded })
	t.stops = slices.DeleteFunc(slices.Clone(t.order), func(i int) bool { return options[i].Unfocusable })
	t.numbers = slices.DeleteFunc(slices.Clone(t.order), func(i int) bool { return options[i].Unfocusable && options[i].ReadOnly == "" })
	if n < len(options) {
		if options[n].Excluded {
			t.paths = append(t.paths, nil)
		} else {
			t.addLast()
		}
	}
	return t
}

// end returns the first item the cursor stops at, or the last, or cursor
// when there is none.
func (t groupTree) end(last bool, cursor int) int {
	switch {
	case len(t.stops) == 0:
		return cursor
	case last:
		return t.stops[len(t.stops)-1]
	}
	return t.stops[0]
}

// keep returns cursor, or the first item the cursor stops at where it is on
// none of them.
func (t groupTree) keep(cursor int) int {
	if slices.Contains(t.stops, cursor) {
		return cursor
	}
	return t.end(false, cursor)
}

func (t groupTree) visibleFocus(index int) int {
	if len(t.stops) > 0 && len(t.stops) < len(t.paths) && !slices.Contains(t.stops, index) {
		return t.stops[0]
	}
	return index
}

// A number counts the items that show one, so a number the cursor cannot
// stop at picks nothing.
func (t groupTree) pick(key string, cursor *int, typed *string) bool {
	items := t.stops
	if len(key) == 1 && key[0] >= '0' && key[0] <= '9' {
		items = t.numbers
	}
	pos := slices.Index(items, *cursor)
	if pos < 0 {
		pos = *cursor
	}
	numbered := moveKey(key, &pos, typed, len(items))
	if pos < 0 || pos >= len(items) || !slices.Contains(t.stops, items[pos]) {
		return false
	}
	*cursor = items[pos]
	return numbered
}

// navigate moves the cursor for a key, as pick does, or jumps for left and
// right, where page is how many items a page holds.
func (t groupTree) navigate(key string, cursor *int, typed *string, depth, page int) bool {
	if dir := groupDirection(key); dir != 0 {
		*typed = ""
		*cursor = t.jump(*cursor, dir, depth, page)
		return false
	}
	return t.pick(key, cursor, typed)
}

// groupDirection is the way left and right, and h and l, move by group.
func groupDirection(key string) int {
	switch key {
	case "left", "h":
		return -1
	case "right", "l":
		return 1
	}
	return 0
}

// jump returns the first item of the group before or after item's at depth.
// Without such a group, it moves page items instead, stopping at the ends.
func (t groupTree) jump(item, dir, depth, page int) int {
	if to, ok := t.group(item, dir, depth); ok {
		return to
	}
	pos := slices.Index(t.stops, item)
	if pos < 0 {
		return item
	}
	return t.stops[min(max(pos+dir*max(page, 1), 0), len(t.stops)-1)]
}

// at returns the position of cursor among the items it stops at, the first
// where it is on none, and how many there are.
func (t groupTree) at(cursor int) (pos, n int) {
	return max(slices.Index(t.stops, cursor), 0), len(t.stops)
}

// toGroup moves cursor to the first item of the root group before or after
// it, and reports whether there is one.
func (t groupTree) toGroup(cursor *int, dir int) (ok bool) {
	*cursor, ok = t.group(*cursor, dir, 1)
	return ok
}

// group returns the first item of the group before or after item's at
// depth, and false when there is no such group.
func (t groupTree) group(item, dir, depth int) (int, bool) {
	pos := slices.Index(t.stops, item)
	if pos < 0 {
		return item, false
	}
	depth = max(depth, 1)
	ref := func(pos int) *Group {
		path := t.paths[t.stops[pos]]
		if len(path) < depth {
			return nil
		}
		return path[depth-1]
	}
	current := ref(pos)
	for i := pos + dir; i >= 0 && i < len(t.stops); i += dir {
		if g := ref(i); g != nil && g != current {
			for i > 0 && ref(i-1) == g {
				i--
			}
			return t.stops[i], true
		}
	}
	return item, false
}

// pageSize is how many one-row items a page of room rows moves past, keeping
// the rows that count the items above and below.
func pageSize(room int) int { return max(room-2, 1) }

type listView struct {
	groupTree
	cursor  int
	before  func(i int) []string
	after   []string
	checked []bool
	gaps    bool // a form separates every pair of fields
}

// rows draws the tree's headers and separators around its focusable items.
// draw gets each item's rank among the numbered items, -1 for one without a
// number.
func (l listView) rows(width int, draw func(i, rank, width int) ([]string, int)) rows {
	type tally struct{ checked, total int }
	totals := make(map[*Group]tally)
	if l.checked != nil {
		for i, path := range l.paths {
			for _, g := range path {
				v := totals[g]
				v.total++
				if l.checked[i] {
					v.checked++
				}
				totals[g] = v
			}
		}
	}
	var r rows
	var previous []*Group
	next := 0 // numbers runs through order in the same sequence
	for pos, i := range l.order {
		path := l.paths[i]
		common := 0
		for common < min(len(previous), len(path)) && previous[common] == path[common] {
			common++
		}
		var context *Group
		if common > 0 {
			context = path[common-1]
		}
		before := l.before(i)
		r.separator(context, before, width)
		apart := common == 0 && (len(path) > 0 || len(previous) > 0)
		if pos > 0 && len(before) == 0 && (l.gaps || apart) {
			r.addLines(context, "")
		}
		pad := ""
		for depth, g := range path {
			if g.Label == "" {
				continue
			}
			if depth >= common {
				title := g.Label
				if l.checked != nil {
					v := totals[g]
					title += "  " + Muted.Render(fmt.Sprintf("%d/%d", v.checked, v.total))
				}
				r.header(g, strings.Split(Subhead.Render(indented(pad, title, width)), "\n"))
			}
			pad += groupIndent
		}
		rank := -1
		if next < len(l.numbers) && l.numbers[next] == i {
			rank = next
			next++
		}
		item, at := draw(i, rank, max(width-len(pad), 1))
		if i == l.cursor {
			r.cursor, r.row = pos, len(r.items)+at
		}
		if len(path) > 0 {
			context = path[len(path)-1]
		}
		if pad != "" {
			for j, line := range item {
				if line != "" {
					item[j] = pad + line
				}
			}
		}
		r.add(context, item)
		previous = path
	}
	r.separator(nil, l.after, width)
	return r
}

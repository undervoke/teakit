package teakit

import "slices"

// Change is a row of a container's Rows pages whose value changed, for the
// tool to show where it asks to submit them.
type Change struct {
	// Path holds the labels of the tabs, sections, and groups above the row,
	// outermost first.
	Path  []string
	Page  *Rows
	Row   int
	Label string
	// From and To are the value before and after, as the row shows them.
	From, To string
}

// reviewPage is a page whose rows the changes list, under group, which
// stands for the tabs it is in; nil for none.
type reviewPage struct {
	group *Group
	c     *Rows
}

// changes lists the rows of pages that changed, in display order.
func changes(pages []reviewPage) []Change {
	var all []Change
	for _, p := range pages {
		var head []string
		for g := p.group; g != nil; g = g.parent {
			if g.Label != "" {
				head = append([]string{g.Label}, head...)
			}
		}
		t := p.c.allTree()
		for _, i := range t.order {
			if !p.c.changed(i) {
				continue
			}
			path := slices.Clone(head)
			for _, g := range t.paths[i] {
				if g.Label != "" {
					path = append(path, g.Label)
				}
			}
			all = append(all, Change{Path: path, Page: p.c, Row: i, Label: p.c.label(i),
				From: p.c.show(i, p.c.current(i)), To: p.c.show(i, p.c.value[i])})
		}
	}
	return all
}

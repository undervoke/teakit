package teakit

// Change describes a Rows value changed in a form.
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
		for _, i := range p.c.allTree().order {
			if p.c.changed(i) {
				path := append(p.group.labels(), p.c.Rows[i].option().Group.labels()...)
				all = append(all, Change{Path: path, Page: p.c, Row: i, Label: p.c.label(i),
					From: p.c.show(i, p.c.current(i)), To: p.c.show(i, p.c.value[i])})
			}
		}
	}
	return all
}

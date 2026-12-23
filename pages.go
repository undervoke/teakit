package teakit

import (
	"slices"

	tea "charm.land/bubbletea/v2"
)

// pageSet is the pages that a layout shows at once, taken together.
type pageSet []Page

func (ps pageSet) start() {
	for _, p := range ps {
		p.start()
	}
	shareKeys(ps.reviewed(nil))
}

// returned passes on that a screen closed over the pages.
func (ps pageSet) returned() tea.Cmd {
	var cmds []tea.Cmd
	for _, p := range ps {
		cmds = append(cmds, p.returned())
	}
	return tea.Batch(cmds...)
}

func (ps pageSet) loses() bool { return slices.ContainsFunc(ps, Page.loses) }

// holds returns what each page holds.
func (ps pageSet) holds() []string {
	var each []string
	for _, p := range ps {
		each = append(each, p.held())
	}
	return each
}

func (ps pageSet) reviewed(g *Group) []reviewPage {
	var all []reviewPage
	for _, p := range ps {
		all = append(all, p.reviewed(g)...)
	}
	return all
}

func (ps pageSet) tally(widest bool) tally {
	var t tally
	for _, p := range ps {
		t.add(p.tally(widest))
	}
	return t
}

func (ps pageSet) narrow(qs []query) (int, bool) {
	n, stays := 0, false
	for _, p := range ps {
		m, also := p.narrow(qs)
		n, stays = n+m, stays || also
	}
	return n, stays
}

// find returns which page is p or gave p inside it the focus, or -1.
func (ps pageSet) find(p Page) int {
	return slices.IndexFunc(ps, func(q Page) bool { return q == p || q.open(p) })
}

// refused checks every page again, and returns the first that does not
// pass, or -1.
func (ps pageSet) refused() int {
	return slices.IndexFunc(ps, func(p Page) bool { return !p.accepted() })
}

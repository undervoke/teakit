package teakit

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// searchBox is a box whose query narrows the rows of a list as it is typed.
type searchBox struct {
	query   Input
	open    bool // the box has the focus
	matches int  // the rows that the query lets through
}

// finder is the state of a container's search box, whose matches count the
// rows that the queries down to the box let through.
type finder struct {
	searchBox
	from []spot // the focus on the active path when the box opened
}

// spot is where a container on the active path had the focus.
type spot struct {
	active int
	bar    bool
}

// query is the terms typed into one search box, with the labels of the tabs
// and sections from the box down to a page, which they match as well.
type query struct {
	terms  []string
	labels string
}

func fold(text string) string { return strings.ToLower(ansi.Strip(text)) }

// below returns qs for the page of tab i.
func (s shelf) below(qs []query, i int) []query {
	labels := "\n" + fold(s.tabs[i].Label)
	if s.left {
		labels += "\n" + fold(s.heads[s.section[i]])
	}
	out := make([]query, len(qs))
	for k, q := range qs {
		q.labels += labels
		out[k] = q
	}
	return out
}

// passes reports whether every term of each query occurs in option o's
// label, note, keywords, or groups, or in the labels below its box.
func passes(o Option, qs []query) bool {
	if len(qs) == 0 {
		return true
	}
	text := o.Label + "\n" + o.Note + "\n" + o.Keywords
	for g := o.Group; g != nil; g = g.parent {
		text += "\n" + g.Label
	}
	text = fold(text)
	for _, q := range qs {
		for _, term := range q.terms {
			if !strings.Contains(text, term) && !strings.Contains(q.labels, term) {
				return false
			}
		}
	}
	return true
}

// hide returns which options miss qs, or nil without queries.
func hide(options []Option, qs []query) []bool {
	if len(qs) == 0 {
		return nil
	}
	hidden := make([]bool, len(options))
	for i, o := range options {
		hidden[i] = !passes(o, qs)
	}
	return hidden
}

// shown returns options with the hidden ones excluded.
func shown(options []Option, hidden []bool) []Option {
	if hidden == nil {
		return options
	}
	options = slices.Clone(options)
	for i, h := range hidden {
		options[i].Excluded = options[i].Excluded || h
	}
	return options
}

// reach counts the rows of page p that pass qs, without the search boxes
// inside p, and reports whether p stays shown: a page that search does not
// narrow, such as a form, always does.
func reach(p Page, qs []query) (n int, stays bool) {
	var options []Option
	switch p := p.(type) {
	case *Choices:
		options = p.options()
	case *MultiSelect:
		options = p.Options
	case container:
		s := p.shelf()
		for i, tab := range s.tabs {
			m, ok := reach(tab.Page, s.below(qs, i))
			n, stays = n+m, stays || ok
		}
		return n, stays
	default:
		return 0, true
	}
	for _, o := range options {
		if !o.Excluded && passes(o, qs) {
			n++
		}
	}
	return n, n > 0
}

// filter hides what misses the search boxes: the rows of the pages below
// them, and the tabs left with none. outer holds the queries of the boxes
// around s. A hidden active tab gives way to the first one shown.
func (s shelf) filter(outer []query) {
	qs := outer
	if s.search != "" {
		if terms := s.find.terms(); len(terms) > 0 {
			qs = append(slices.Clone(outer), query{terms: terms})
		}
	}
	s.hidden, s.find.matches = make([]bool, len(s.tabs)), 0
	for i, tab := range s.tabs {
		below := s.below(qs, i)
		n, stays := reach(tab.Page, below)
		s.find.matches += n
		s.hidden[i] = len(qs) > 0 && !stays
		switch p := tab.Page.(type) {
		case *Choices:
			p.hidden = hide(p.options(), below)
		case *MultiSelect:
			p.hidden = hide(p.Options, below)
		case container:
			p.shelf().filter(below)
		}
	}
	if i := slices.Index(s.hidden, false); i >= 0 && s.skipped(*s.active) {
		*s.active = i
	}
}

// skipped reports that a search hides entry i.
func (s shelf) skipped(i int) bool { return i < len(s.hidden) && s.hidden[i] }

// skips reports that entry i is left out of the tabs; the active one never is.
func (s shelf) skips(i int) bool { return i != *s.active && s.skipped(i) }

// shownEntries lists the entries that the tabs show.
func (s shelf) shownEntries() []int {
	var shown []int
	for _, i := range s.order() {
		if !s.skips(i) {
			shown = append(shown, i)
		}
	}
	return shown
}

// shift returns the entry shown dir entries from the active one, around the
// ends.
func (s shelf) shift(dir int) int {
	shown := s.shownEntries()
	k := slices.Index(shown, *s.active)
	return shown[(k+dir+len(shown))%len(shown)]
}

// openFind gives the focus to the search box nearest above it on the active
// path, and reports whether there is one.
func (s shelf) openFind() bool {
	path := s.path()
	focus := len(path) - 1
	for k, level := range path {
		if level.bar {
			focus = k
			break
		}
	}
	for k := focus; k >= 0; k-- {
		if path[k].search != "" {
			path[k].showFind()
			return true
		}
	}
	return false
}

// showFind gives the focus to s's search box, keeping where it was below s
// for esc to return to.
func (s shelf) showFind() {
	path := s.path()
	s.find.from = make([]spot, len(path))
	for k, level := range path {
		s.find.from[k] = spot{*level.active, level.bar}
		level.bar = false
	}
	s.find.focus()
}

// pressFind handles a key in s's search box: enter goes to the rows, down to
// the tabs below the box, up to the container around, and esc clears the
// query and returns to where the box opened from.
func (s shelf) pressFind(msg tea.KeyPressMsg, root bool) (outcome, tea.Cmd) {
	switch msg.String() {
	case "enter":
		s.shutFind()
		s.land(false)
		s.expand()
	case "down":
		s.shutFind()
		s.bar = true
	case "up":
		if !root {
			s.shutFind()
			return outUp, nil
		}
	case "esc":
		s.find.clear()
		s.shutFind()
		level := s
		for _, at := range s.find.from {
			if at.active >= level.entries() {
				break
			}
			*level.active, level.bar = at.active, at.bar
			inner, ok := level.inner()
			if !ok {
				break
			}
			level = inner
		}
	default:
		return kept, s.find.edit(msg)
	}
	return kept, nil
}

func (s shelf) shutFind() { s.find.blur() }

func (b *searchBox) start(placeholder string) {
	*b = searchBox{query: Input{Placeholder: placeholder}}
	b.query.start()
}

// terms returns the words of the query, folded.
func (b *searchBox) terms() []string { return strings.Fields(fold(b.query.Value)) }

func (b *searchBox) focus() {
	b.open = true
	b.query.text.Focus()
}

func (b *searchBox) blur() {
	b.open = false
	b.query.text.Blur()
}

func (b *searchBox) clear() {
	b.query.text.SetValue("")
	b.query.Value = ""
	b.query.fit()
}

func (b *searchBox) edit(msg tea.Msg) tea.Cmd { return b.query.edit(msg) }

// lines draws the box cells wide: the query, or the placeholder, and while
// the box has the focus or a query, how many rows it lets through, where
// that leaves room for the text.
func (b *searchBox) lines(cells int) []string {
	bx := lightBox
	if b.open {
		bx = heavyBox
	}
	inner := cells - 4
	text := inner - 3 // after the magnifier
	count := ""
	if b.open || b.query.Value != "" {
		count = fmt.Sprintf("%d matches", b.matches)
		if b.matches == 1 {
			count = "1 match"
		}
		shown := b.query.Value
		if shown == "" {
			shown = b.query.Placeholder
		}
		if text-ansi.StringWidth(count)-1 <= ansi.StringWidth(shown) {
			count = ""
		}
	}
	if count != "" {
		text -= ansi.StringWidth(count) + 1
	}
	// The cursor takes a cell past the end of the text.
	b.query.room = max(text-1, 1)
	b.query.fit()
	row := "⌕  " + b.query.view()
	if count != "" {
		row = padTo(row, inner-ansi.StringWidth(count)-1) + " " + Muted.Render(count)
	}
	return []string{
		bx.tl + bx.rule(cells-2) + bx.tr,
		bx.v + " " + padTo(row, inner) + " " + bx.v,
		bx.bl + bx.rule(cells-2) + bx.br,
	}
}

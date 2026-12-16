package teakit

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// searchFilter is a query, hidden until / calls it, that narrows the items
// of a place as it is typed. It is on while the caret is in it or while it
// holds a query, applied with the caret off; esc releases it.
type searchFilter struct {
	query   Input
	caret   bool // keys edit the query, and the focus is on its line
	matches int  // the items that the query lets through
}

// filterHint replaces a screen's hint while the caret is in a filter.
const filterHint = "type to filter · enter apply · esc clear"

// hint returns the hint of a place with the filter, which is other but while
// the caret is in it. A nil filter is one the place does not have.
func (f *searchFilter) hint(other string) string {
	if f != nil && f.caret {
		return filterHint
	}
	return other
}

// listFilter is the search filter of a list, whose cursor it moves.
type listFilter struct {
	searchFilter
	from int // the cursor when / called the filter
}

// callAt puts the caret in the filter, keeping the cursor for esc to put
// back.
func (f *listFilter) callAt(cursor int) {
	f.from = cursor
	f.call()
}

// press handles a key while the caret is in the filter of the list that tree
// gives. Applying the filter goes to the first or last item it lets through.
func (f *listFilter) press(msg tea.KeyPressMsg, cursor *int, tree func() groupTree) tea.Cmd {
	move, cmd := f.typed(msg, len(tree().stops) > 0)
	switch move {
	case filterFirst, filterLast:
		*cursor = tree().end(move == filterLast, *cursor)
	case filterBack:
		*cursor = f.from
	}
	*cursor = tree().keep(*cursor)
	return cmd
}

// tabsFilter is the state of a container's search filter, whose matches
// count the rows that the queries down to it let through.
type tabsFilter struct {
	searchFilter
	from []spot // the focus on the active path when / called the filter
}

// spot is where a container on the active path had the focus.
type spot struct {
	active int
	bar    bool
}

// query is the terms typed into one search filter, with the labels of the
// tabs and sections from its container down to a page, which they match as
// well.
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
// label, note, keywords, or groups, or in the labels below its container.
func passes(o Option, qs []query) bool {
	if len(qs) == 0 {
		return true
	}
	text := fold(strings.Join(append(o.Group.labels(), o.Label, o.Note, o.Keywords), "\n"))
	for _, q := range qs {
		for _, term := range q.terms {
			if !strings.Contains(text, term) && !strings.Contains(q.labels, term) {
				return false
			}
		}
	}
	return true
}

// hide returns which options miss qs, how many pass, and whether any does.
func hide(options []Option, qs []query) (hidden []bool, n int, stays bool) {
	hidden = make([]bool, len(options))
	for i, o := range options {
		hidden[i] = !passes(o, qs)
		if !o.Excluded && !hidden[i] {
			n++
		}
	}
	return hidden, n, n > 0
}

// narrowPages counts the rows below that pass qs, without the filters of s
// and of the containers inside it, and then hides what misses them.
func (s shelf) narrowPages(qs []query) (n int, stays bool) {
	for i, tab := range s.tabs {
		m, ok := tab.Page.narrow(s.below(qs, i))
		n, stays = n+m, stays || ok
	}
	s.refilter(qs)
	return n, stays
}

// refilter hides what misses the containers' filters: the rows of the pages
// below them, and the tabs left with none. outer holds the queries of the
// filters around s. A hidden active tab gives way to the first one shown.
func (s shelf) refilter(outer []query) {
	qs := outer
	if terms := s.filter.terms(); len(terms) > 0 {
		qs = append(slices.Clone(outer), query{terms: terms})
	}
	s.hidden, s.filter.matches = make([]bool, len(s.tabs)), 0
	for i, tab := range s.tabs {
		n, stays := tab.Page.narrow(s.below(qs, i))
		s.filter.matches += n
		s.hidden[i] = len(qs) > 0 && !stays
	}
	if i := slices.Index(s.hidden, false); i >= 0 && s.skipped(*s.active) {
		*s.active = i
	}
}

func (s shelf) skipped(i int) bool { return i < len(s.hidden) && s.hidden[i] }

// skips reports that entry i is left out of the tabs; the active one never is.
func (s shelf) skips(i int) bool { return i != *s.active && s.skipped(i) }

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

// narrow returns options with those hidden, or that miss the query,
// excluded, and counts the matches.
func (f *searchFilter) narrow(options []Option, hidden []bool) []Option {
	qs := []query{{terms: f.terms()}}
	options, f.matches = slices.Clone(options), 0
	for i := range options {
		o := &options[i]
		o.Excluded = o.Excluded || i < len(hidden) && hidden[i] || !passes(*o, qs)
		if !o.Excluded {
			f.matches++
		}
	}
	return options
}

// shows reports whether an entry is left to put the focus on.
func (s shelf) shows() bool { return slices.Contains(s.hidden, false) }

// callFilter puts the caret in the filter of the nearest container around
// the focus that has one, keeping where the focus was for esc to put back,
// and reports whether one did.
func (s shelf) callFilter() bool {
	if s.focusedPage().callFilter() {
		return true
	}
	if !s.filters {
		return false
	}
	s.filter.from = nil
	for _, level := range s.path() {
		s.filter.from = append(s.filter.from, spot{*level.active, level.bar})
	}
	s.bar = false
	s.filter.call()
	return true
}

// releaseFilter releases the innermost filter on around the focus, and
// reports whether one was on.
func (s shelf) releaseFilter() bool {
	if s.focusedPage().releaseFilter() {
		return true
	}
	on := s.filter.on()
	if on {
		s.filter.release()
	}
	return on
}

// typeFilter handles a key while the caret is in s's filter. Applying it
// puts the focus on the tabs, on the active one; esc puts back the focus
// from before /.
func (s shelf) typeFilter(msg tea.KeyPressMsg) (outcome, tea.Cmd) {
	move, cmd := s.filter.typed(msg, s.shows())
	switch move {
	case filterFirst, filterLast:
		s.bar = true
	case filterBack:
		level := s
		for _, at := range s.filter.from {
			if at.active >= len(level.tabs) {
				break
			}
			*level.active, level.bar = at.active, at.bar
			inner, ok := level.inner()
			if !ok {
				break
			}
			level = inner
		}
	}
	return kept, cmd
}

// filterMove is where a key typed into a filter leaves the focus.
type filterMove int

const (
	filterStays filterMove = iota // the key edited the query, or did nothing
	filterFirst                   // on the first item shown
	filterLast                    // on the last item shown
	filterBack                    // released, back where / found it
)

func (f *searchFilter) start() {
	*f = searchFilter{}
	f.query.start()
}

// on reports whether the filter is typed in or applied.
func (f *searchFilter) on() bool { return f.caret || f.query.Value != "" }

// terms returns the words of the query, folded.
func (f *searchFilter) terms() []string { return strings.Fields(fold(f.query.Value)) }

// call puts the caret in the filter, in the query it holds.
func (f *searchFilter) call() {
	f.caret = true
	f.query.text.Focus()
}

// release clears the query and hides the filter.
func (f *searchFilter) release() {
	f.caret = false
	f.query.text.SetValue("")
	f.query.Value = ""
	f.query.text.Blur()
	f.query.fit()
}

// typed handles a key while the caret is on. Enter and down apply the query
// for the focus to go to the first item shown, and up to the last; with no
// query they release it as esc does, and with nothing shown they do
// nothing. Other keys edit the query.
func (f *searchFilter) typed(msg tea.KeyPressMsg, shows bool) (filterMove, tea.Cmd) {
	switch key := msg.String(); key {
	case "enter", "down", "up":
		if len(f.terms()) > 0 && !shows {
			return filterStays, nil
		}
		f.leave()
		switch {
		case !f.on():
			return filterBack, nil
		case key == "up":
			return filterLast, nil
		}
		return filterFirst, nil
	case "esc":
		f.release()
		return filterBack, nil
	}
	return filterStays, f.query.edit(msg)
}

// leave turns the caret off as the focus leaves the filter by another key,
// keeping the query, or releasing the filter where there is none.
func (f *searchFilter) leave() {
	if len(f.terms()) == 0 {
		f.release()
		return
	}
	f.caret = false
	f.query.text.Blur()
}

// shows reports whether the filter's box is drawn: while the filter is on,
// or all the time where the place keeps it shown.
func (f *searchFilter) shows(kept bool) bool { return kept || f.on() }

// filterRows is how many rows the filter's box takes.
const filterRows = 3

// lines draws the filter's box cells wide while it shows, nil otherwise: the
// query, with the caret while it is typed in, and how many items it lets
// through while it is on, where that leaves room for the text. The box is
// heavy while the caret is in it.
func (f *searchFilter) lines(cells int, kept bool) []string {
	if !f.shows(kept) {
		return nil
	}
	bx := lightBox
	if f.caret {
		bx = heavyBox
	}
	inner := cells - 4
	text := inner - 3 // after the magnifier
	count := ""
	if f.on() {
		count = fmt.Sprintf("%d matches", f.matches)
		if f.matches == 1 {
			count = "1 match"
		}
		if text-ansi.StringWidth(count)-1 <= ansi.StringWidth(f.query.Value) {
			count = ""
		}
	}
	if count != "" {
		text -= ansi.StringWidth(count) + 1
	}
	// The caret takes a cell past the end of the text.
	f.query.room = max(text-1, 1)
	f.query.fit()
	row := "⌕  " + f.query.view()
	if count != "" {
		row = padTo(row, inner-ansi.StringWidth(count)-1) + " " + Muted.Render(count)
	}
	return []string{
		bx.tl + bx.rule(cells-2) + bx.tr,
		bx.v + " " + padTo(row, inner) + " " + bx.v,
		bx.bl + bx.rule(cells-2) + bx.br,
	}
}

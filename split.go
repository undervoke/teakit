package teakit

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// Split shows two pages side by side within a Border, and with Below a third
// under them, each with its own title, body, and keys, the focus in one of
// them at a time. Tab and Shift+Tab move the focus to the next page and the
// one before, around the ends, outside text. Up and Down stay in a page on
// the side where Below meets the others. A page that completes inside does
// nothing more; a declaration in Option.Form goes to the Form holding
// the split, and the Form's checks give the first page refused the focus.
// What one page does to the other is the tool's, through OnChange. Where a
// page would be narrower than 20 cells, only the one of Left and Right that
// had the focus last shows. Use it as a ScreenStack's or a Form's Screen, or
// as the page of a container's tab.
type Split struct {
	Title string
	// Body is the explanation under the title; nil for none.
	Body        func(width int) string
	Left, Right Page
	Border      Border
	// Below is shown under both pages, outside the Border, where it stays as
	// they scroll, such as a Select whose option submits them both; nil for
	// none. A container's filter does not narrow it.
	Below Page
	// OnChange runs after a key or an edit changes what a page holds, with
	// 0 for Left, 1 for Right, and 2 for Below. It may change what the other
	// pages hold.
	OnChange func(page int)
	// Hint is shown in a page without one.
	Hint string

	blank
	at     int // the page with the focus
	side   int // the one of Left and Right that has the focus, or had it last
	width  int
	widths []int // the width of each page side by side; nil for one at a time
}

// below is the position of Below among the pages.
const below = 2

func (s *Split) pages() []Page {
	if s.Below == nil {
		return []Page{s.Left, s.Right}
	}
	return []Page{s.Left, s.Right, s.Below}
}

// focus gives page k the focus.
func (s *Split) focus(k int) {
	s.at = k
	if k != below {
		s.side = k
	}
}

// focused returns the page with the focus.
func (s *Split) focused() Page { return s.pages()[s.at] }

func (s *Split) start() {
	s.focus(0)
	for _, p := range s.pages() {
		p.start()
	}
	shareKeys(s.reviewed(nil))
}

// returned passes on that a screen closed over the split, as a container that
// is the screen learns it.
func (s *Split) returned() tea.Cmd {
	var cmds []tea.Cmd
	for _, p := range s.pages() {
		cmds = append(cmds, p.returned())
	}
	return tea.Batch(cmds...)
}

// resize gives Left and Right their widths side by side, or the whole width
// where they show one at a time, as Below has.
func (s *Split) resize(width int) {
	s.width, s.widths = width, nil
	if inner := width - s.Border.spare(2); inner/2 >= minColumn {
		s.widths = []int{inner / 2, inner - inner/2}
	}
	for k, p := range s.pages() {
		p.resize(s.widthOf(k))
	}
}

// widthOf returns the width of page k.
func (s *Split) widthOf(k int) int {
	if s.widths == nil || k == below {
		return s.width
	}
	return s.widths[k]
}

func (s *Split) land(last bool) {
	s.focus(0)
	if last {
		s.focus(len(s.pages()) - 1)
	}
	s.focused().land(last)
}

func (s *Split) entering() bool { return s.focused().entering() }

func (s *Split) scrolls() bool { return s.focused().scrolls() }

func (s *Split) loses() bool {
	return slices.ContainsFunc(s.pages(), Page.loses)
}

func (s *Split) held() string { return strings.Join(s.holds(), "\x1e") }

// holds returns what each page holds.
func (s *Split) holds() []string {
	var each []string
	for _, p := range s.pages() {
		each = append(each, p.held())
	}
	return each
}

func (s *Split) reviewed(g *Group) []reviewPage {
	var all []reviewPage
	for _, p := range s.pages() {
		all = append(all, p.reviewed(g)...)
	}
	return all
}

func (s *Split) tally(widest bool) tally {
	var t tally
	for _, p := range s.pages() {
		t.add(p.tally(widest))
	}
	return t
}

func (s *Split) narrow(qs []query) (int, bool) {
	n, stays := s.Left.narrow(qs)
	m, also := s.Right.narrow(qs)
	return n + m, stays || also
}

func (s *Split) filterAt() *searchFilter            { return s.focused().filterAt() }
func (s *Split) linked() Page                       { return s.focused().linked() }
func (s *Split) opened() (Screen, func())           { return s.focused().opened() }
func (s *Split) callFilter() bool                   { return s.focused().callFilter() }
func (s *Split) releaseFilter() bool                { return s.focused().releaseFilter() }
func (s *Split) switchNearest(left, back bool) bool { return s.focused().switchNearest(left, back) }

func (s *Split) open(p Page) bool {
	for k, q := range s.pages() {
		if q == p || q.open(p) {
			s.focus(k)
			return true
		}
	}
	return false
}

// accepted checks every page again, and gives the focus to the first that
// does not pass.
func (s *Split) accepted() bool {
	for k, p := range s.pages() {
		if !p.accepted() {
			s.focus(k)
			return false
		}
	}
	return true
}

func (s *Split) press(msg tea.KeyPressMsg, e edges, room func() int) (outcome, tea.Cmd) {
	key := msg.String()
	if !s.entering() {
		switch key {
		case "tab":
			s.focus(Move(s.at, 1, len(s.pages())))
			return kept, nil
		case "shift+tab":
			s.focus(Move(s.at, -1, len(s.pages())))
			return kept, nil
		}
	}
	before := s.holds()
	e.step = false
	// A page leaves only on the sides where no other page is.
	e.left = e.left && s.at != 1
	e.up = e.up && s.at != below
	e.down = e.down && (s.Below == nil || s.at == below)
	out, cmd := s.focused().press(msg, e, func() int {
		height, _, under := s.share(room())
		switch {
		case s.at == below:
			height = under
		case s.framed() && height > 2:
			height -= 2
		}
		if height == 0 {
			return 0
		}
		return pageFrame(s.focused(), s.widthOf(s.at), height, true).room
	})
	s.changed(before)
	if out == completed || out == outLink && s.open(s.linked()) {
		// What completes in a page goes no further than the split.
		return kept, cmd
	}
	return out, cmd
}

func (s *Split) edit(msg tea.Msg) tea.Cmd {
	before := s.holds()
	cmd := s.focused().edit(msg)
	s.changed(before)
	return cmd
}

// changed runs OnChange for each page whose holding differs from before.
func (s *Split) changed(before []string) {
	for k, p := range s.pages() {
		if s.OnChange != nil && p.held() != before[k] {
			s.OnChange(k)
		}
	}
}

func (s *Split) chrome() chrome {
	c := chrome{title: s.Title, body: s.Body, hint: s.Hint, keepEmpty: true}
	pc := s.focused().chrome()
	c.field, c.message, c.note = pc.field, pc.message, pc.note
	if pc.hint != "" {
		c.hint = pc.hint
	}
	return c
}

func (s *Split) items(width int, focus bool) paneRows {
	if width != s.width {
		s.resize(width)
	}
	if s.Below == nil {
		return laid(func(room int) []string { return s.sides(room, focus) })
	}
	return laid(func(room int) []string {
		height, gap, under := s.share(room)
		return slices.Concat(s.sides(height, focus), make([]string, gap),
			pageLines(s.Below, width, under, focus && s.at == below))
	})
}

// framed reports whether the border takes a row above and below the pages.
func (s *Split) framed() bool { return s.widths != nil && s.Border.frames() }

// share divides room rows, or as many as it takes for -1, among Left and
// Right with their border, a blank row, and Below. Below keeps its rows, up
// to half the room where the sides need the rest; the blank row gives way
// first, and where not even a row of a side fits, all go to the focus.
func (s *Split) share(room int) (sides, gap, under int) {
	if s.Below == nil {
		return room, 0, 0
	}
	if room < 0 {
		return -1, 1, -1
	}
	need := len(s.sides(-1, false))
	under = min(len(pageLines(s.Below, s.width, -1, false)), max(room/2, room-need-1, 1))
	least := 1
	if s.framed() {
		least = 3
	}
	switch sides = room - under; {
	case sides >= min(need, least+2)+1:
		return sides - 1, 1, under
	case sides >= least:
		return sides, 0, under
	case s.at == below:
		return 0, 0, room
	}
	return room, 0, 0
}

// sides draws Left and Right within the border in room rows, or in as many as
// it takes for -1, or only the one that had the focus last where they show
// one at a time.
func (s *Split) sides(room int, focus bool) []string {
	if s.widths == nil {
		return pageLines(s.pages()[s.side], s.width, room, focus && s.at == s.side)
	}
	inner := room
	if s.framed() && room >= 0 {
		if inner -= 2; inner < 1 {
			// The border does not fit around a row.
			return pageLines(s.pages()[s.side], s.widths[s.side], room, focus && s.at == s.side)
		}
	}
	var cols [][]string
	for k, w := range s.widths {
		cols = append(cols, pageLines(s.pages()[k], w, inner, focus && s.at == k))
	}
	height := max(len(cols[0]), len(cols[1]))
	for k := range cols {
		for len(cols[k]) < height {
			cols[k] = append(cols[k], "")
		}
		for y := range cols[k] {
			cols[k][y] = padTo(cols[k][y], s.widths[k])
		}
	}
	focused := -1
	if focus && s.at != below {
		focused = s.at
	}
	return s.Border.join(cols, s.widths, focused)
}

// laid returns what lay draws in room rows, or in as many as it takes for
// -1.
func laid(lay func(room int) []string) paneRows {
	return paneRows{all: lay(-1), window: lay}
}

// pageLines draws page p with its title and body in width, fit in room rows,
// or in as many as it takes for -1.
func pageLines(p Page, width, room int, focus bool) []string {
	lines := pageFrame(p, width, room, focus).lines()
	if room >= 0 && len(lines) > room {
		lines = lines[:room]
	}
	return lines
}

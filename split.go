package teakit

import (
	tea "charm.land/bubbletea/v2"
)

// Split shows two pages side by side within a Border, each with its own
// title, body, and keys, the focus in one of them at a time. Tab and
// Shift+Tab move the focus to the other page outside text. A page that
// completes inside does nothing more; a declaration in Option.Form goes
// to the Form holding the split, and the
// Form's checks give the first page refused the focus. What one page does to the other is the tool's,
// through OnChange. Where a page would be narrower than 20 cells, only the
// page with the focus shows. Use it as a ScreenStack's or a Form's Screen,
// or as the page of a container's tab.
type Split struct {
	Title string
	// Body is the explanation under the title; nil for none.
	Body        func(width int) string
	Left, Right Page
	Border      Border
	// OnChange runs after a key or an edit changes what a page holds, with
	// 0 for Left and 1 for Right. It may change what the other page holds.
	OnChange func(page int)
	// Hint is shown in a page without one.
	Hint string

	blank
	at     int // the page with the focus
	width  int
	widths []int // the width of each page side by side; nil for one at a time
}

func (s *Split) pages() [2]Page { return [2]Page{s.Left, s.Right} }

// focused returns the page with the focus.
func (s *Split) focused() Page { return s.pages()[s.at] }

func (s *Split) start() {
	s.at = 0
	for _, p := range s.pages() {
		p.start()
	}
	shareKeys(s.reviewed(nil))
}

// returned passes on that a screen closed over the split, as a container that
// is the screen learns it.
func (s *Split) returned() tea.Cmd { return tea.Batch(s.Left.returned(), s.Right.returned()) }

// resize gives each page its width side by side, or the whole width where
// they show one at a time.
func (s *Split) resize(width int) {
	s.width, s.widths = width, nil
	if inner := width - s.Border.spare(2); inner/2 >= minColumn {
		s.widths = []int{inner / 2, inner - inner/2}
	}
	for k, p := range s.pages() {
		if s.widths != nil {
			p.resize(s.widths[k])
		} else {
			p.resize(width)
		}
	}
}

func (s *Split) land(last bool) {
	s.at = 0
	if last {
		s.at = 1
	}
	s.pages()[s.at].land(last)
}

func (s *Split) entering() bool { return s.focused().entering() }

func (s *Split) scrolls() bool { return s.focused().scrolls() }

func (s *Split) loses() bool {
	return s.Left.loses() || s.Right.loses()
}

func (s *Split) held() string {
	each := s.holds()
	return each[0] + "\x1e" + each[1]
}

// holds returns what each page holds.
func (s *Split) holds() [2]string { return [2]string{s.Left.held(), s.Right.held()} }

func (s *Split) reviewed(g *Group) []reviewPage {
	return append(s.Left.reviewed(g), s.Right.reviewed(g)...)
}

func (s *Split) tally(widest bool) tally {
	t := s.Left.tally(widest)
	t.add(s.Right.tally(widest))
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
			s.at = k
			return true
		}
	}
	return false
}

// accepted checks both pages again, and gives the focus to the first that
// does not pass.
func (s *Split) accepted() bool {
	for k, p := range s.pages() {
		if !p.accepted() {
			s.at = k
			return false
		}
	}
	return true
}

func (s *Split) press(msg tea.KeyPressMsg, e edges, room func() int) (outcome, tea.Cmd) {
	key := msg.String()
	if (key == "tab" || key == "shift+tab") && !s.entering() {
		s.at = 1 - s.at
		return kept, nil
	}
	before := s.holds()
	e.left = e.left && s.at == 0
	out, cmd := s.focused().press(msg, e, func() int {
		height, width := room(), s.width
		if s.widths != nil {
			width = s.widths[s.at]
			if s.Border.frames() {
				height = max(height-2, 0)
			}
		}
		if height == 0 {
			return 0
		}
		return pageFrame(s.focused(), width, height, true).room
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
func (s *Split) changed(before [2]string) {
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
	if s.widths == nil {
		return laid(func(room int) []string { return pageLines(s.focused(), width, room, focus) })
	}
	lay := func(room int) []string {
		inner := room
		if s.Border.frames() && room >= 0 {
			inner -= 2
		}
		var cols [][]string
		for k, p := range s.pages() {
			cols = append(cols, pageLines(p, s.widths[k], inner, focus && s.at == k))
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
		if focus {
			focused = s.at
		}
		return s.Border.join(cols, s.widths, focused)
	}
	return laid(lay)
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

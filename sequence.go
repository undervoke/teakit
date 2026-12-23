package teakit

import (
	"strings"

	tea "charm.land/bubbletea/v2"
)

// Sequence shows two pages one above the other, taken in order: First is
// read or answered, and what Next asks comes after it, such as a diff above
// the options that apply it. The focus starts in First. What completes First,
// as Enter does a ScrollViewer, moves the focus to Next, and Esc in Next moves
// it back to First, which is as it was left. Each page has its own title,
// body, and keys, and the one without the focus is drawn faint. Next
// completing completes the sequence, and a declaration in Option.Form goes to
// the Form holding it. For two pages used side by side in no order, use a
// Split. Use it as a ScreenStack's or a Form's Screen, or as the page of a
// container's tab.
type Sequence struct {
	Title string
	// Body is the explanation under the title; nil for none.
	Body func(width int) string
	// First scrolls in the rows that Next leaves. Next keeps its rows, up to
	// half of them where First needs the rest. Where there is no room for
	// both, only the one with the focus shows.
	First, Next Page
	// Border frames the pages; the zero value draws a line between them.
	Border Border
	// Hint is shown in a page without one.
	Hint string

	blank
	at    int // the page with the focus: 0 for First, 1 for Next
	width int
}

func (s *Sequence) pages() pageSet { return pageSet{s.First, s.Next} }

// focused returns the page with the focus.
func (s *Sequence) focused() Page { return s.pages()[s.at] }

func (s *Sequence) start() {
	s.at = 0
	s.pages().start()
}

func (s *Sequence) land(last bool) {
	s.at = 0
	if last {
		s.at = 1
	}
	s.focused().land(last)
}

func (s *Sequence) returned() tea.Cmd                  { return s.pages().returned() }
func (s *Sequence) loses() bool                        { return s.pages().loses() }
func (s *Sequence) held() string                       { return strings.Join(s.pages().holds(), "\x1e") }
func (s *Sequence) reviewed(g *Group) []reviewPage     { return s.pages().reviewed(g) }
func (s *Sequence) tally(widest bool) tally            { return s.pages().tally(widest) }
func (s *Sequence) narrow(qs []query) (int, bool)      { return s.pages().narrow(qs) }
func (s *Sequence) edit(msg tea.Msg) tea.Cmd           { return s.focused().edit(msg) }
func (s *Sequence) entering() bool                     { return s.focused().entering() }
func (s *Sequence) scrolls() bool                      { return s.focused().scrolls() }
func (s *Sequence) filterAt() *searchFilter            { return s.focused().filterAt() }
func (s *Sequence) linked() Page                       { return s.focused().linked() }
func (s *Sequence) opened() (Screen, func())           { return s.focused().opened() }
func (s *Sequence) callFilter() bool                   { return s.focused().callFilter() }
func (s *Sequence) releaseFilter() bool                { return s.focused().releaseFilter() }
func (s *Sequence) switchNearest(left, back bool) bool { return s.focused().switchNearest(left, back) }

func (s *Sequence) open(p Page) bool {
	k := s.pages().find(p)
	if k >= 0 {
		s.at = k
	}
	return k >= 0
}

// accepted checks both pages again, and gives the focus to the first that
// does not pass.
func (s *Sequence) accepted() bool {
	k := s.pages().refused()
	if k >= 0 {
		s.at = k
	}
	return k < 0
}

func (s *Sequence) press(msg tea.KeyPressMsg, e edges, room func() int) (outcome, tea.Cmd) {
	if msg.IsRepeat && msg.String() == "enter" {
		// A held Enter must not go on through First and answer Next.
		return kept, nil
	}
	e.step = false
	// A page leaves only on the sides where the other page is not.
	e.up = e.up && s.at == 0
	e.down = e.down && s.at == 1
	out, cmd := s.focused().press(msg, e, func() int {
		return pageFrame(s.focused(), s.inner(), s.share(room())[s.at], true).room
	})
	switch {
	case out == completed && s.at == 0:
		if s.First.accepted() {
			s.at = 1
		}
		return kept, cmd
	case out == outEsc && s.at == 1:
		s.at = 0
		return kept, cmd
	case out == outLink && s.open(s.linked()):
		return kept, cmd
	}
	return out, cmd
}

func (s *Sequence) chrome() chrome {
	pc := s.focused().chrome()
	c := chrome{title: s.Title, body: s.Body, hint: s.Hint, field: pc.field, message: pc.message, note: pc.note}
	if pc.hint != "" {
		c.hint = pc.hint
	}
	return c
}

func (s *Sequence) resize(width int) {
	s.width = width
	for _, p := range s.pages() {
		p.resize(s.inner())
	}
}

// border returns the border drawn, which gives up its frame where the pages
// would be too narrow in it.
func (s *Sequence) border() Border {
	if s.width-s.Border.spare(1) < minColumn {
		return BorderDivider
	}
	return s.Border
}

// inner returns the width of each page.
func (s *Sequence) inner() int { return s.width - s.border().spare(1) }

// share divides room rows, or as many as it takes for -1, between the pages
// with their border. A page that gets none does not show, and neither does
// the border.
func (s *Sequence) share(room int) [2]int {
	if room < 0 {
		return [2]int{-1, -1}
	}
	var need [2]int
	for k, p := range s.pages() {
		need[k] = len(pageLines(p, s.inner(), -1, false))
	}
	free := room - s.border().rows()
	next := min(need[1], max(free/2, free-need[0]))
	rows := [2]int{free - next, next}
	for k := range rows {
		if rows[k] < min(need[k], 3) {
			rows = [2]int{}
			rows[s.at] = room
			break
		}
	}
	return rows
}

func (s *Sequence) items(width int, focus bool) paneRows {
	if width != s.width {
		s.resize(width)
	}
	return laid(func(room int) []string {
		rows := s.share(room)
		if rows[1-s.at] == 0 {
			return pageLines(s.focused(), s.inner(), room, focus)
		}
		var parts [2][]string
		for k, p := range s.pages() {
			parts[k] = pageLines(p, s.inner(), rows[k], focus && k == s.at)
			if k != s.at {
				for y, row := range parts[k] {
					parts[k][y] = Muted.Render(row)
				}
			}
		}
		focused := -1
		if focus {
			focused = s.at
		}
		return s.border().stack(parts, s.inner(), focused)
	})
}

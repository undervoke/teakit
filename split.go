package teakit

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// Split shows two pages side by side within a Border, each with its own
// title, body, and keys, the focus in one of them at a time. Tab and
// Shift+Tab move the focus to the other page outside text. One submission
// covers both pages: Submit, or without it a page that answers, submits
// them once both pass their checks and Accept; the first refused gets the
// focus. What one page does to the other is the tool's, through OnChange.
// Where a page would be narrower than 20 cells, only the page with the
// focus shows. Use it as a Step's Screen, or as the page of a container's
// tab.
type Split struct {
	Title string
	// Body is the explanation under the title; nil for none.
	Body        func(width int) string
	Left, Right Page
	Border      Border
	// Submit, when set, labels a row below the pages whose enter submits
	// both. It is then the only way to submit; down on a page's last item
	// goes to it, and up or esc there goes back.
	Submit string
	// Accept, when set, runs on submission, after both pages pass their
	// checks. Its error refuses the values, shown until the next key.
	Accept func() error
	// OnChange runs after a key or an edit changes what a page holds, with
	// 0 for Left and 1 for Right. It may change what the other page holds.
	OnChange func(page int)
	// Hint is shown on the Submit row, and in a page without one.
	Hint string

	at      int  // the page with the focus, or 2 for the Submit row
	from    int  // the page the Submit row was reached from
	outer   bool // a container's Submit item submits the split
	width   int
	widths  []int // the width of each page side by side; nil for one at a time
	message message
}

func (s *Split) pages() [2]Page { return [2]Page{s.Left, s.Right} }

// shown returns the page shown where they show one at a time: the one with
// the focus, or from the Submit row the one it was reached from.
func (s *Split) shown() int {
	if s.at == 2 {
		return s.from
	}
	return s.at
}

// focused returns the page with the focus; nil on the Submit row.
func (s *Split) focused() Page {
	if s.at < 2 {
		return s.pages()[s.at]
	}
	return nil
}

func (s *Split) start() {
	s.at, s.from, s.message = 0, 0, message{}
	for _, p := range s.pages() {
		p.start()
	}
	shareKeys(s.reviewed(nil))
	s.hold(s.outer)
}

// begin and stop start and stop what the pages run in the background.
func (s *Split) begin() tea.Cmd {
	var cmds []tea.Cmd
	for _, p := range s.pages() {
		if b, ok := p.(interface{ begin() tea.Cmd }); ok {
			cmds = append(cmds, b.begin())
		}
	}
	return tea.Batch(cmds...)
}

func (s *Split) stop() {
	for _, p := range s.pages() {
		stopScreen(p)
	}
}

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

func (s *Split) hold(held bool) {
	s.outer = held
	for _, p := range s.pages() {
		p.hold(held || s.Submit != "")
	}
}

func (s *Split) land(last bool) {
	s.at = 0
	if last {
		s.at = 1
	}
	s.pages()[s.at].land(last)
}

func (s *Split) entering() bool {
	p := s.focused()
	return p != nil && p.entering()
}

func (s *Split) loses() bool {
	return s.Left.loses() || s.Right.loses()
}

func (s *Split) held() string {
	return s.Left.held() + "\x1e" + s.Right.held()
}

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

func (s *Split) filterAt() *searchFilter {
	if p := s.focused(); p != nil {
		return p.filterAt()
	}
	return nil
}

func (s *Split) linked() Page {
	if p := s.focused(); p != nil {
		return p.linked()
	}
	return nil
}

func (s *Split) opened() (Screen, func()) {
	if p := s.focused(); p != nil {
		return p.opened()
	}
	return nil, nil
}

// accepted checks both pages again, and gives the focus to the first that
// does not pass; then runs Accept.
func (s *Split) accepted() bool {
	for k, p := range s.pages() {
		if !p.accepted() {
			s.at = k
			return false
		}
	}
	if s.Accept != nil {
		if err := s.Accept(); err != nil {
			s.message = message{Error, err.Error()}
			return false
		}
	}
	return true
}

// finish submits both pages, or passes the submission to the container
// whose Submit item submits them.
func (s *Split) finish() outcome {
	if s.outer || s.accepted() {
		return completed
	}
	return kept
}

func (s *Split) press(msg tea.KeyPressMsg, e edges, room func() int) (outcome, tea.Cmd) {
	s.message = message{}
	key := msg.String()
	if (key == "tab" || key == "shift+tab") && !s.entering() {
		s.cross()
		return kept, nil
	}
	if s.at == 2 {
		return s.pressSubmit(key, e), nil
	}
	before := s.held()
	out, cmd := s.pages()[s.at].press(msg, s.edges(e), room)
	s.changed(before)
	switch out {
	case outDown:
		if s.Submit != "" {
			s.from, s.at = s.at, 2
			return kept, cmd
		}
	case completed:
		return s.finish(), cmd
	}
	return out, cmd
}

// cross moves the focus to the other page, from the Submit row to the page
// it was reached from.
func (s *Split) cross() {
	switch s.at {
	case 2:
		s.at = s.from
	default:
		s.at = 1 - s.at
	}
}

// edges are the ways out of the page with the focus: those of the split,
// left only from the left page, and down to the Submit row.
func (s *Split) edges(e edges) edges {
	e.left = e.left && s.at == 0
	e.down = e.down || s.Submit != ""
	return e
}

func (s *Split) pressSubmit(key string, e edges) outcome {
	switch key {
	case "enter", "space":
		if s.accepted() {
			return completed
		}
	case "up", "k", "esc", "backspace":
		s.at = s.from
	default:
		return paneEdge(key, e)
	}
	return kept
}

func (s *Split) edit(msg tea.Msg) tea.Cmd {
	p := s.focused()
	if p == nil {
		return nil
	}
	before := s.held()
	cmd := p.edit(msg)
	s.changed(before)
	return cmd
}

// changed runs OnChange for each page whose holding differs from before.
func (s *Split) changed(before string) {
	if s.OnChange == nil {
		return
	}
	was := strings.SplitN(before, "\x1e", 2)
	for k, p := range s.pages() {
		if p.held() != was[k] {
			s.OnChange(k)
		}
	}
}

func (s *Split) chrome() chrome {
	c := chrome{title: s.Title, body: s.Body, hint: s.Hint, keepEmpty: true}
	if p := s.focused(); p != nil {
		pc := p.chrome()
		c.field, c.message, c.note = pc.field, pc.message, pc.note
		if pc.hint != "" {
			c.hint = pc.hint
		}
	}
	if s.message.text != "" {
		c.message = s.message
	}
	return c
}

func (s *Split) items(width int, focus bool) paneRows {
	if width != s.width {
		s.resize(width)
	}
	foot := s.foot(focus)
	if s.widths == nil {
		p := s.pages()[s.shown()]
		lay := func(room int) []string { return pageLines(p, width, room, focus && s.at < 2) }
		return s.below(lay, foot)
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
		if focus && s.at < 2 {
			focused = s.at
		}
		return s.Border.join(cols, s.widths, focused)
	}
	return s.below(lay, foot)
}

// below puts foot below what lay draws in room rows, or in as many as it
// takes for -1.
func (s *Split) below(lay func(room int) []string, foot []string) paneRows {
	return paneRows{
		all: slices.Concat(lay(-1), foot),
		window: func(room int) []string {
			if room <= len(foot) {
				return foot[len(foot)-room:]
			}
			return slices.Concat(lay(room-len(foot)), foot)
		},
	}
}

// foot returns the Submit row after a blank row, or nothing without one.
func (s *Split) foot(focus bool) []string {
	switch {
	case s.Submit == "":
		return nil
	case focus && s.at == 2:
		return []string{"", Focus.Render("❯ " + s.Submit)}
	}
	return []string{"", "  " + s.Submit}
}

// pageLines draws page p with its title and body in width, fit in room rows,
// or in as many as it takes for -1.
func pageLines(p Page, width, room int, focus bool) []string {
	c := p.chrome()
	f := chrome{title: c.title, body: c.body}.draw(width, func(width int) paneRows { return p.items(width, focus) })
	if room < 0 {
		return f.lines()
	}
	lines := f.fit(nil, room).lines()
	if len(lines) > room {
		lines = lines[:room]
	}
	return lines
}

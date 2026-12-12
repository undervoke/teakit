package teakit

import (
	"context"
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// Tab is a labeled page of a container.
type Tab struct {
	Label string
	Page  Page
	// Description is shown beside the label in a LeftTabs column while its
	// panel is hidden.
	Description string
	// Favorite puts the tab under the Favorites subhead of a LeftTabs
	// column, set in place.
	Favorite bool
	// Opens, when set in place of Page, makes the tab an action: going into
	// it shows the screen it returns in place of the container, whose pages
	// keep what they hold, and esc there comes back.
	Opens func() Screen
	// Answered runs when that screen answers, before the container comes
	// back. It may add tabs, whose pages then start, and set Active, which
	// otherwise keeps its position.
	Answered func()
}

// SubmitAction is a row of a submit tab. It submits every page, as Submit
// does, or with Cancel leaves, as Cancel does.
type SubmitAction struct {
	Label  string
	Cancel bool
}

// Section heads tabs in the column of LeftTabs.
type Section struct {
	Label string
	Tabs  []Tab
}

// Tabs shows one page at a time in a frame below a row of tabs, each labeled
// with what its pages count: the values changed, or the options checked and
// in all. [ and ], or Home and End, switch to the tab before or after from
// anywhere inside it, and on its tabs so do left and right, and tab and
// shift+tab. One submission covers every page: Submit, or without it a page
// that answers, submits them all once every page passes its checks and
// Accept; the first refused gets the focus. Prerequisites stay within a page.
// Use it as a Step's Screen, or as the page of another container's tab, where
// it shows as sub-tabs. Frames give way to rows of tabs on a terminal too
// small for them.
type Tabs struct {
	Title string
	// Body is the explanation under the title; nil for none.
	Body func(width int) string
	Tabs []Tab
	// Submit, when set, labels a last tab whose Submit submits every page and
	// whose Cancel leaves. It is then the only way to submit.
	Submit string
	// Actions, when set, take the place of the submit tab's Submit and
	// Cancel, in order. They are read at every draw, so a page's OnChange may
	// change them.
	Actions []SubmitAction
	// Chosen is the position of the submit tab's row that ended the step,
	// set in place, or -1 when a key did.
	Chosen int
	// Confirm, when set with Submit, gives the list that the submit tab
	// shows in place, above Submit: the rows of every Rows page that
	// change, under the labels of their tabs.
	Confirm func() Confirmation
	// Review, when set, takes Confirm's place on the submit tab: it runs in
	// the background while the tab is shown, with a context that ends when
	// the tab is left, and Submit waits for it. Its error refuses the values.
	// Its result stays until a value changes.
	Review func(ctx context.Context) (Confirmation, error)
	// Accept, when set, runs on submission, after every page passes its
	// checks. Its error refuses the values, shown until the next key.
	Accept func() error
	// Active is the tab shown, set in place; len(Tabs) is the submit tab.
	Active int
	// Hint is shown while the tabs have the focus, and in a page without one.
	Hint string
	// Search, when set, is the placeholder of a search box above the tabs.
	// It narrows the rows of the Rows and MultiSelect pages below to those
	// that hold every typed term in their label, note, Keywords, or groups,
	// or in the labels of the tabs and sections between, and hides the tabs
	// left with no rows. Rows it hides keep their values and still count for
	// prerequisites, key clashes, the confirmation, and submission.
	Search string
	// SearchHint is shown while the search box has the focus.
	SearchHint string

	deck
}

// LeftTabs shows its tabs in a column of sections, and the active page in a
// panel right of it, hidden at first. Left and right on the column go to the
// first tab of the section before or after, the favorites and the Submit
// item counting as sections, and enter goes into the page; left on a page's
// top item comes back. { and }, or PgUp and PgDn, switch to the tab before
// or after from anywhere inside it; [ and ] switch the nearest Tabs around
// it, not its own tabs. Otherwise it is like Tabs, whose page it can be.
// The column gives way to a row of tabs on a terminal too small for it.
type LeftTabs struct {
	Title string
	// Body is the explanation under the title; nil for none.
	Body     func(width int) string
	Sections []Section
	// Frame frames the column and the panel together, with Title on the top
	// border, where the LeftTabs is a Step's Screen.
	Frame bool
	// Favorites, when set, labels a subhead atop the column that holds the
	// tabs with Favorite, in the column's order, each as "section - label".
	Favorites string
	// Submit, when set, labels a last item of the column that submits every
	// page.
	Submit string
	// Confirm, Review, and Accept are as in Tabs, with the submit item's
	// panel in place of the submit tab.
	Confirm func() Confirmation
	Review  func(ctx context.Context) (Confirmation, error)
	Accept  func() error
	// Active is the tab shown, set in place, counted through the sections in
	// order; the count of all tabs is the Submit item.
	Active int
	// Hint is shown while the column has the focus, and in a page without
	// one.
	Hint string
	// Search and SearchHint are as in Tabs, with the box above the column.
	Search     string
	SearchHint string

	deck
}

// deck is the state of a container while it is shown.
type deck struct {
	bar      bool // the tabs have the focus, not the page
	expanded bool // a column shows the active page beside it
	narrow   bool // a column gives way to a row of tabs, its page always below
	pick     int  // the action at the cursor on the submit tab's page
	width    int
	message  message
	hidden   []bool // the tabs that a search hides
	find     finder
	preview  *preview      // the confirmation of the submit entry
	seen     map[Page]bool // the pages started, so that tabs added start too
	away     Screen        // the screen an action tab or a row of this level shows
	fresh    bool          // away is yet to start
	reply    func()        // runs on away's answer
}

// shelf is what a Tabs and a LeftTabs have in common.
type shelf struct {
	*deck
	title   string
	body    func(width int) string
	hint    string
	tabs    []Tab
	section []int // in a column, the section of each tab
	heads   []string
	starred string      // the label of the favorites subhead; empty for none
	star    func(i int) // turns tab i's Favorite over
	left    bool
	frame   bool
	submit  string
	confirm func() Confirmation
	accept  func() error
	actions []SubmitAction
	chosen  *int // nil for a container without actions of its own
	active  *int
	search  string // the placeholder of a search box; empty for none
	seek    string // the hint while the search box has the focus
	examine func(context.Context) (Confirmation, error)
	again   func() shelf // builds the shelf anew, after the tool changed the tabs
}

type container interface {
	Page
	shelf() shelf
}

func (t *Tabs) shelf() shelf {
	actions := t.Actions
	if len(actions) == 0 {
		actions = []SubmitAction{{Label: "Submit"}, {Label: "Cancel", Cancel: true}}
	}
	return shelf{deck: &t.deck, title: t.Title, body: t.Body, hint: t.Hint, tabs: actionPages(t.Tabs),
		submit: t.Submit, confirm: t.Confirm, examine: t.Review, accept: t.Accept, actions: actions, chosen: &t.Chosen,
		active: &t.Active, search: t.Search, seek: t.SearchHint, again: t.shelf}
}

func (l *LeftTabs) shelf() shelf {
	s := shelf{deck: &l.deck, title: l.Title, body: l.Body, hint: l.Hint, left: true, frame: l.Frame,
		submit: l.Submit, confirm: l.Confirm, examine: l.Review, accept: l.Accept, active: &l.Active, search: l.Search, seek: l.SearchHint,
		starred: l.Favorites, again: l.shelf}
	var at [][2]int
	for k, section := range l.Sections {
		s.heads = append(s.heads, section.Label)
		for j, tab := range actionPages(section.Tabs) {
			s.tabs = append(s.tabs, tab)
			s.section = append(s.section, k)
			at = append(at, [2]int{k, j})
		}
	}
	s.star = func(i int) {
		tab := &l.Sections[at[i][0]].Tabs[at[i][1]]
		tab.Favorite = !tab.Favorite
	}
	return s
}

// actionPages gives each action tab the page that stands for its screen.
func actionPages(tabs []Tab) []Tab {
	if !slices.ContainsFunc(tabs, func(tab Tab) bool { return tab.Opens != nil && tab.Page == nil }) {
		return tabs
	}
	tabs = slices.Clone(tabs)
	for i := range tabs {
		if tabs[i].Opens != nil && tabs[i].Page == nil {
			tabs[i].Page = action{}
		}
	}
	return tabs
}

// action is the page of an action tab: empty, with enter and space opening
// the tab's screen.
type action struct{}

func (action) start()                       {}
func (action) hold(bool)                    {}
func (action) reviewed(*Group) []reviewPage { return nil }
func (action) accepted() bool               { return true }
func (action) linked() Page                 { return nil }
func (action) opened() (Screen, func())     { return nil, nil }
func (action) tally(bool) tally             { return tally{} }
func (action) narrow([]query) (int, bool)   { return 0, true }
func (action) held() string                 { return "" }
func (action) resize(int)                   {}
func (action) chrome() chrome               { return chrome{} }
func (action) items(int, bool) paneRows     { return paneRows{window: func(int) []string { return nil }} }
func (action) edit(tea.Msg) tea.Cmd         { return nil }
func (action) entering() bool               { return false }
func (action) loses() bool                  { return false }
func (action) land(bool)                    {}
func (action) press(msg tea.KeyPressMsg, e edges, _ func() int) (outcome, tea.Cmd) {
	switch key := msg.String(); {
	case key == "enter" || key == "space":
		return outOpen, nil
	case (key == "up" || key == "k") && e.up:
		return outUp, nil
	case (key == "down" || key == "j") && e.down:
		return outDown, nil
	default:
		return paneEdge(key, e), nil
	}
}

func (t *Tabs) start()                           { t.shelf().start() }
func (t *Tabs) resize(width int)                 { t.shelf().resize(width, true) }
func (t *Tabs) chrome() chrome                   { return t.shelf().chrome() }
func (t *Tabs) items(width int, _ bool) paneRows { return t.shelf().items(width) }
func (t *Tabs) edit(msg tea.Msg) tea.Cmd         { return t.shelf().editRoot(msg) }
func (t *Tabs) entering() bool                   { return t.shelf().entering() }
func (t *Tabs) loses() bool                      { return t.shelf().loses() }
func (t *Tabs) land(last bool)                   { t.shelf().land(last) }
func (t *Tabs) press(msg tea.KeyPressMsg, e edges, room func() int) (outcome, tea.Cmd) {
	return t.shelf().pressRoot(msg, e, room)
}
func (t *Tabs) begin() tea.Cmd { return t.shelf().refresh() }
func (t *Tabs) stop()          { t.shelf().stop() }

func (t *Tabs) hold(held bool)                 { t.shelf().holdPages(held) }
func (t *Tabs) reviewed(g *Group) []reviewPage { return t.shelf().reviewPages(g) }
func (t *Tabs) accepted() bool                 { return t.shelf().accepted() }
func (t *Tabs) linked() Page                   { return nil }
func (t *Tabs) opened() (Screen, func())       { return nil, nil }
func (t *Tabs) tally(widest bool) tally        { return t.shelf().tally(widest) }
func (t *Tabs) narrow(qs []query) (int, bool)  { return t.shelf().narrowPages(qs) }
func (t *Tabs) held() string                   { return t.shelf().held() }

func (l *LeftTabs) start()                           { l.shelf().start() }
func (l *LeftTabs) resize(width int)                 { l.shelf().resize(width, true) }
func (l *LeftTabs) chrome() chrome                   { return l.shelf().chrome() }
func (l *LeftTabs) items(width int, _ bool) paneRows { return l.shelf().items(width) }
func (l *LeftTabs) edit(msg tea.Msg) tea.Cmd         { return l.shelf().editRoot(msg) }
func (l *LeftTabs) entering() bool                   { return l.shelf().entering() }
func (l *LeftTabs) loses() bool                      { return l.shelf().loses() }
func (l *LeftTabs) land(last bool)                   { l.shelf().land(last) }
func (l *LeftTabs) press(msg tea.KeyPressMsg, e edges, room func() int) (outcome, tea.Cmd) {
	return l.shelf().pressRoot(msg, e, room)
}
func (l *LeftTabs) begin() tea.Cmd { return l.shelf().refresh() }
func (l *LeftTabs) stop()          { l.shelf().stop() }

func (l *LeftTabs) hold(held bool)                 { l.shelf().holdPages(held) }
func (l *LeftTabs) reviewed(g *Group) []reviewPage { return l.shelf().reviewPages(g) }
func (l *LeftTabs) accepted() bool                 { return l.shelf().accepted() }
func (l *LeftTabs) linked() Page                   { return nil }
func (l *LeftTabs) opened() (Screen, func())       { return nil, nil }
func (l *LeftTabs) tally(widest bool) tally        { return l.shelf().tally(widest) }
func (l *LeftTabs) narrow(qs []query) (int, bool)  { return l.shelf().narrowPages(qs) }
func (l *LeftTabs) held() string                   { return l.shelf().held() }

// pressRoot and editRoot are press and edit for the outermost container,
// which narrows the rows below after each key and edit, and keeps the
// preview of the submit entry current. A container inside another is
// reached through its shelf, never through these.
func (s shelf) pressRoot(msg tea.KeyPressMsg, e edges, room func() int) (outcome, tea.Cmd) {
	if at, ok := s.acting(); ok {
		return s.pressAction(at, msg, room)
	}
	out, cmd := s.press(msg, e, room, true)
	s.filter(nil)
	return out, tea.Batch(cmd, s.refresh(), s.startAction())
}

func (s shelf) editRoot(msg tea.Msg) tea.Cmd {
	if cmd, ok := s.settlePreview(msg); ok {
		return cmd
	}
	if at, ok := s.acting(); ok {
		return at.away.edit(msg)
	}
	cmd := s.edit(msg)
	s.filter(nil)
	return cmd
}

// acting returns the level on the active path whose action tab shows its
// screen, if one does.
func (s shelf) acting() (shelf, bool) {
	for _, level := range s.path() {
		if level.away != nil {
			return level, true
		}
	}
	return shelf{}, false
}

// openTab shows the screen of the active action tab.
func (s shelf) openTab() {
	tab := s.tabs[*s.active]
	s.away, s.fresh, s.reply = tab.Opens(), true, tab.Answered
}

func (s shelf) startAction() tea.Cmd {
	at, ok := s.acting()
	if !ok || !at.fresh {
		return nil
	}
	at.fresh = false
	at.away.start()
	at.away.resize(s.width)
	if b, ok := at.away.(interface{ begin() tea.Cmd }); ok {
		return b.begin()
	}
	return nil
}

// stop stops the review of the submit entry and the screen of an action tab.
func (s shelf) stop() {
	s.stopPreview()
	if at, ok := s.acting(); ok {
		stopScreen(at.away)
	}
}

// stopScreen stops what a screen runs in the background, if anything.
func stopScreen(p Screen) {
	if st, ok := p.(interface{ stop() }); ok {
		st.stop()
	}
}

// pressAction passes a key to the screen that level at shows, and comes
// back when it answers or is left. An action tab's level gets the focus on
// its tabs.
func (s shelf) pressAction(at shelf, msg tea.KeyPressMsg, room func() int) (outcome, tea.Cmd) {
	out, cmd := at.away.press(msg, edges{}, room)
	switch out {
	case answered, outEsc, outCancel:
	default:
		return kept, cmd
	}
	stopScreen(at.away)
	reply := at.reply
	_, acts := at.page().(action)
	at.away, at.reply, at.bar = nil, nil, acts
	if out == answered && reply != nil {
		reply()
		s = s.again()
		s.adopt()
		if *s.active >= s.entries() {
			*s.active = 0
		}
		s.resize(s.width, true)
		s.shareKeys()
		s.holdPages(false)
	}
	s.filter(nil)
	return kept, tea.Batch(cmd, s.refresh())
}

// adopt starts the pages of tabs added since the container started.
func (s shelf) adopt() {
	for _, tab := range s.tabs {
		c, nested := tab.Page.(container)
		switch {
		case !s.seen[tab.Page]:
			tab.Page.start()
			s.seen[tab.Page] = true
		case nested:
			c.shelf().adopt()
		}
	}
}

func (s shelf) entries() int {
	if s.submit != "" {
		return len(s.tabs) + 1
	}
	return len(s.tabs)
}

// order lists the entries as they show: the favorites, the other tabs, and
// the submit entry, each in input order.
func (s shelf) order() []int {
	var first, rest []int
	for i := range s.entries() {
		if i < len(s.tabs) && s.favorite(i) {
			first = append(first, i)
		} else {
			rest = append(rest, i)
		}
	}
	return append(first, rest...)
}

func (s shelf) favorite(i int) bool { return s.starred != "" && s.tabs[i].Favorite }

// sectionOf returns the section entry i shows under in a column: -1 for the
// favorites, and len(heads) for the submit entry.
func (s shelf) sectionOf(i int) int {
	switch {
	case i >= len(s.tabs):
		return len(s.heads)
	case s.favorite(i):
		return -1
	}
	return s.section[i]
}

// jumpSection moves to the first entry shown of the section before or
// after the active entry's, stopping at the ends.
func (s shelf) jumpSection(dir int) {
	shown := s.shownEntries()
	pos := slices.Index(shown, *s.active)
	if pos < 0 {
		return
	}
	current := s.sectionOf(*s.active)
	for i := pos + dir; i >= 0 && i < len(shown); i += dir {
		if to := s.sectionOf(shown[i]); to != current {
			for i > 0 && s.sectionOf(shown[i-1]) == to {
				i--
			}
			*s.active = shown[i]
			return
		}
	}
}

// toggleFavorite moves the active tab under the favorites subhead, or back.
// The focus stays where it was, on the entry shown after it; on the one
// before when none follows, or when a favorite is followed by none.
func (s shelf) toggleFavorite() {
	i := *s.active
	if s.starred == "" || i >= len(s.tabs) {
		return
	}
	shown := s.shownEntries()
	at, next := slices.Index(shown, i), -1
	if at+1 < len(shown) {
		next = shown[at+1]
	}
	if at > 0 && (next < 0 || s.favorite(i) && (next >= len(s.tabs) || !s.favorite(next))) {
		next = shown[at-1]
	}
	s.star(i)
	if next >= 0 {
		*s.active = next
	}
}

// entry returns the page of entry i: nil for the submit entry.
func (s shelf) entry(i int) Page {
	if i >= 0 && i < len(s.tabs) {
		return s.tabs[i].Page
	}
	return nil
}

func (s shelf) page() Page { return s.entry(*s.active) }

// inner returns the container that the active page is, if it is one.
func (s shelf) inner() (shelf, bool) {
	if c, ok := s.page().(container); ok {
		return c.shelf(), true
	}
	return shelf{}, false
}

// path returns the containers from s to the innermost on the active path.
func (s shelf) path() []shelf {
	path := []shelf{s}
	for {
		next, ok := path[len(path)-1].inner()
		if !ok {
			return path
		}
		path = append(path, next)
	}
}

func (s shelf) start() {
	s.bar, s.pick, s.message = false, 0, message{}
	s.choose(-1)
	if *s.active < 0 || *s.active >= s.entries() {
		*s.active = 0
	}
	s.away, s.fresh, s.reply = nil, false, nil
	s.seen = map[Page]bool{}
	for _, tab := range s.tabs {
		tab.Page.start()
		s.seen[tab.Page] = true
	}
	// A column starts with the focus on it, its pages hidden.
	s.bar, s.expanded = s.left, false
	s.find, s.preview = finder{}, nil
	if s.search != "" {
		s.find.start(s.search)
	}
	s.filter(nil)
	s.shareKeys()
	s.holdPages(false)
}

// shareKeys lets the rows of every page below compete for their keys. The
// outermost container starts last, so its pages compete all together.
func (s shelf) shareKeys() { shareKeys(s.reviewPages(nil)) }

// shareKeys lets the rows of pages compete for their keys.
func shareKeys(pages []reviewPage) {
	b := &keyBoard{names: map[*Rows]string{}}
	for _, p := range pages {
		var names []string
		for g := p.group; g != nil; g = g.parent {
			if g.Label != "" {
				names = append([]string{g.Label}, names...)
			}
		}
		b.pages = append(b.pages, p.c)
		b.names[p.c] = strings.Join(names, ": ")
		p.c.keys = b
	}
	b.find()
}

// holdPages tells the pages below a Submit item that it alone submits. The
// outermost container starts last, so what it tells holds.
func (s shelf) holdPages(held bool) {
	held = held || s.submit != ""
	for _, tab := range s.tabs {
		tab.Page.hold(held)
	}
}

func (s shelf) containers() []shelf {
	all := []shelf{s}
	for _, tab := range s.tabs {
		if c, ok := tab.Page.(container); ok {
			all = append(all, c.shelf().containers()...)
		}
	}
	return all
}

// open gives the focus to page p, opening the tabs that hold it, and reports
// whether one does.
func (s shelf) open(p Page) bool {
	for i, tab := range s.tabs {
		c, nested := tab.Page.(container)
		if tab.Page == p || nested && c.shelf().open(p) {
			*s.active, s.bar, s.expanded = i, false, true
			return true
		}
	}
	return false
}

// resize gives each page the width it shows at while the frames fit.
func (s shelf) resize(width int, root bool) {
	s.width = width
	if at, ok := s.acting(); ok && root && !at.fresh {
		at.away.resize(width)
	}
	inner := width
	switch {
	case !s.left:
		if width-4 >= 12 {
			inner = width - 4
		}
	default:
		panel := width
		if root && s.frame {
			panel -= 4
		}
		if panel >= 40 {
			inner = panel - min(level{shelf: s}.columnWidth(), panel/3) - 4
		}
	}
	for _, tab := range s.tabs {
		if c, ok := tab.Page.(container); ok {
			c.shelf().resize(inner, false)
		} else {
			tab.Page.resize(inner)
		}
	}
}

func (s shelf) items(width int) paneRows {
	if at, ok := s.acting(); ok {
		return at.away.items(width, true)
	}
	return paneRows{
		all:    s.layout(width, -1).draw(),
		window: func(room int) []string { return s.layout(width, room).draw() },
	}
}

// reviewPages lists the lists of the pages in order, each under a group
// that stands for its tab, inside those of its sections and outer tabs.
func (s shelf) reviewPages(parent *Group) []reviewPage {
	var pages []reviewPage
	var section *Group
	for i, tab := range s.tabs {
		g := parent
		if s.left {
			if i == 0 || s.section[i] != s.section[i-1] {
				section = &Group{Label: s.heads[s.section[i]], parent: parent}
			}
			g = section
		}
		pages = append(pages, tab.Page.reviewed(&Group{Label: tab.Label, parent: g})...)
	}
	return pages
}

// accepted checks every page again, and gives the focus to the first that
// does not pass; then runs Accept.
func (s shelf) accepted() bool {
	for _, tab := range s.tabs {
		if !tab.Page.accepted() {
			s.open(tab.Page)
			return false
		}
	}
	if s.accept != nil {
		if err := s.accept(); err != nil {
			s.message = message{Error, err.Error()}
			return false
		}
	}
	return true
}

func (s shelf) held() string {
	var parts []string
	for _, tab := range s.tabs {
		parts = append(parts, tab.Page.held())
	}
	return strings.Join(parts, "\x1f")
}

func (s shelf) loses() bool {
	return slices.ContainsFunc(s.tabs, func(tab Tab) bool { return tab.Page.loses() })
}

func (s shelf) entering() bool {
	if at, ok := s.acting(); ok {
		return at.away.entering()
	}
	if s.find.open {
		return true
	}
	if s.bar || s.page() == nil {
		return false
	}
	return s.page().entering()
}

func (s shelf) edit(msg tea.Msg) tea.Cmd {
	if s.find.open {
		return s.find.edit(msg)
	}
	if s.bar || s.page() == nil {
		return nil
	}
	if c, ok := s.page().(container); ok {
		return c.shelf().edit(msg)
	}
	return s.page().edit(msg)
}

// land puts the focus into the page as it wraps around into it. A column
// keeps its panel as it was, since landing also readies a page the focus
// leaves.
func (s shelf) land(last bool) {
	s.bar = false
	_, acts := s.page().(action)
	switch p := s.page(); {
	case acts:
		s.bar = true
	case p != nil:
		p.land(last)
	case s.left:
		s.bar = true
	case last:
		s.pick = len(s.actions) - 1
	default:
		s.pick = 0
	}
}

func (s shelf) press(msg tea.KeyPressMsg, e edges, room func() int, root bool) (outcome, tea.Cmd) {
	key := msg.String()
	s.choose(-1)
	if root {
		for _, level := range s.path() {
			level.message = message{}
		}
		pageRoom := room
		room = func() int { return s.layout(s.width, pageRoom()).page.room }
		for _, v := range s.layout(s.width, pageRoom()).levels {
			v.narrow = v.barred
		}
		if key == "/" && !s.entering() && !s.pageSeeks() && s.openFind() {
			return kept, nil
		}
		if !s.entering() && s.switchContainer(containerKey(msg)) {
			return kept, nil
		}
	}
	if s.find.open {
		return s.pressFind(msg, root)
	}
	if s.bar {
		return s.pressBar(key, root)
	}
	p := s.page()
	if p == nil {
		return s.pressSubmit(key, root, room)
	}
	in := edges{level: true, up: !s.left, down: !s.left, left: s.left}
	var out outcome
	var cmd tea.Cmd
	if c, ok := p.(container); ok {
		out, cmd = c.shelf().press(msg, in, room, false)
	} else {
		out, cmd = p.press(msg, in, room)
	}
	switch out {
	case outEsc, outUp, outLeft:
		if in, ok := s.inner(); ok {
			in.bar = false
		}
		s.bar = true
		return kept, cmd
	case outDown:
		p.land(false)
		return s.toTop(root), cmd
	case answered:
		if c, ok := p.(container); ok && c.shelf().submit != "" {
			return answered, cmd
		}
		return s.finish(root), cmd
	case outLink:
		if root {
			s.follow()
			return kept, cmd
		}
	case outOpen:
		if _, acts := p.(action); acts {
			s.openTab()
		} else if screen, reply := p.opened(); screen != nil {
			s.away, s.fresh, s.reply = screen, true, reply
		}
		return kept, cmd
	}
	return out, cmd
}

// pageSeeks reports whether the focus is in a page with a search box of its
// own, which / then opens as the nearest above the focus.
func (s shelf) pageSeeks() bool {
	path := s.path()
	for _, level := range path {
		if level.bar {
			return false
		}
	}
	p, ok := path[len(path)-1].page().(interface{ seeks() bool })
	return ok && p.seeks()
}

// follow opens the page that the link the focused page followed names.
func (s shelf) follow() {
	path := s.path()
	if p := path[len(path)-1].page(); p != nil {
		if to := p.linked(); to != nil {
			s.open(to)
		}
	}
}

func (s shelf) toTop(root bool) outcome {
	if root {
		s.bar = true
		return kept
	}
	return outDown
}

// finish submits every page, or passes the submission out.
func (s shelf) finish(root bool) outcome {
	if !root && s.submit == "" {
		return answered
	}
	if !s.accepted() {
		return kept
	}
	switch {
	case s.page() == nil && s.preview != nil:
		// The submit entry shows its confirmation in place.
		if !s.submitted() {
			return kept
		}
	case s.confirm == nil && s.examine != nil && s.submit != "":
		*s.active, s.bar, s.pick = len(s.tabs), s.left, 0
		return kept
	}
	return answered
}

// folded reports whether a column hides its active page, and panel whether
// it shows the page beside it. The submit item and an action tab have no page
// to show, so neither holds.
func (s shelf) folded() bool { return s.foldable() && !s.expanded }
func (s shelf) panel() bool  { return s.foldable() && s.expanded }

func (s shelf) foldable() bool {
	_, acts := s.page().(action)
	return s.left && s.page() != nil && !acts
}

func (s shelf) pressBar(key string, root bool) (outcome, tea.Cmd) {
	n := s.entries()
	_, acts := s.page().(action)
	switch {
	case key == "esc" && s.panel() && !s.narrow:
		s.expanded = false
		return kept, nil
	case key == "esc", key == "backspace" && !root:
		return outEsc, nil
	case n == 0:
		return kept, nil
	}
	shown := s.shownEntries()
	if s.left {
		switch key {
		case "left", "h", "right", "l":
			s.jumpSection(groupDirection(key))
		case "up", "k":
			switch {
			case *s.active == shown[0] && s.search != "":
				s.showFind()
				return kept, nil
			case *s.active == shown[0] && !root:
				return outUp, nil
			}
			*s.active = s.shift(-1)
		case "down", "j":
			if *s.active == shown[len(shown)-1] && !root {
				*s.active = shown[0]
				return outDown, nil
			}
			*s.active = s.shift(1)
		case "space":
			// A row of tabs always shows the page, so space goes into it.
			if !s.narrow {
				if s.foldable() {
					s.expanded = !s.expanded
				}
				break
			}
			fallthrough
		case "enter":
			switch {
			case s.page() == nil:
				return s.finish(root), nil
			case acts:
				s.openTab()
			default:
				s.goIn()
			}
		case "f":
			s.toggleFavorite()
		}
		return kept, nil
	}
	if acts && (key == "enter" || key == "space") {
		s.openTab()
		return kept, nil
	}
	switch key {
	case "left", "h", "shift+tab":
		*s.active = s.shift(-1)
	case "right", "l", "tab":
		*s.active = s.shift(1)
	case "down", "j", "space", "enter":
		s.goIn()
		// Down stops at the search box of the tabs it goes into.
		if in, ok := s.inner(); ok && in.search != "" && (key == "down" || key == "j") {
			in.showFind()
		}
	case "up", "k":
		switch {
		case s.search != "":
			s.showFind()
		case !root:
			return outUp, nil
		default:
			s.wrapUp()
		}
	}
	return kept, nil
}

// containerKey names msg as the containers read it, with shift+[ and
// shift+] as { and } however the terminal reports them.
func containerKey(msg tea.KeyPressMsg) string {
	switch msg.Keystroke() {
	case "shift+[":
		return "{"
	case "shift+]":
		return "}"
	}
	return msg.String()
}

// switchContainer carries out a key that switches a container's tab, and
// reports whether key is one: [ and ], or Home and End, on the nearest Tabs;
// { and }, or PgUp and PgDn, on the nearest LeftTabs. A page that scrolls
// long content keeps Home, End, PgUp, and PgDn while it has the focus, and
// the actions of a submit tab keep PgUp and PgDn to scroll its changes.
func (s shelf) switchContainer(key string) bool {
	switch key {
	case "home", "end":
		if s.pageScrolls() {
			return false
		}
		fallthrough
	case "[", "]":
		s.switchTab(key == "[" || key == "home")
	case "pgup", "pgdown":
		if s.pageScrolls() || s.atActions() {
			return false
		}
		fallthrough
	case "{", "}":
		s.switchColumn(key == "{" || key == "pgup")
	default:
		return false
	}
	return true
}

// focusedPage returns the page that has the focus, or nil when the focus
// is on tabs or on a submit entry.
func (s shelf) focusedPage() Page {
	path := s.path()
	for _, level := range path {
		if level.bar {
			return nil
		}
	}
	return path[len(path)-1].page()
}

// pageScrolls reports whether the focus is in a page that scrolls long
// content.
func (s shelf) pageScrolls() bool {
	p, ok := s.focusedPage().(interface{ scrolls() bool })
	return ok && p.scrolls()
}

// atActions reports whether the focus is on the actions of a submit tab.
func (s shelf) atActions() bool {
	path := s.path()
	for _, level := range path {
		if level.bar {
			return false
		}
	}
	last := path[len(path)-1]
	return !last.left && last.page() == nil
}

// switchTab switches the nearest Tabs to the focus to the tab before or
// after: the innermost on the path whose tabs or pages hold it. On the tabs
// the focus stays there; inside, it goes into the new tab's page. A column
// is passed over.
func (s shelf) switchTab(back bool) {
	dir := 1
	if back {
		dir = -1
	}
	var near shelf
	found := false
	for _, level := range s.path() {
		if !level.left {
			near, found = level, true
		}
		if level.bar {
			break
		}
	}
	switch {
	case !found:
	case near.bar:
		*near.active = near.shift(dir)
	default:
		near.turn(dir)
	}
}

// switchColumn switches the nearest LeftTabs to the focus to the tab before
// or after, as switchTab does a Tabs: on the column the focus stays there;
// inside, it goes into the new tab's page, or onto the column where the
// entry has none. A Tabs is passed over.
func (s shelf) switchColumn(back bool) {
	dir := 1
	if back {
		dir = -1
	}
	var near shelf
	found := false
	for _, level := range s.path() {
		if level.left {
			near, found = level, true
		}
		if level.bar {
			break
		}
	}
	if !found {
		return
	}
	*near.active = near.shift(dir)
	if near.bar {
		return
	}
	if _, acts := near.page().(action); acts || near.page() == nil {
		near.bar = true
		return
	}
	near.goIn()
}

// turn shows the page of the tab dir from the active one, with the focus in it.
func (s shelf) turn(dir int) {
	*s.active = s.shift(dir)
	s.goIn()
}

func (s shelf) goIn() {
	s.bar, s.pick, s.expanded = false, 0, true
	if in, ok := s.inner(); ok {
		in.bar = true
	}
}

// expand shows the panel of every column the focus passes into.
func (s shelf) expand() {
	for _, level := range s.path() {
		if !level.bar {
			level.expanded = true
		}
	}
}

// wrapUp moves the focus from the outermost tabs around to the last row, or
// to the last tab of the innermost column.
func (s shelf) wrapUp() {
	defer s.expand()
	path := s.path()
	for _, level := range path {
		level.bar = false
	}
	last := path[len(path)-1]
	if last.left {
		shown := last.shownEntries()
		*last.active = shown[len(shown)-1]
		last.land(true)
		last.bar = true
		return
	}
	last.land(true)
}

func (s shelf) pressSubmit(key string, root bool, room func() int) (outcome, tea.Cmd) {
	switch key {
	case "pgup", "pgdown":
		if p := s.preview; p != nil {
			p.top = max(p.top+pageDirection(key)*pageSize(room()), 0)
		}
	case "esc", "backspace":
		s.bar = true
	case "up", "k":
		if s.pick == 0 {
			s.bar = true
		}
		s.pick = max(s.pick-1, 0)
	case "down", "j":
		if s.pick == len(s.actions)-1 {
			s.pick = 0
			return s.toTop(root), nil
		}
		s.pick++
	case "space", "enter":
		s.choose(s.pick)
		if s.actions[s.pick].Cancel {
			return outCancel, nil
		}
		return s.finish(root), nil
	}
	return kept, nil
}

// choose reports action k, or -1 for none, as the one that ended the step.
func (s shelf) choose(k int) {
	if s.chosen != nil {
		*s.chosen = k
	}
}

// focused returns the chrome of what has the focus, with the hint of the
// nearest container when it has none.
func (s shelf) focused() chrome {
	path := s.path()
	hint := ""
	for _, level := range path {
		if level.hint != "" {
			hint = level.hint
		}
		if level.find.open {
			if level.seek != "" {
				hint = level.seek
			}
			return chrome{hint: hint}
		}
		if level.bar {
			return chrome{hint: hint}
		}
	}
	last := path[len(path)-1]
	p := last.page()
	if p == nil {
		return chrome{hint: hint, message: last.message}
	}
	c := p.chrome()
	if c.hint == "" {
		c.hint = hint
	}
	return c
}

func (s shelf) chrome() chrome {
	if at, ok := s.acting(); ok {
		return at.away.chrome()
	}
	f := s.focused()
	c := chrome{title: s.title, body: s.body, field: f.field, message: f.message, hint: f.hint, keepEmpty: true}
	if note := f.note; note != nil {
		// The page measures its rows at the width it is drawn at.
		c.note = func(width int) string { return note(s.layout(width, -1).inner) }
	}
	// A container's refusal shows over its pages'; an inner one's over an
	// outer one's.
	for _, level := range s.path() {
		if level.message.text != "" {
			c.message = level.message
		}
	}
	if s.left && s.frame {
		// The title is on the frame's top border, or above the rows of tabs
		// that the frame gave way to.
		c.title, c.keepEmpty = "", false
	}
	return c
}

// tally counts what a tab's label shows: the values changed below it, or the
// options checked and in all.
type tally struct{ changed, checked, total int }

func (t *tally) add(o tally) {
	t.changed += o.changed
	t.checked += o.checked
	t.total += o.total
}

func (t tally) String() string {
	var parts []string
	if t.changed > 0 {
		parts = append(parts, fmt.Sprint(t.changed))
	}
	if t.total > 0 {
		parts = append(parts, fmt.Sprintf("%d/%d", t.checked, t.total))
	}
	if len(parts) == 0 {
		return ""
	}
	return " (" + strings.Join(parts, ", ") + ")"
}

// tally counts what the pages below show in their tabs' labels.
func (s shelf) tally(widest bool) tally {
	var t tally
	for _, tab := range s.tabs {
		t.add(tab.Page.tally(widest))
	}
	return t
}

// label returns entry i's label with its tally. The submit entry counts
// every page.
func (s shelf) label(i int, widest bool) string {
	t := s.tally(widest)
	if p := s.entry(i); p != nil {
		t = p.tally(widest)
	}
	if i < len(s.tabs) {
		return s.tabs[i].Label + t.String()
	}
	return s.submit + t.String()
}

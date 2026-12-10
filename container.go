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
	// Opens, when set in place of Page, makes the tab an action: enter or
	// space on it shows the screen it returns in place of the container,
	// whose pages keep what they hold, and esc there comes back.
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
// in all. On the tabs, left and right switch between them, down, space, and
// enter go into the page, and up, esc, and backspace go out to the container
// around. In a page, left and right switch to the page of the tab before or
// after, up on the first item goes to the tabs, as do esc and backspace
// outside editing, and down on the last item wraps around to the outermost
// tabs. [ and ] step through every
// page from anywhere, opening tabs at any depth. One submission covers every
// page: one that answers submits them all, as does Submit, once the fields
// of every Form page pass their checks; the first refused gets the focus.
// Use it as a Step's Screen, or as the page of another container's tab,
// where it shows as sub-tabs in light lines. Frames give way to rows of tabs
// on a terminal too small for them.
type Tabs struct {
	// Title is shown above the tabs; empty for none.
	Title string
	// Body is the explanation under the title; nil for none.
	Body func(width int) string
	Tabs []Tab
	// Submit, when set, labels a last tab whose Submit submits every page and
	// whose Cancel leaves.
	Submit string
	// Actions, when set, take the place of the submit tab's Submit and
	// Cancel, in order. They are read at every draw, so a page's OnChange may
	// change them.
	Actions []SubmitAction
	// Chosen is the position of the submit tab's row that ended the step,
	// set in place, or -1 when a key did.
	Chosen int
	// Confirm, when set, runs on submission. Its error refuses the values,
	// shown until the next key; otherwise its Confirmation lists the rows of
	// every Choices page that change, under the labels of their tabs. The
	// submit tab shows it in place, above Submit, which then submits at once.
	Confirm func() (Confirmation, error)
	// Review, when set, takes Confirm's place on the submit tab: it runs in
	// the background while the tab is shown, with a context that ends when
	// the tab is left, and Submit waits for it. Its result stays until a
	// value changes. A page that answers without Confirm opens the submit
	// tab.
	Review func(ctx context.Context) (Confirmation, error)
	// Active is the tab shown, set in place; len(Tabs) is the submit tab.
	Active int
	// Hint is shown while the tabs have the focus, and in a page without one.
	Hint string
	// Search, when set, is the placeholder of a search box above the tabs.
	// It narrows the rows of the Choices and MultiSelect pages below to those
	// that hold every typed term in their label, note, Keywords, or groups,
	// or in the labels of the tabs and sections between, and hides the tabs
	// left with no rows. / opens the nearest box above the focus, and up
	// from the tabs below opens it too.
	Search string
	// SearchHint is shown while the search box has the focus.
	SearchHint string

	deck
}

// LeftTabs shows its tabs in a column of sections, left of a panel with the
// active page. In the column, up and down move between the tabs, right,
// space, and enter go into the page, and left, esc, and backspace go out to
// the container around, as up does from the first tab of a column inside one.
// In a page, left goes to the column. Otherwise it is like Tabs, whose page
// it can be. The column gives way to a row of tabs on a terminal too small
// for it.
type LeftTabs struct {
	// Title is shown above the column; empty for none.
	Title string
	// Body is the explanation under the title; nil for none.
	Body     func(width int) string
	Sections []Section
	// Frame frames the column and the panel together, with Title on the top
	// border, where the LeftTabs is a Step's Screen.
	Frame bool
	// Favorites, when set, labels a subhead atop the column that holds the
	// tabs with Favorite, in the column's order, each as "section - label".
	// f in the column moves the tab at the cursor under it, or back.
	Favorites string
	// Submit, when set, labels a last item of the column that submits every
	// page.
	Submit string
	// Confirm and Review are as in Tabs, with the submit item's panel in
	// place of the submit tab.
	Confirm func() (Confirmation, error)
	Review  func(ctx context.Context) (Confirmation, error)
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
	review   *review
	hidden   []bool // the tabs that a search hides
	find     finder
	preview  *preview      // the confirmation of the submit entry
	seen     map[Page]bool // the pages started, so that tabs added start too
	away     Screen        // the screen an action tab of this level shows
	fresh    bool          // away is yet to start
	reply    func()        // the action tab's Answered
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
	confirm func() (Confirmation, error)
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
		submit: t.Submit, confirm: t.Confirm, examine: t.Review, actions: actions, chosen: &t.Chosen,
		active: &t.Active, search: t.Search, seek: t.SearchHint, again: t.shelf}
}

func (l *LeftTabs) shelf() shelf {
	s := shelf{deck: &l.deck, title: l.Title, body: l.Body, hint: l.Hint, left: true, frame: l.Frame,
		submit: l.Submit, confirm: l.Confirm, examine: l.Review, active: &l.Active, search: l.Search, seek: l.SearchHint,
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

func (action) start()                   {}
func (action) resize(int)               {}
func (action) chrome() chrome           { return chrome{} }
func (action) items(int, bool) paneRows { return paneRows{window: func(int) []string { return nil }} }
func (action) edit(tea.Msg) tea.Cmd     { return nil }
func (action) entering() bool           { return false }
func (action) loses() bool              { return false }
func (action) land(bool)                {}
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

// pressRoot and editRoot are press and edit for the outermost container,
// which narrows the rows below after each key and edit, and keeps the
// preview of the submit entry current. A container inside another is
// reached through its shelf, never through these.
func (s shelf) pressRoot(msg tea.KeyPressMsg, e edges, room func() int) (outcome, tea.Cmd) {
	if at, ok := s.acting(); ok {
		return kept, s.pressAction(at, msg, room)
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

// openAction opens the screen of the active action tab.
func (s shelf) openAction() {
	tab := s.tabs[*s.active]
	s.away, s.fresh, s.reply = tab.Opens(), true, tab.Answered
}

// startAction starts the screen an action tab just opened.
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

// pressAction passes a key to the screen of the action tab at level at, and
// comes back when it answers or is left.
func (s shelf) pressAction(at shelf, msg tea.KeyPressMsg, room func() int) tea.Cmd {
	out, cmd := at.away.press(msg, edges{}, room)
	switch out {
	case answered, outEsc, outCancel:
	default:
		return cmd
	}
	stopScreen(at.away)
	reply := at.reply
	at.away, at.reply, at.bar = nil, nil, true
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
	return tea.Batch(cmd, s.refresh())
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

// entries counts the tabs and the submit entry.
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
	s.bar, s.pick, s.message, s.review = false, 0, message{}, nil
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
func (s shelf) shareKeys() {
	b := &keyBoard{names: map[*Choices]string{}}
	for _, p := range s.reviewPages(nil) {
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
		switch p := tab.Page.(type) {
		case *Choices:
			p.outerSubmit = held
		case *MultiSelect:
			p.outerSubmit = held
		case *Form:
			p.outerSubmit = held
		case *Diff:
			p.outerSubmit = held
		case container:
			p.shelf().holdPages(held)
		}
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
	if v := s.review; v != nil {
		return v.rows(width)
	}
	return paneRows{
		all:    s.layout(width, -1).draw(),
		window: func(room int) []string { return s.layout(width, room).draw() },
	}
}

// reviewPages lists the Choices pages in order, each under a group that
// stands for its tab, inside those of its sections and outer tabs.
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
		g = &Group{Label: tab.Label, parent: g}
		switch p := tab.Page.(type) {
		case *Choices:
			pages = append(pages, reviewPage{g, p})
		case container:
			pages = append(pages, p.shelf().reviewPages(g)...)
		}
	}
	return pages
}

// forms lists the Form pages in order, at any depth.
func (s shelf) forms() []*Form {
	var forms []*Form
	for _, tab := range s.tabs {
		switch p := tab.Page.(type) {
		case *Form:
			forms = append(forms, p)
		case container:
			forms = append(forms, p.shelf().forms()...)
		}
	}
	return forms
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

// land puts the focus into the page as it wraps around into it.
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
		if v := s.review; v != nil {
			submit, closed := v.press(msg, s.width, room)
			if closed {
				s.review = nil
			}
			if submit {
				return answered, nil
			}
			return kept, nil
		}
		for _, level := range s.path() {
			level.message = message{}
		}
		pageRoom := room
		room = func() int { return s.layout(s.width, pageRoom()).page.room }
		for _, v := range s.layout(s.width, pageRoom()).levels {
			v.narrow = v.barred
		}
		if key == "/" && !s.entering() && s.openFind() {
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
	in := edges{level: true, up: !s.left, down: !s.left, left: s.left, tabs: !s.left}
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
	case outPrev:
		s.turn(-1)
		return kept, cmd
	case outNext:
		s.turn(1)
		return kept, cmd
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
		s.openAction()
		return kept, cmd
	}
	return out, cmd
}

// follow opens the page that the link at the focused page's cursor names.
func (s shelf) follow() {
	path := s.path()
	if c, ok := path[len(path)-1].page().(*Choices); ok {
		s.open(c.Rows[c.Cursor].Link.Page)
	}
}

// toTop gives the outermost tabs the focus.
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
	for _, f := range s.forms() {
		if !f.submit() {
			s.open(f)
			return kept
		}
	}
	var pages []*Choices
	for _, p := range s.reviewPages(nil) {
		pages = append(pages, p.c)
	}
	if c, i, text := clashing(pages); c != nil {
		s.open(c)
		c.Cursor, c.message = i, message{Error, text}
		return kept
	}
	switch {
	case s.page() == nil && s.preview != nil:
		// The submit entry shows its confirmation in place.
		if !s.submitted() {
			return kept
		}
		return answered
	case s.confirm == nil && s.examine != nil && s.submit != "":
		*s.active, s.bar, s.pick = len(s.tabs), s.left, 0
		return kept
	case s.confirm == nil:
		return answered
	}
	conf, err := s.confirm()
	if err != nil {
		s.message = message{Error, err.Error()}
		return kept
	}
	s.review = &review{Confirmation: conf, pages: s.reviewPages(nil)}
	return kept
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
		case "left", "h":
			if !root {
				return outEsc, nil
			}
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
		case "right", "l", "enter":
			switch {
			case s.page() == nil:
				return s.finish(root), nil
			case acts:
				s.openAction()
			default:
				s.goIn()
			}
		case "f":
			s.toggleFavorite()
		}
		return kept, nil
	}
	if acts && (key == "enter" || key == "space") {
		s.openAction()
		return kept, nil
	}
	switch key {
	case "left", "h":
		*s.active = s.shift(-1)
	case "right", "l":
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

// turn shows the page of the tab dir from the active one, with the focus in it.
func (s shelf) turn(dir int) {
	*s.active = s.shift(dir)
	s.goIn()
}

// goIn moves the focus from the tabs into the active entry.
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

// pressSubmit handles a key on the rows of the submit tab.
func (s shelf) pressSubmit(key string, root bool, room func() int) (outcome, tea.Cmd) {
	switch key {
	case "pgup", "pgdown":
		if p := s.preview; p != nil {
			p.top = max(p.top+groupDirection(key)*pageSize(room()), 0)
		}
	case "esc", "backspace":
		s.bar = true
	case "left", "h":
		s.turn(-1)
	case "right", "l":
		s.turn(1)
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
	if v := s.review; v != nil {
		return chrome{title: v.Title, hint: v.Hint, keepEmpty: true}
	}
	f := s.focused()
	c := chrome{title: s.title, body: s.body, field: f.field, message: f.message, hint: f.hint, keepEmpty: true}
	if note := f.note; note != nil {
		// The page measures its rows at the width it is drawn at.
		c.note = func(width int) string { return note(s.layout(width, -1).inner) }
	}
	if s.message.text != "" {
		c.message = s.message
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

// count tallies page p, and widest the largest tally it can reach, which a
// column keeps room for.
func count(p Page, widest bool) tally {
	var t tally
	switch p := p.(type) {
	case *Choices:
		for i, r := range p.Rows {
			if !r.Excluded && (widest || p.changed(i)) {
				t.changed++
			}
		}
	case *MultiSelect:
		for i, o := range p.Options {
			if !o.Excluded {
				t.total++
				if widest || p.Checked[i] {
					t.checked++
				}
			}
		}
	case container:
		for _, tab := range p.shelf().tabs {
			t.add(count(tab.Page, widest))
		}
	}
	return t
}

// label returns entry i's label with its tally. The submit entry counts
// every page.
func (s shelf) label(i int, widest bool) string {
	var t tally
	if p := s.entry(i); p != nil {
		t = count(p, widest)
	} else {
		for _, tab := range s.tabs {
			t.add(count(tab.Page, widest))
		}
	}
	if i < len(s.tabs) {
		return s.tabs[i].Label + t.String()
	}
	return s.submit + t.String()
}

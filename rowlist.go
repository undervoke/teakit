package teakit

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// Rows is a list of rows, each a control of its own kind, with the values in
// a column beside the labels. Use it as a Step's Screen; after the step,
// Picked holds what was picked and Result the values in effect. A changed
// value is shown in the Warning role. A TextRow, an OpenRow, an EditRow, or
// a KeyRow takes enter ahead of the list, as e; on another row, enter
// submits the list, unless a container's Submit item submits it. A list that
// holds a row that takes enter, with no container's Submit item around it,
// ends with a Submit row. With Filter, / calls a search filter that narrows
// the rows, the Submit row staying; esc releases it.
type Rows struct {
	Title string
	// Body is the explanation under the title; nil for none.
	Body func(width int) string
	Rows []Row
	// After draws separators after the last row.
	After []string
	// Columns heads the label, each cell, and the value, in the order they
	// are drawn, where a row shown has cells or is an EditRow or a KeyRow.
	// Missing ones are blank.
	Columns []string
	// ValueColumn is the position of the value in Columns, after
	// ValueColumn-1 cells, with the other cells after it; 0 places it after
	// every cell.
	ValueColumn int
	// Align places each cell and the value in its column, with its head, at
	// the positions of Columns; missing ones are AlignLeft. The label stays
	// at the left. A value column not at the left is as wide as the widest
	// value the rows can take, and notes follow it.
	Align []Align
	// Picked has one value per row in input order, set in place; a missing
	// one starts as the row's Current, or a TextRow's Input.Value. A row that
	// a prerequisite turned off returns to its picked value when the
	// prerequisite is on again.
	Picked []string
	// OnChange runs after a row takes a value, with its index, and once with
	// -1 before the first draw. It may change Picked and what the rows show,
	// such as their labels, Detail, and ValueErrors, and append rows, whose
	// missing Picked start as their Current; the rows then settle again,
	// without running it again.
	OnChange func(row int)
	// Accept, when set, checks the values on submission, the list's own or a
	// container's. Its error refuses them, shown until the next key.
	Accept func(values []string) error
	// CheckKey, when set, runs on each key entered for a KeyRow, with the
	// row. Its error refuses the key, and entry goes on with the error shown;
	// a warning it returns with the key stays below the list until the next
	// key.
	CheckKey func(key Key, row int) (warning string, err error)
	Cursor   int
	Hint     string
	// KeyHint replaces Hint while a key is typed.
	KeyHint string
	// MenuHint replaces Hint while e offers what it can do on a KeyRow.
	MenuHint string
	// TextHint replaces Hint while a TextRow is edited.
	TextHint string
	// Filter lets / call the search filter.
	Filter bool

	kept        [][]string // what a row moves through besides its values
	value       []string   // the values in effect
	missing     [][]int    // the prerequisites that are off
	withdrawn   []bool     // one of them was on when the screen opened
	message     message
	noWindow    bool      // a window did not open, so keys are typed
	keys        *keyBoard // the lists whose rows compete for keys; nil for this one alone
	clash       [][]rowAt // the rows that hold the same key as each row
	clashKey    []string  // the first key each row shares
	hidden      []bool    // the rows a container's filter hides; nil for none
	filter      searchFilter
	from        int      // the cursor when / called the filter
	keyTitle    string   // the window's title in place of the row's label
	outerSubmit bool     // a container's Submit item submits it, not enter
	linkTo      *Rows    // the list a followed link names
	opening     *opening // the screen an OpenRow asks to show
}

// opening is the screen row asks to show, and what runs on its answer.
type opening struct {
	row      int
	screen   Screen
	answered func()
}

func (c *Rows) start() {
	c.message, c.keys, c.outerSubmit, c.linkTo, c.opening = message{}, nil, false, nil, nil
	c.filter.start()
	c.kept = nil
	c.grow()
	c.Cursor = c.tree().visibleFocus(c.Cursor)
	c.settle()
	c.react(-1)
}

// grow readies the rows added since the last call, such as by an OpenRow's
// Answered or OnChange, as start readies them all.
func (c *Rows) grow() {
	for i := len(c.Picked); i < len(c.Rows); i++ {
		c.Picked = append(c.Picked, c.Rows[i].spec().current)
	}
	for i := len(c.kept); i < len(c.Rows); i++ {
		c.kept = append(c.kept, nil)
		c.Rows[i].start()
		c.keep(i, c.Rows[i].spec().current)
		c.keep(i, c.Picked[i])
	}
}

func (c *Rows) resize(int)     {}
func (c *Rows) entering() bool { return c.editor() >= 0 || c.filter.caret }
func (c *Rows) filterAt() *searchFilter {
	if !c.Filter {
		return nil
	}
	return &c.filter
}
func (c *Rows) land(last bool)              { c.Cursor = c.tree().end(last, c.Cursor) }
func (c *Rows) loses() bool                 { return c.changes() > 0 }
func (c *Rows) options() []Option           { return optionsOf(c.Rows) }
func (c *Rows) allTree() groupTree          { return optionsTree(c.options(), false) }
func (c *Rows) label(i int) string          { return ansi.Strip(c.Rows[i].option().Label) }
func (c *Rows) current(i int) string        { return c.Rows[i].spec().current }
func (c *Rows) changed(i int) bool          { return c.value[i] != c.current(i) }
func (c *Rows) values(i int) []string       { return slices.Concat(c.Rows[i].spec().values, c.kept[i]) }
func (c *Rows) isOff(i int, v string) bool  { return slices.Contains(c.Rows[i].spec().off, v) }
func (c *Rows) show(i int, v string) string { return c.Rows[i].show(v) }

// listed returns value v as row i shows it in the list: as show does, with
// the row's mark after it.
func (c *Rows) listed(i int, v string) string {
	shown, mark := c.show(i, v), c.Rows[i].spec().mark
	switch {
	case mark == "":
		return shown
	case shown == "":
		return mark
	}
	return shown + " " + mark
}

// tree is the rows shown, those that the container's filter and the list's
// let through, and the Submit row when there is one, at len(Rows). It
// counts the filter's matches.
func (c *Rows) tree() groupTree {
	t := optionsTree(c.filter.narrow(shown(c.options(), c.hidden)), false)
	if c.submitRow() {
		t.addLast()
	}
	return t
}

// submitRow reports that the list ends with a Submit row: a row shown takes
// enter, and nothing outside submits the list.
func (c *Rows) submitRow() bool {
	return !c.outerSubmit && slices.ContainsFunc(c.Rows, func(r Row) bool {
		return !r.option().Excluded && r.spec().enter
	})
}

// takesEnter reports that the row at the cursor takes enter ahead of the
// list, whose submission then waits.
func (c *Rows) takesEnter() bool {
	return c.Cursor < len(c.Rows) && c.Rows[c.Cursor].spec().enter
}

// editor returns the row that takes every key, or -1 for none.
func (c *Rows) editor() int {
	return slices.IndexFunc(c.Rows, func(r Row) bool { return r.editing() })
}

func optionsOf(rows []Row) []Option {
	options := make([]Option, len(rows))
	for i, r := range rows {
		options[i] = *r.option()
	}
	return options
}

func (c *Rows) edit(msg tea.Msg) tea.Cmd {
	if c.filter.caret {
		cmd := c.filter.query.edit(msg)
		c.keepCursor()
		return cmd
	}
	if i := c.editor(); i >= 0 {
		return c.Rows[i].edit(msg, rowAt{c, i})
	}
	return nil
}

// Result returns the values in effect in input order, and an empty value for
// an excluded row.
func (c *Rows) Result() []string { return slices.Clone(c.value) }

// changes counts the rows whose value in effect is not where they started.
func (c *Rows) changes() int {
	n := 0
	for i, r := range c.Rows {
		if !r.option().Excluded && c.changed(i) {
			n++
		}
	}
	return n
}

// settle finds the values in effect. Prerequisites come before the rows that
// need them, so one pass is enough.
func (c *Rows) settle() {
	c.grow()
	n := len(c.Rows)
	c.value, c.missing, c.withdrawn = make([]string, n), make([][]int, n), make([]bool, n)
	on := make([]bool, n)
	for i, r := range c.Rows {
		o, s := r.option(), r.spec()
		if o.Excluded {
			continue
		}
		if o.ReadOnly == "" && s.gated {
			for _, j := range o.Requires {
				if j < 0 || j >= i || c.Rows[j].option().Excluded || on[j] {
					continue
				}
				c.missing[i] = append(c.missing[i], j)
				if !c.isOff(j, c.current(j)) {
					c.withdrawn[i] = true
				}
			}
		}
		value, current := c.Picked[i], s.current
		// A picked WhileOff value ends when the prerequisites are on.
		if s.whileOff != "" && o.ReadOnly == "" && value == s.whileOff && !c.whileOff(i) && len(s.values) > 0 {
			value = s.values[0]
		}
		// A prerequisite that was off already keeps the row where it started;
		// one that is being turned off takes the row with it.
		switch {
		case c.whileOff(i):
			if !c.isOff(i, value) {
				value = s.whileOff
			}
		case len(c.missing[i]) > 0 && !c.isOff(i, value):
			if !c.withdrawn[i] || c.isOff(i, current) {
				value = current
			} else if len(s.off) > 0 {
				value = s.off[0]
			}
		}
		c.value[i] = value
		on[i] = !c.isOff(i, value)
	}
	c.findClashes()
}

func (c *Rows) whileOff(i int) bool {
	s := c.Rows[i].spec()
	return s.whileOff != "" && len(c.missing[i]) > 0 && (c.withdrawn[i] || s.current == s.whileOff)
}

// allowed reports whether row i may take v while a prerequisite is off.
func (c *Rows) allowed(i int, v string) bool {
	s := c.Rows[i].spec()
	if s.whileOff != "" && v == s.whileOff {
		return c.whileOff(i)
	}
	switch {
	case len(c.missing[i]) == 0, c.isOff(i, v):
		return true
	case c.whileOff(i):
		return false
	}
	return !c.withdrawn[i] && v == s.current
}

// next returns the allowed value after the one in effect, and false when the
// row has no other to take.
func (c *Rows) next(i int) (string, bool) {
	values := c.values(i)
	n := len(values)
	at := slices.Index(values, c.value[i])
	extra := 0
	if at < 0 {
		extra = 1
	}
	for k := 1; k < n+extra; k++ {
		to := k - 1
		if at >= 0 {
			to = (at + k) % n
		}
		if c.allowed(i, values[to]) {
			return values[to], true
		}
	}
	return "", false
}

// keep adds text to what row i moves through, where the row keeps it.
func (c *Rows) keep(i int, text string) {
	s := c.Rows[i].spec()
	if s.keeps == nil || !s.keeps(text) || slices.Contains(s.values, text) || slices.Contains(c.kept[i], text) {
		return
	}
	c.kept[i] = append(c.kept[i], text)
}

// stuck reports a row that cannot take another value as it stands.
func (c *Rows) stuck(i int) bool {
	o, s := c.Rows[i].option(), c.Rows[i].spec()
	switch {
	case o.ReadOnly != "":
		return true
	case !s.gated, s.keeps != nil && len(c.missing[i]) == 0:
		return false
	}
	_, ok := c.next(i)
	return !ok
}

func (c *Rows) press(msg tea.KeyPressMsg, e edges, room func() int) (outcome, tea.Cmd) {
	key := msg.String()
	if i := c.editor(); i >= 0 {
		// The row takes every key, left and right too.
		return kept, c.Rows[i].press(msg, rowAt{c, i})
	}
	switch {
	case c.filter.caret:
		return kept, c.typeFilter(msg)
	case key == "esc" && c.filter.on():
		c.filter.release()
		return kept, nil
	case key == "/" && c.Filter:
		c.from = c.Cursor
		c.filter.call()
		return kept, nil
	}
	if out := paneEdge(key, e); out != kept {
		return out, nil
	}
	c.message = message{}
	t := c.tree()
	order := t.stops
	if c.Cursor = t.visibleFocus(c.Cursor); !slices.Contains(order, c.Cursor) {
		c.Cursor = t.end(false, c.Cursor)
	}
	if key == "enter" {
		switch {
		case c.takesEnter():
			key = "e"
		case c.outerSubmit:
			return kept, nil
		default:
			return c.submit(), nil
		}
	}
	if out := listEdge(key, e, slices.Index(order, c.Cursor), len(order)); out != kept {
		return out, nil
	}
	if len(order) == 0 {
		return kept, nil
	}
	switch key {
	case "up", "k", "down", "j":
		delta := 1
		if key == "up" || key == "k" {
			delta = -1
		}
		c.Cursor = order[Move(slices.Index(order, c.Cursor), delta, len(order))]
	case "left", "h", "right", "l":
		c.Cursor = t.jump(c.Cursor, groupDirection(key), 1, pageSize(room()))
	case "space", "e":
		if c.Cursor < len(c.Rows) {
			return c.change(key)
		}
	}
	return kept, nil
}

// typeFilter handles a key while the caret is in the filter. Applying it
// goes to the first or last row it lets through; the Submit row, which it
// does not narrow, is no match.
func (c *Rows) typeFilter(msg tea.KeyPressMsg) tea.Cmd {
	matches := slices.DeleteFunc(c.tree().stops, func(i int) bool { return i == len(c.Rows) })
	move, cmd := c.filter.typed(msg, len(matches) > 0)
	switch move {
	case filterFirst:
		c.Cursor = matches[0]
	case filterLast:
		c.Cursor = matches[len(matches)-1]
	case filterBack:
		c.Cursor = c.from
	}
	c.keepCursor()
	return cmd
}

// keepCursor moves the cursor to the first row shown when what it was on is
// hidden.
func (c *Rows) keepCursor() {
	if t := c.tree(); !slices.Contains(t.stops, c.Cursor) {
		c.Cursor = t.end(false, c.Cursor)
	}
}

// follow moves the cursor of the list that l names to its row. Another list
// goes out as outLink, for the container around both to open.
func (c *Rows) follow(l RowLink) outcome {
	page := l.Page
	if page == nil {
		page = c
	}
	page.Cursor = page.tree().visibleFocus(l.Row)
	if page == c {
		return kept
	}
	c.linkTo = page
	return outLink
}

// change carries out what key does on the row at the cursor.
func (c *Rows) change(key string) (outcome, tea.Cmd) {
	i := c.Cursor
	r := c.Rows[i]
	a := r.act(key)
	if a.kind == actFollow {
		return c.follow(a.link), nil
	}
	if err := checkOrder(c.options()); err != nil {
		c.message = message{Error, err.Error()}
		return kept, nil
	}
	if why := r.option().ReadOnly; why != "" {
		c.message = message{Error, why}
		return kept, nil
	}
	requires := message{Error, c.label(i) + " requires " + c.names(c.missing[i]) + "."}
	if len(c.missing[i]) > 0 && (a.kind == actAsk || a.kind == actEnter) {
		c.message = requires
		return kept, nil
	}
	switch a.kind {
	case actEnter:
		return kept, a.enter(rowAt{c, i})
	case actOpen:
		// A row with no screen to show does nothing.
		if a.open == nil {
			return kept, nil
		}
		screen := a.open()
		if screen == nil {
			return kept, nil
		}
		c.opening = &opening{row: i, screen: screen, answered: a.answered}
		return outOpen, nil
	case actAsk:
		if v, ok := a.ask(c.value[i]); ok {
			c.take(i, v, "")
		}
	case actNext:
		v, ok := c.next(i)
		switch {
		case ok:
			c.take(i, v, "")
		case len(c.missing[i]) > 0:
			c.message = requires
		}
	}
	return kept, nil
}

// take gives row i the value v, and says what else changed, after note.
func (c *Rows) take(i int, v, note string) {
	before := slices.Clone(c.value)
	c.Picked[i] = v
	c.keep(i, v)
	c.settled(i, before, note)
}

// settled settles the rows after row i changed from before, runs OnChange,
// and says what else changed, after note.
func (c *Rows) settled(i int, before []string, note string) {
	c.settle()
	c.react(i)
	var also []int
	for j := range before {
		if j != i && c.value[j] != before[j] {
			also = append(also, j)
		}
	}
	var notes []string
	if note != "" {
		notes = append(notes, note)
	}
	if len(also) > 0 {
		notes = append(notes, "Also changed "+c.names(also)+".")
	}
	if len(c.clash[i]) > 0 {
		notes = append(notes, "Same key as "+c.keyNames(i)+".")
	}
	if len(notes) > 0 {
		c.message = message{Warning, strings.Join(notes, " ")}
	}
}

// react runs OnChange for row, or for none with -1. A row that keeps values
// keeps one picked there as if it had been taken.
func (c *Rows) react(row int) {
	if c.OnChange == nil {
		return
	}
	before := slices.Clone(c.Picked)
	c.OnChange(row)
	for i := range before {
		if c.Picked[i] != before[i] {
			c.keep(i, c.Picked[i])
		}
	}
	c.settle()
}

// opened returns the screen an OpenRow asked to show, and what runs on its
// answer.
func (c *Rows) opened() (Screen, func()) {
	o := c.opening
	c.opening = nil
	return o.screen, func() {
		before := slices.Clone(c.value)
		if o.answered != nil {
			o.answered()
		}
		c.settled(o.row, before, "")
	}
}

func (c *Rows) linked() Page {
	if c.linkTo == nil {
		return nil
	}
	return c.linkTo
}

func (c *Rows) names(rows []int) string {
	names := make([]string, len(rows))
	for k, i := range rows {
		names[k] = c.label(i)
	}
	return strings.Join(names, ", ")
}

func (c *Rows) submit() outcome {
	// A container checks all its lists on submission.
	if c.keys == nil && !c.accepted() {
		return kept
	}
	return completed
}

func (c *Rows) hold(held bool)                 { c.outerSubmit = held }
func (c *Rows) reviewed(g *Group) []reviewPage { return []reviewPage{{g, c}} }
func (c *Rows) held() string                   { return strings.Join(c.value, "\x1f") }

func (c *Rows) tally(widest bool) tally {
	var t tally
	for i, r := range c.Rows {
		if !r.option().Excluded && (widest || c.changed(i)) {
			t.changed++
		}
	}
	return t
}

func (c *Rows) narrow(qs []query) (int, bool) {
	c.hidden = hide(c.options(), qs)
	return reach(c.options(), qs)
}

func (c *Rows) chrome() chrome {
	if i := c.editor(); i >= 0 {
		r := c.Rows[i]
		return chrome{title: c.Title, body: c.Body, hint: r.hint(rowAt{c, i}), message: c.message, field: r.field(), keepEmpty: true}
	}
	hint := c.Hint
	if c.filter.caret {
		hint = filterHint
	}
	return chrome{title: c.Title, body: c.Body, hint: hint, message: c.message, note: c.clippedNote, keepEmpty: true}
}

// items draws the filter's line, while it is on, and the column heads above
// the rows, where they stay as the rows scroll.
func (c *Rows) items(width int, focus bool) paneRows {
	r := c.rows(width, focus)
	list := paneRows{r.items, r.window}
	top := c.filter.line(width)
	if head := c.head(width); head != "" {
		top = append(top, head)
	}
	if len(top) == 0 {
		return list
	}
	return paneRows{
		all: slices.Concat(top, r.items),
		window: func(room int) []string {
			if room <= len(top) {
				return list.draw(room)
			}
			return slices.Concat(top, list.draw(room-len(top)))
		},
	}
}

// head returns the column heads at width, or "" without them.
func (c *Rows) head(width int) string {
	l := c.layout(width, c.allTree())
	if !l.headed {
		return ""
	}
	return Muted.Render(clip(l.head(c.Columns), width))
}

// rows draws the rows below the column heads. While the caret is in the
// filter, no row shows the cursor.
func (c *Rows) rows(width int, focus bool) rows {
	t := c.tree()
	// Columns keep their widths while a filter narrows the rows.
	l := c.layout(width, c.allTree())
	l.focus = focus && !c.filter.caret && slices.Contains(t.stops, c.Cursor)
	v := listView{
		groupTree: t, cursor: c.Cursor, after: c.After,
		before: func(i int) []string {
			if i == len(c.Rows) {
				return nil
			}
			return c.Rows[i].option().Before
		},
	}
	return v.rows(width, func(i, _, room int) ([]string, int) {
		if i == len(c.Rows) {
			if l.focus && c.Cursor == i {
				return []string{"", Focus.Render("❯ Submit")}, 1
			}
			return []string{"", "  Submit"}, 1
		}
		row, _ := c.line(i, l, width-room, room)
		lines := []string{row}
		if i == c.Cursor && l.focus {
			lines = append(lines, c.below(i, l, width-room, room)...)
		}
		return lines, 0
	})
}

// rowLayout is where the columns of the rows shown start.
type rowLayout struct {
	value  int   // the column the values start at
	values int   // the widest value
	cells  []int // the width of each cell; 0 leaves it out
	before int   // how many cells come before the value
	label  int   // the widest label, with its lead and indentation
	align  []Align
	headed bool
	focus  bool // the row at the cursor shows it
}

// Align places text in a column.
type Align int

const (
	AlignLeft Align = iota
	AlignCenter
	AlignRight
)

// place shortens text to cells and pads it there.
func (a Align) place(text string, cells int) string {
	text = clip(text, max(cells, 0))
	gap := max(cells, 0) - ansi.StringWidth(text)
	switch a {
	case AlignRight:
		return spaces(gap) + text
	case AlignCenter:
		return spaces(gap/2) + text + spaces(gap-gap/2)
	}
	return text + spaces(gap)
}

// at returns the alignment of column k, counted as Columns counts.
func (l rowLayout) at(k int) Align {
	if k < len(l.align) {
		return l.align[k]
	}
	return AlignLeft
}

// pos returns where cell k falls, counted as Columns counts.
func (l rowLayout) pos(k int) int {
	if k < l.before {
		return k + 1
	}
	return k + 2
}

// trailed reports that cells follow the value.
func (l rowLayout) trailed() bool { return l.before < len(l.cells) }

// columns joins the cells, as cell gives each, and value, placed in the
// value column, in the order they are drawn.
func (l rowLayout) columns(cell func(k int) string, value string) string {
	row := ""
	for k, w := range l.cells {
		if k == l.before {
			row += value + "  "
		}
		if w > 0 {
			row += l.at(l.pos(k)).place(cell(k), w) + "  "
		}
	}
	if !l.trailed() {
		return row + value
	}
	return strings.TrimRight(row, " ")
}

// layout measures the rows shown. Labels are shortened so that the cells and
// the widest value fit, but never below a third of the width; then cells give
// way from the last one.
func (c *Rows) layout(width int, t groupTree) rowLayout {
	l := rowLayout{align: c.Align}
	values, count := 0, 0
	for _, r := range c.Rows {
		if !r.option().Excluded {
			count = max(count, len(r.spec().cells))
		}
	}
	cells := make([]int, count)
	l.before = count
	if c.ValueColumn > 0 && c.ValueColumn <= count {
		l.before = c.ValueColumn - 1
	}
	detail := 0
	for _, i := range t.order {
		r, s := c.Rows[i], c.Rows[i].spec()
		l.label = max(l.label, ansi.StringWidth(r.option().Label)+2+indentOf(t.paths[i]))
		// Detail labels start a step inside the label and end two cells
		// before the value.
		for _, d := range s.detail {
			detail = max(detail, ansi.StringWidth(d.Label)+4+indentOf(t.paths[i]))
		}
		for k, cell := range s.cells {
			cells[k] = max(cells[k], ansi.StringWidth(cell))
		}
		l.headed = l.headed || len(s.cells) > 0 || s.headed
		for _, v := range append(c.values(i), c.value[i]) {
			values = max(values, ansi.StringWidth(c.listed(i, v)))
		}
		values = max(values, s.widest)
	}
	l.headed = l.headed && len(c.Columns) > 0
	if l.headed {
		l.label = max(l.label, ansi.StringWidth(column(c.Columns, 0))+2)
		for k := range cells {
			if cells[k] > 0 {
				cells[k] = max(cells[k], ansi.StringWidth(column(c.Columns, l.pos(k))))
			}
		}
		values = max(values, ansi.StringWidth(column(c.Columns, l.before+1)))
	}
	// Detail labels may also take the room of the cells before the value.
	for _, w := range cells[:l.before] {
		if w > 0 {
			detail -= w + 2
		}
	}
	l.label = max(l.label, detail)
	rest := values + 2
	for _, w := range cells {
		if w > 0 {
			rest += w + 2
		}
	}
	l.value = min(max(min(l.label, width-rest), width/3), l.label)
	over := l.value + rest - width
	for k := len(cells) - 1; k >= 0 && over > 0; k-- {
		switch w := cells[k]; {
		case w == 0:
		case w-over >= 4:
			cells[k], over = w-over, 0
		default:
			cells[k], over = 0, over-w-2
		}
	}
	// The label takes back what a dropped cell left over.
	if over < 0 {
		l.value = min(l.value-over, l.label)
	}
	l.cells, l.values = cells, values
	return l
}

func indentOf(path []*Group) int {
	n := 0
	for _, g := range path {
		if g.Label != "" {
			n += len(groupIndent)
		}
	}
	return n
}

func column(heads []string, k int) string {
	if k < len(heads) {
		return heads[k]
	}
	return ""
}

func (l rowLayout) head(heads []string) string {
	row := "  " + fit(column(heads, 0), l.value-2)
	return row + l.columns(func(k int) string { return column(heads, l.pos(k)) }, l.valueText(column(heads, l.before+1)))
}

// valueText places a value, or the value's head, in the value column.
func (l rowLayout) valueText(text string) string {
	if a := l.at(l.before + 1); a != AlignLeft || l.trailed() {
		return a.place(text, l.values)
	}
	return text
}

// line draws row i, indented by pad, in room cells, and returns its notes.
func (c *Rows) line(i int, l rowLayout, pad, room int) (string, string) {
	r, o := c.Rows[i], c.Rows[i].option()
	focused := i == c.Cursor && l.focus
	lead := "  "
	if focused {
		lead = "❯ "
	}
	notes := o.Note
	add := func(note string) {
		if notes != "" {
			notes += "; "
		}
		notes += note
	}
	if len(c.missing[i]) > 0 {
		add("requires " + c.names(c.missing[i]))
	}
	if o.ReadOnly != "" {
		add(o.ReadOnly)
	}
	if len(c.clash[i]) > 0 {
		notes = strings.TrimSuffix("same key as "+c.keyNames(i)+"; "+notes, "; ")
	}
	row := lead + fit(o.Label, l.value-pad-2)
	value, stuck := l.valueText(c.marked(i)), c.stuck(i)
	switch {
	case r.editing():
	case len(c.clash[i]) > 0:
		value = Error.Render(value)
	case c.changed(i):
		value = Warning.Render(value)
	case stuck:
		value = Muted.Render(value)
	}
	row += l.columns(func(k int) string { return column(r.spec().cells, k) }, value)
	if notes != "" {
		row += "  " + Muted.Render(notes)
	}
	row = clip(row, room)
	switch {
	case focused:
		row = Focus.Render(row)
	case stuck:
		row = Muted.Render(row)
	}
	return row, notes
}

// clippedNote returns the notes of the row at the cursor when they do not
// fit its line at width.
func (c *Rows) clippedNote(width int) string {
	t := c.tree()
	if c.Cursor >= len(c.Rows) || !slices.Contains(t.stops, c.Cursor) {
		return ""
	}
	pad := indentOf(t.paths[c.Cursor])
	l := c.layout(width, c.allTree())
	l.focus = true
	row, notes := c.line(c.Cursor, l, pad, 1<<16)
	if ansi.StringWidth(row) <= width-pad {
		return ""
	}
	return notes
}

// parts splits the value row i shows into its parts, which ", " separates as
// it does keys.
func (c *Rows) parts(i int) []string {
	return strings.Split(c.listed(i, c.value[i]), ", ")
}

// marked returns the value row i shows, with the parts its ValueErrors name
// in the Error role.
func (c *Rows) marked(i int) string {
	errs := c.Rows[i].spec().errs
	if len(errs) == 0 {
		return c.listed(i, c.value[i])
	}
	parts := c.parts(i)
	for k := range parts {
		if slices.Contains(errs, k) {
			parts[k] = Error.Render(parts[k])
		}
	}
	return strings.Join(parts, ", ")
}

// below draws what goes below row i while it has the focus, indented by pad,
// in room cells: what the row draws there while it takes the keys, or else
// its Detail.
func (c *Rows) below(i int, l rowLayout, pad, room int) []string {
	if lines := c.Rows[i].lines(room - 2); len(lines) > 0 {
		return lines
	}
	detail := c.Rows[i].spec().detail
	if len(detail) == 0 {
		return nil
	}
	// The label and each cell before the value take two cells after their
	// column.
	at, limit := l.value+2-pad, 1<<16
	for _, w := range l.cells[:l.before] {
		if w > 0 {
			at += w + 2
		}
	}
	if l.trailed() {
		limit = l.values
	}
	shown := c.listed(i, c.value[i])
	if a := l.at(l.before + 1); a != AlignLeft {
		gap := max(l.values-ansi.StringWidth(shown), 0)
		if a == AlignCenter {
			gap /= 2
		}
		at, limit = at+gap, l.values-gap
	}
	var starts []int
	cell := 0
	for _, part := range c.parts(i) {
		starts = append(starts, cell)
		cell += ansi.StringWidth(part + ", ")
	}
	var lines []string
	for _, d := range detail {
		row := "    " + fit(d.Label, at-6)
		cell := at
		for k, mark := range d.Marks {
			if k >= len(starts) || starts[k] >= limit {
				break
			}
			row += spaces(at + starts[k] - cell)
			cell = max(cell, at+starts[k])
			row += mark
			cell += ansi.StringWidth(mark)
		}
		lines = append(lines, Muted.Render(clip(strings.TrimRight(row, " "), room)))
	}
	return lines
}

// fit shortens text to cells, with an ellipsis, and pads it two cells past.
func fit(text string, cells int) string {
	text = clip(text, max(cells, 0))
	return text + strings.Repeat(" ", max(cells, 0)-ansi.StringWidth(text)+2)
}

func clip(text string, cells int) string {
	if ansi.StringWidth(text) <= cells {
		return text
	}
	return ansi.Truncate(text, cells, "…")
}

package teakit

import (
	"cmp"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// Choices is a list of rows that each hold one of their values, shown in a
// column beside the labels. Up and down move between the rows, PgUp and PgDn
// jump between groups or move a page without them, space takes the next value
// the row allows, e edits a row with an edit function or does what space does
// on another row, and enter answers. Use it as a Step's Screen; after the
// step, Picked holds what was picked and Result the values in effect. A
// changed value is shown in the Warning role. Rows that do not fit the
// terminal scroll with the cursor.
type Choices struct {
	Title string
	// Body is the explanation under the title; nil for none.
	Body func(width int) string
	Rows []ChoiceRow
	// After draws separators after the last row.
	After []string
	// Columns heads the label, each cell, and the value, where a row shown has
	// cells or Edit. Missing ones are blank.
	Columns []string
	// Align places each cell and the value in its column, with its head, at
	// the positions of Columns; missing ones are AlignLeft. The label stays
	// at the left. A value column not at the left is as wide as the widest
	// value the rows can take, and notes follow it.
	Align []Align
	// Picked has one value per row in input order, set in place; a missing
	// one starts as the row's Current. A row that a prerequisite turned off
	// returns to its picked value when the prerequisite is on again.
	Picked []string
	// OnChange runs after a row takes a value, with its index, and once with
	// -1 before the first draw. It may change Picked and what the rows show,
	// such as their labels, Detail, and ValueErrors; the rows then settle
	// again, without running it again.
	OnChange func(row int)
	// Confirm, when set, runs on enter. Its error refuses the values, shown
	// until the next key; otherwise its Confirmation lists the rows that
	// change and asks before answering.
	Confirm func() (Confirmation, error)
	// CheckKey, when set, runs on each key entered for a row, with the row.
	// Its error refuses the key, and entry goes on with the error shown; a
	// warning it returns with the key stays below the list until the next key.
	CheckKey func(key Key, row int) (warning string, err error)
	Cursor   int
	Hint     string
	// KeyHint replaces Hint while a key is typed.
	KeyHint string
	// MenuHint replaces Hint while e offers the choices of a row of keys.
	MenuHint string

	kept        [][]string // what an edit row moves through besides Values
	value       []string   // the values in effect
	missing     [][]int    // the prerequisites that are off
	withdrawn   []bool     // one of them was on when the screen opened
	width       int
	message     message
	review      *review // the confirmation while it is up
	entry       *keyEntry
	menu        *keyMenu   // the choices of e on a row of keys while they are up
	noWindow    bool       // a window did not open, so keys are typed
	keys        *keyBoard  // the pages whose rows compete for keys; nil for this one alone
	clash       [][]keyRow // the rows that hold the same key as each row
	clashKey    []string   // the first key each row shares
	hidden      []bool     // the rows a search hides; nil for none
	keyTitle    string     // the window's title in place of the row's label
	outerSubmit bool       // a container's Submit item submits it; enter does what e does
}

// ChoiceRow is a row of Choices. A prerequisite in Requires is on while its
// value is not one of its Off values. While one is off, the row can only stay
// at its Current value or turn off, and turning one off moves the row to its
// Current value if that is off, or else to its first Off value. An excluded
// prerequisite is ignored. A ReadOnly row keeps its value whatever its
// prerequisites hold.
type ChoiceRow struct {
	Option
	// Values are what space moves through, in order.
	Values []string
	// Current is the value the row starts from; empty for its first value.
	Current string
	// Off holds the values that leave the row off.
	Off []string
	// WhileOff, one of Values, is offered with the Off values while a
	// prerequisite is being turned off, and taken in place of a value that is
	// not off. Set Current to it for a row whose prerequisite is off already.
	// When the prerequisites are on again, the row takes its first value.
	WhileOff string
	// Cells are the columns between the label and the value.
	Cells []string
	// Edit, when set, takes a new value on e, from the value in effect, or
	// reports false to leave it. Space moves through Values, the texts the row
	// started from, and those taken. It runs while the screen is up, so it
	// must not use the terminal.
	Edit func(value string) (string, bool)
	// Format shows a value; nil shows it as it is, or a key row's key with the
	// symbols of macOS. It runs on every change, so it may show what other rows
	// hold.
	Format func(value string) string
	// Key makes the row hold a key combination, written as ParseKey writes it.
	// e enters another: on macOS in a window, which receives what a terminal
	// cannot, and otherwise, or on Tab there, typed below the list.
	// Its Values that are Off stand for no key, those it could hold as its
	// keys, such as ctrl+b, hold them, and the others stand for DefaultKey.
	Key bool
	// MaxKeys is how many keys a key row may hold; 0 means one. Its keys are
	// joined with " | " and shown separated by ", ". With more than one, e
	// first offers, in a box below the row, to change the keys, add one while
	// there is room, or remove one.
	MaxKeys int
	// DefaultKey is the key of the row while it stands at one of its Values
	// that stands for it. A row with one competes for its keys as a key row
	// does: two rows that hold the same key are marked, and refused on
	// submission, unless both stand at one of their Values.
	DefaultKey string
	// KeyScope sets the rows that compete: only those of the same scope.
	KeyScope string
	// Link, when set, makes space and e move the focus to the row it names
	// instead of changing this row. A row on another page is followed only in
	// a container that holds both pages, which opens the tabs on the way.
	Link *ChoiceLink
	// Detail holds lines shown in the Muted role below the row while it has
	// the focus.
	Detail []DetailLine
	// ValueErrors holds positions, from 0, of the parts of the value shown
	// to draw in the Error role. The parts are separated by ", ", as keys
	// are.
	ValueErrors []int
}

// DetailLine is a line below a focused row: a label in the label column,
// then Marks, each starting under the part of the value shown at its
// position, the parts being separated by ", ". Marks past the last part are
// left out.
type DetailLine struct {
	Label string
	Marks []string
}

// ChoiceLink names a row of a Choices page.
type ChoiceLink struct {
	// Page holds the row; nil for the page of the link.
	Page *Choices
	Row  int
}

func (r ChoiceRow) current() string {
	if r.Current == "" && len(r.Values) > 0 {
		return r.Values[0]
	}
	return r.Current
}

func (c *Choices) start() {
	c.message, c.review, c.entry, c.menu, c.keys, c.outerSubmit = message{}, nil, nil, nil, nil, false
	for i := len(c.Picked); i < len(c.Rows); i++ {
		c.Picked = append(c.Picked, c.Rows[i].current())
	}
	c.kept = make([][]string, len(c.Rows))
	for i, r := range c.Rows {
		if r.edits() {
			c.keep(i, r.current())
			c.keep(i, c.Picked[i])
		}
	}
	c.Cursor = c.tree().visibleFocus(c.Cursor)
	c.settle()
	c.react(-1)
}

func (c *Choices) resize(width int)           { c.width = width }
func (c *Choices) entering() bool             { return c.entry != nil || c.menu != nil }
func (c *Choices) land(last bool)             { c.Cursor = c.tree().end(last, c.Cursor) }
func (c *Choices) loses() bool                { return c.changes() > 0 }
func (c *Choices) options() []Option          { return optionsOf(c.Rows) }
func (c *Choices) tree() groupTree            { return optionsTree(shown(c.options(), c.hidden), false) }
func (c *Choices) allTree() groupTree         { return optionsTree(c.options(), false) }
func (c *Choices) label(i int) string         { return ansi.Strip(c.Rows[i].Label) }
func (c *Choices) changed(i int) bool         { return c.value[i] != c.Rows[i].current() }
func (c *Choices) values(i int) []string      { return slices.Concat(c.Rows[i].Values, c.kept[i]) }
func (c *Choices) isOff(i int, v string) bool { return slices.Contains(c.Rows[i].Off, v) }

func optionsOf(rows []ChoiceRow) []Option {
	options := make([]Option, len(rows))
	for i, r := range rows {
		options[i] = r.Option
	}
	return options
}

// edit takes what the window that receives a key says.
func (c *Choices) edit(msg tea.Msg) tea.Cmd {
	if m, ok := msg.(windowLine); ok && c.entry != nil && c.entry.window == m.w {
		return c.heard(m)
	}
	return nil
}

// Result returns the values in effect in input order, and an empty value for
// an excluded row.
func (c *Choices) Result() []string { return slices.Clone(c.value) }

// changes counts the rows whose value in effect is not their Current.
func (c *Choices) changes() int {
	n := 0
	for i, r := range c.Rows {
		if !r.Excluded && c.changed(i) {
			n++
		}
	}
	return n
}

// settle finds the values in effect. Prerequisites come before the rows that
// need them, so one pass is enough.
func (c *Choices) settle() {
	n := len(c.Rows)
	c.value, c.missing, c.withdrawn = make([]string, n), make([][]int, n), make([]bool, n)
	on := make([]bool, n)
	for i, r := range c.Rows {
		if r.Excluded {
			continue
		}
		if r.ReadOnly == "" {
			for _, j := range r.Requires {
				if j < 0 || j >= i || c.Rows[j].Excluded || on[j] {
					continue
				}
				c.missing[i] = append(c.missing[i], j)
				if !c.isOff(j, c.Rows[j].current()) {
					c.withdrawn[i] = true
				}
			}
		}
		value, current := c.Picked[i], r.current()
		// A picked WhileOff value ends when the prerequisites are on.
		if r.WhileOff != "" && r.ReadOnly == "" && value == r.WhileOff && !c.whileOff(i) && len(r.Values) > 0 {
			value = r.Values[0]
		}
		// A prerequisite that was off already keeps the row where it started;
		// one that is being turned off takes the row with it.
		switch {
		case c.whileOff(i):
			if !c.isOff(i, value) {
				value = r.WhileOff
			}
		case len(c.missing[i]) > 0 && !c.isOff(i, value):
			if !c.withdrawn[i] || c.isOff(i, current) {
				value = current
			} else if len(r.Off) > 0 {
				value = r.Off[0]
			}
		}
		c.value[i] = value
		on[i] = !c.isOff(i, value)
	}
	c.findClashes()
}

func (c *Choices) whileOff(i int) bool {
	r := c.Rows[i]
	return r.WhileOff != "" && len(c.missing[i]) > 0 && (c.withdrawn[i] || r.current() == r.WhileOff)
}

// allowed reports whether row i may take v while a prerequisite is off.
func (c *Choices) allowed(i int, v string) bool {
	r := c.Rows[i]
	if r.WhileOff != "" && v == r.WhileOff {
		return c.whileOff(i)
	}
	switch {
	case len(c.missing[i]) == 0, c.isOff(i, v):
		return true
	case c.whileOff(i):
		return false
	}
	return !c.withdrawn[i] && v == r.current()
}

// next returns the allowed value after the one in effect, and false when the
// row has no other to take.
func (c *Choices) next(i int) (string, bool) {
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

// keep adds text to what edit row i moves through. A key row keeps only
// keys it can hold.
func (c *Choices) keep(i int, text string) {
	r := c.Rows[i]
	if slices.Contains(r.Values, text) || slices.Contains(c.kept[i], text) {
		return
	}
	if _, ok := c.holds(i, text); r.Key && !ok {
		return
	}
	c.kept[i] = append(c.kept[i], text)
}

// stuck reports a row that cannot take another value as it stands.
func (c *Choices) stuck(i int) bool {
	r := c.Rows[i]
	if r.Link != nil {
		return false
	}
	if r.ReadOnly != "" {
		return true
	}
	if r.edits() && len(c.missing[i]) == 0 {
		return false
	}
	_, ok := c.next(i)
	return !ok
}

func (c *Choices) press(msg tea.KeyPressMsg, e edges, room func() int) (outcome, tea.Cmd) {
	key := msg.String()
	if v := c.review; v != nil {
		submit, closed := v.press(msg, c.width, room)
		if closed {
			c.review = nil
		}
		if submit {
			return answered, nil
		}
		return kept, nil
	}
	if c.entry != nil {
		c.pressEntry(msg)
		return kept, nil
	}
	if c.menu != nil {
		return kept, c.pressMenu(msg)
	}
	if out := paneEdge(key, e); out != kept {
		return out, nil
	}
	c.message = message{}
	if key == "enter" {
		if !c.outerSubmit {
			return c.submit(), nil
		}
		key = "e"
	}
	c.Cursor = c.tree().visibleFocus(c.Cursor)
	order := c.tree().stops
	if out := listEdge(key, e, slices.Index(order, c.Cursor), len(order)); out != kept {
		return out, nil
	}
	if len(order) == 0 {
		return kept, nil
	}
	if l := c.Rows[c.Cursor].Link; l != nil && (key == "space" || key == "e") {
		return c.follow(*l), nil
	}
	switch key {
	case "up", "k", "down", "j":
		delta := 1
		if key == "up" || key == "k" {
			delta = -1
		}
		c.Cursor = order[Move(slices.Index(order, c.Cursor), delta, len(order))]
	case "pgup", "pgdown":
		c.Cursor = c.tree().jump(c.Cursor, groupDirection(key), 1, pageSize(room()))
	case "space":
		c.change(false)
	case "e":
		return kept, c.change(c.Rows[c.Cursor].edits())
	}
	return kept, nil
}

// follow moves the cursor of the page that l names to its row. Another page
// goes out as outLink, for the container around both to open; it finds the
// link at this page's cursor.
func (c *Choices) follow(l ChoiceLink) outcome {
	page := l.Page
	if page == nil {
		page = c
	}
	page.Cursor = page.tree().visibleFocus(l.Row)
	if page == c {
		return kept
	}
	return outLink
}

// change moves the row at the cursor to its next value, or edits it.
func (c *Choices) change(edit bool) tea.Cmd {
	i := c.Cursor
	r := c.Rows[i]
	if err := checkOrder(c.options()); err != nil {
		c.message = message{Error, err.Error()}
		return nil
	}
	if r.ReadOnly != "" {
		c.message = message{Error, r.ReadOnly}
		return nil
	}
	var v string
	var ok bool
	switch {
	case edit && len(c.missing[i]) > 0:
	case edit && r.Key:
		return c.choose(i)
	case edit:
		if v, ok = r.Edit(c.value[i]); !ok {
			return nil
		}
	default:
		v, ok = c.next(i)
	}
	if !ok {
		if len(c.missing[i]) > 0 {
			c.message = message{Error, c.label(i) + " requires " + c.names(c.missing[i]) + "."}
		}
		return nil
	}
	c.take(i, v, "")
	return nil
}

// take gives row i the value v, and says what else changed, after note.
func (c *Choices) take(i int, v, note string) {
	before := slices.Clone(c.value)
	c.Picked[i] = v
	if c.Rows[i].edits() {
		c.keep(i, v)
	}
	c.settle()
	c.react(i)
	var also []int
	for j := range c.Rows {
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

// react runs OnChange for row, or for none with -1. An edit row keeps a value
// picked there as if it had been taken.
func (c *Choices) react(row int) {
	if c.OnChange == nil {
		return
	}
	before := slices.Clone(c.Picked)
	c.OnChange(row)
	for i, r := range c.Rows {
		if r.edits() && c.Picked[i] != before[i] {
			c.keep(i, c.Picked[i])
		}
	}
	c.settle()
}

func (c *Choices) names(rows []int) string {
	names := make([]string, len(rows))
	for k, i := range rows {
		names[k] = c.label(i)
	}
	return strings.Join(names, ", ")
}

func (c *Choices) submit() outcome {
	// A container refuses the keys of all its pages.
	if c.keys == nil {
		if p, i, text := clashing([]*Choices{c}); p != nil {
			c.Cursor, c.message = i, message{Error, text}
			return kept
		}
	}
	if c.Confirm == nil {
		return answered
	}
	conf, err := c.Confirm()
	if err != nil {
		c.message = message{Error, err.Error()}
		return kept
	}
	c.review = &review{Confirmation: conf, pages: []reviewPage{{c: c}}}
	return kept
}

func (c *Choices) chrome() chrome {
	if v := c.review; v != nil {
		return chrome{title: v.Title, hint: v.Hint, keepEmpty: true}
	}
	if c.menu != nil {
		return chrome{title: c.Title, body: c.Body, hint: cmp.Or(c.MenuHint, c.Hint), message: c.message, keepEmpty: true}
	}
	if c.entry != nil {
		hint := c.Hint
		if c.KeyHint != "" && c.entry.window == nil {
			hint = c.KeyHint
		}
		return chrome{title: c.Title, body: c.Body, hint: hint, message: c.message, field: c.field(), keepEmpty: true}
	}
	return chrome{title: c.Title, body: c.Body, hint: c.Hint, message: c.message, note: c.clippedNote, keepEmpty: true}
}

func (c *Choices) items(width int, focus bool) paneRows {
	if v := c.review; v != nil {
		return v.rows(width)
	}
	t := c.tree()
	// Columns keep their widths while a search narrows the rows.
	l := c.layout(width, c.allTree())
	l.focus = focus && slices.Contains(t.stops, c.Cursor)
	v := listView{
		groupTree: t, cursor: c.Cursor, after: c.After,
		before: func(i int) []string { return c.Rows[i].Before },
	}
	r := v.rows(width, func(i, pos, room int) ([]string, int) {
		row, _ := c.line(i, l, width-room, room)
		lines := []string{row}
		if i == c.Cursor && l.focus {
			lines = append(lines, c.below(i, l, width-room, room)...)
		}
		return lines, 0
	})
	list := paneRows{r.items, r.window}
	if !l.headed {
		return list
	}
	head := Muted.Render(clip(l.head(c.Columns), width))
	return paneRows{
		all: append([]string{head}, r.items...),
		window: func(room int) []string {
			if room < 2 {
				return list.draw(room)
			}
			return append([]string{head}, list.draw(room-1)...)
		},
	}
}

// choiceLayout is where the columns of the rows shown start.
type choiceLayout struct {
	value  int   // the column the values start at
	values int   // the widest value
	cells  []int // the width of each cell; 0 leaves it out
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
func (l choiceLayout) at(k int) Align {
	if k < len(l.align) {
		return l.align[k]
	}
	return AlignLeft
}

// layout measures the rows shown. Labels are shortened so that the cells and
// the widest value fit, but never below a third of the width; then cells give
// way from the last one.
func (c *Choices) layout(width int, t groupTree) choiceLayout {
	l := choiceLayout{align: c.Align}
	values, count := 0, 0
	for _, r := range c.Rows {
		if !r.Excluded {
			count = max(count, len(r.Cells))
		}
	}
	cells := make([]int, count)
	detail := 0
	for _, i := range t.order {
		r := c.Rows[i]
		l.label = max(l.label, ansi.StringWidth(r.Label)+2+indentOf(t.paths[i]))
		// Detail labels start a step inside the label and end two cells
		// before the value.
		for _, d := range r.Detail {
			detail = max(detail, ansi.StringWidth(d.Label)+4+indentOf(t.paths[i]))
		}
		for k, cell := range r.Cells {
			cells[k] = max(cells[k], ansi.StringWidth(cell))
		}
		l.headed = l.headed || len(r.Cells) > 0 || r.edits()
		for _, v := range append(c.values(i), c.value[i]) {
			values = max(values, ansi.StringWidth(c.show(i, v)))
		}
		if r.Key {
			// The widest key is five modifiers with Space, and keys are
			// separated by ", ".
			key := ansi.StringWidth(FormatKey("fn+ctrl+option+shift+cmd+space"))
			values = max(values, (key+2)*r.maxKeys()-2)
		}
	}
	l.headed = l.headed && len(c.Columns) > 0
	if l.headed {
		l.label = max(l.label, ansi.StringWidth(column(c.Columns, 0))+2)
		for k := range cells {
			if cells[k] > 0 {
				cells[k] = max(cells[k], ansi.StringWidth(column(c.Columns, k+1)))
			}
		}
		values = max(values, ansi.StringWidth(column(c.Columns, count+1)))
	}
	// Detail labels may also take the room of the cells.
	for _, w := range cells {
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

func (l choiceLayout) head(heads []string) string {
	row := "  " + fit(column(heads, 0), l.value-2)
	for k, w := range l.cells {
		if w > 0 {
			row += l.at(k+1).place(column(heads, k+1), w) + "  "
		}
	}
	return row + l.valueText(column(heads, len(l.cells)+1))
}

// valueText places a value, or the value's head, in the value column.
func (l choiceLayout) valueText(text string) string {
	if a := l.at(len(l.cells) + 1); a != AlignLeft {
		return a.place(text, l.values)
	}
	return text
}

// line draws row i, indented by pad, in room cells, and returns its notes.
func (c *Choices) line(i int, l choiceLayout, pad, room int) (string, string) {
	r := c.Rows[i]
	focused := i == c.Cursor && l.focus
	lead := "  "
	if focused {
		lead = "❯ "
	}
	notes := r.Note
	add := func(note string) {
		if notes != "" {
			notes += "; "
		}
		notes += note
	}
	if len(c.missing[i]) > 0 {
		add("requires " + c.names(c.missing[i]))
	}
	if r.ReadOnly != "" {
		add(r.ReadOnly)
	}
	if len(c.clash[i]) > 0 {
		notes = strings.TrimSuffix("same key as "+c.keyNames(i)+"; "+notes, "; ")
	}
	row := lead + fit(r.Label, l.value-pad-2)
	for k, w := range l.cells {
		if w > 0 {
			row += l.at(k+1).place(column(r.Cells, k), w) + "  "
		}
	}
	value, stuck := l.valueText(c.marked(i)), c.stuck(i)
	switch {
	case len(c.clash[i]) > 0:
		value = Error.Render(value)
	case c.changed(i):
		value = Warning.Render(value)
	case stuck:
		value = Muted.Render(value)
	}
	row += value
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
func (c *Choices) clippedNote(width int) string {
	t := c.tree()
	if !slices.Contains(t.stops, c.Cursor) {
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

func (c *Choices) show(i int, v string) string {
	r := c.Rows[i]
	switch {
	case v == "" && r.edits():
		return "none"
	case r.Format != nil:
		return r.Format(v)
	case r.Key:
		return FormatKey(v)
	}
	return v
}

// parts splits the value row i shows into its parts, which ", " separates as
// it does keys.
func (c *Choices) parts(i int) []string {
	return strings.Split(c.show(i, c.value[i]), ", ")
}

// marked returns the value row i shows, with the parts its ValueErrors name
// in the Error role.
func (c *Choices) marked(i int) string {
	errs := c.Rows[i].ValueErrors
	if len(errs) == 0 {
		return c.show(i, c.value[i])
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
// in room cells: the choices of e while they are up, or else its Detail.
func (c *Choices) below(i int, l choiceLayout, pad, room int) []string {
	if m := c.menu; m != nil && m.row == i {
		return m.lines(room - 2)
	}
	r := c.Rows[i]
	if len(r.Detail) == 0 {
		return nil
	}
	// The label and each cell take two cells after their column.
	at, limit := l.value+2-pad, 1<<16
	for _, w := range l.cells {
		if w > 0 {
			at += w + 2
		}
	}
	shown := c.show(i, c.value[i])
	if a := l.at(len(l.cells) + 1); a != AlignLeft {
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
	for _, d := range r.Detail {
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

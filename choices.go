package teakit

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// Choices is a list of rows that each hold one of their values, shown in a
// column beside the labels. Up and down move between the rows, space and
// right take the next value the row allows, left the one before, and enter
// answers. Use it as a Step's Screen; after the step, Picked holds what was
// picked and Result the values in effect. A changed value is shown in the
// Warning role. Rows that do not fit the terminal scroll with the cursor.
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
	// Picked has one value per row in input order, set in place; a missing
	// one starts as the row's Current. A row that a prerequisite turned off
	// returns to its picked value when the prerequisite is on again.
	Picked []string
	// OnChange runs after a row takes a value, with its index, and once with
	// -1 before the first draw. It may change Picked and the rows' labels;
	// the rows then settle again, without running it again.
	OnChange func(row int)
	// Confirm, when set, runs on enter with the values in effect. Its error
	// refuses them, shown until the next key; otherwise its Confirmation
	// lists the rows that change and asks before answering.
	Confirm func(result []string) (Confirmation, error)
	Cursor  int
	Hint    string

	kept      [][]string // what an edit row moves through besides Values
	value     []string   // the values in effect
	missing   [][]int    // the prerequisites that are off
	withdrawn []bool     // one of them was on when the screen opened
	width     int
	message   message
	review    *review // the confirmation while it is up
}

// ChoiceRow is a row of Choices. A prerequisite in Requires is on while its
// value is not one of its Off values. While one is off, the row can only stay
// at its Current value or turn off, and turning one off moves the row to its
// Current value if that is off, or else to its first Off value. An excluded
// prerequisite is ignored. A ReadOnly row keeps its value whatever its
// prerequisites hold.
type ChoiceRow struct {
	Option
	// Values are what space and right move through, in order.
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
	// Edit, when set, takes a new value on space, from the value in effect, or
	// reports false to leave it. Left and right move through Values, the texts
	// the row started from, and those taken. It runs while the screen is up,
	// so it must not use the terminal.
	Edit func(value string) (string, bool)
	// Format shows a value; nil shows it as it is. It runs on every change, so
	// it may show what other rows hold.
	Format func(value string) string
}

// Confirmation lists the rows that change before Choices answers. Left and
// right choose between Submit and Back, and enter or space runs the chosen
// one. Up and down scroll the list; esc and shift+tab go back to the rows.
type Confirmation struct {
	Title string
	// Notes has text below a row, by input index. A row with a note is listed
	// even when it keeps its value.
	Notes []string
	Hint  string
}

type review struct {
	Confirmation
	top  int  // the line at the top, when they do not all fit
	back bool // Back is chosen instead of Submit
}

func (r ChoiceRow) current() string {
	if r.Current == "" && len(r.Values) > 0 {
		return r.Values[0]
	}
	return r.Current
}

func (c *Choices) start() {
	c.message, c.review = message{}, nil
	for i := len(c.Picked); i < len(c.Rows); i++ {
		c.Picked = append(c.Picked, c.Rows[i].current())
	}
	c.kept = make([][]string, len(c.Rows))
	for i, r := range c.Rows {
		if r.Edit != nil {
			c.keep(i, r.current())
			c.keep(i, c.Picked[i])
		}
	}
	c.Cursor = c.tree().visibleFocus(c.Cursor)
	c.settle()
	c.react(-1)
}

func (c *Choices) resize(width int)           { c.width = width }
func (c *Choices) edit(tea.Msg) tea.Cmd       { return nil }
func (c *Choices) typing() bool               { return false }
func (c *Choices) loses() bool                { return c.changes() > 0 }
func (c *Choices) options() []Option          { return optionsOf(c.Rows) }
func (c *Choices) tree() groupTree            { return optionsTree(c.options(), false) }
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

// next returns the allowed value after the one in effect, or before it when
// dir is -1, and false when the row has no other to take.
func (c *Choices) next(i, dir int) (string, bool) {
	values := c.values(i)
	n := len(values)
	at := slices.Index(values, c.value[i])
	extra := 0
	if at < 0 {
		extra = 1
	}
	for k := 1; k < n+extra; k++ {
		to := n - k
		switch {
		case at >= 0:
			to = ((at+dir*k)%n + n) % n
		case dir > 0:
			to = k - 1
		}
		if c.allowed(i, values[to]) {
			return values[to], true
		}
	}
	return "", false
}

// keep adds text to what edit row i moves through.
func (c *Choices) keep(i int, text string) {
	if !slices.Contains(c.Rows[i].Values, text) && !slices.Contains(c.kept[i], text) {
		c.kept[i] = append(c.kept[i], text)
	}
}

// stuck reports a row that cannot take another value as it stands.
func (c *Choices) stuck(i int) bool {
	r := c.Rows[i]
	if r.ReadOnly != "" {
		return true
	}
	if r.Edit != nil && len(c.missing[i]) == 0 {
		return false
	}
	_, ok := c.next(i, 1)
	return !ok
}

func (c *Choices) press(msg tea.KeyPressMsg, back bool, room func() int) (outcome, tea.Cmd) {
	key := msg.String()
	if c.review != nil {
		return c.confirm(msg, room), nil
	}
	if out := paneEdge(key, back); out != kept {
		return out, nil
	}
	c.message = message{}
	if key == "enter" {
		return c.submit(), nil
	}
	order := c.tree().order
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
	case "space":
		c.change(1, c.Rows[c.Cursor].Edit != nil)
	case "right", "l":
		c.change(1, false)
	case "left", "h":
		c.change(-1, false)
	}
	return kept, nil
}

// change moves the row at the cursor to its next value in dir, or edits it.
func (c *Choices) change(dir int, edit bool) {
	i := c.Cursor
	r := c.Rows[i]
	if err := checkOrder(c.options()); err != nil {
		c.message = message{Error, err.Error()}
		return
	}
	if r.ReadOnly != "" {
		c.message = message{Error, r.ReadOnly}
		return
	}
	var v string
	var ok bool
	switch {
	case edit && len(c.missing[i]) > 0:
	case edit:
		if v, ok = r.Edit(c.value[i]); !ok {
			return
		}
	default:
		v, ok = c.next(i, dir)
	}
	if !ok {
		if len(c.missing[i]) > 0 {
			c.message = message{Error, c.label(i) + " requires " + c.names(c.missing[i]) + "."}
		}
		return
	}
	before := slices.Clone(c.value)
	c.Picked[i] = v
	if r.Edit != nil {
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
	if len(also) > 0 {
		c.message = message{Warning, "Also changed " + c.names(also) + "."}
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
		if r.Edit != nil && c.Picked[i] != before[i] {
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
	if c.Confirm == nil {
		return answered
	}
	conf, err := c.Confirm(c.Result())
	if err != nil {
		c.message = message{Error, err.Error()}
		return kept
	}
	c.review = &review{Confirmation: conf}
	return kept
}

func (c *Choices) chrome() chrome {
	if v := c.review; v != nil {
		return chrome{title: v.Title, hint: v.Hint, keepEmpty: true}
	}
	return chrome{title: c.Title, body: c.Body, hint: c.Hint, message: c.message, note: c.clippedNote, keepEmpty: true}
}

func (c *Choices) items(width int) paneRows {
	if c.review != nil {
		return c.reviewRows(width)
	}
	t := c.tree()
	l := c.layout(width, t)
	v := listView{
		groupTree: t, cursor: c.Cursor, after: c.After,
		before: func(i int) []string { return c.Rows[i].Before },
	}
	r := v.rows(width, func(i, pos, room int) ([]string, int) {
		row, _ := c.line(i, l, width-room, room)
		return []string{row}, 0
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
	cells  []int // the width of each cell; 0 leaves it out
	label  int   // the widest label, with its lead and indentation
	headed bool
}

// layout measures the rows shown. Labels are shortened so that the cells and
// the widest value fit, but never below a third of the width; then cells give
// way from the last one.
func (c *Choices) layout(width int, t groupTree) choiceLayout {
	var l choiceLayout
	values, count := 0, 0
	for _, r := range c.Rows {
		if !r.Excluded {
			count = max(count, len(r.Cells))
		}
	}
	cells := make([]int, count)
	for _, i := range t.order {
		r := c.Rows[i]
		l.label = max(l.label, ansi.StringWidth(r.Label)+2+indentOf(t.paths[i]))
		for k, cell := range r.Cells {
			cells[k] = max(cells[k], ansi.StringWidth(cell))
		}
		l.headed = l.headed || len(r.Cells) > 0 || r.Edit != nil
		for _, v := range append(c.values(i), c.value[i]) {
			values = max(values, ansi.StringWidth(c.show(i, v)))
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
	l.cells = cells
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
			row += fit(column(heads, k+1), w)
		}
	}
	return row + column(heads, len(l.cells)+1)
}

// line draws row i, indented by pad, in room cells, and returns its notes.
func (c *Choices) line(i int, l choiceLayout, pad, room int) (string, string) {
	r := c.Rows[i]
	focused := i == c.Cursor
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
	row := lead + fit(r.Label, l.value-pad-2)
	for k, w := range l.cells {
		if w > 0 {
			row += fit(column(r.Cells, k), w)
		}
	}
	value, stuck := c.show(i, c.value[i]), c.stuck(i)
	switch {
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
	if !slices.Contains(t.order, c.Cursor) {
		return ""
	}
	pad := indentOf(t.paths[c.Cursor])
	row, notes := c.line(c.Cursor, c.layout(width, t), pad, 1<<16)
	if ansi.StringWidth(row) <= width-pad {
		return ""
	}
	return notes
}

func (c *Choices) show(i int, v string) string {
	r := c.Rows[i]
	switch {
	case v == "" && r.Edit != nil:
		return "none"
	case r.Format != nil:
		return r.Format(v)
	}
	return v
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

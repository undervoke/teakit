package teakit

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Fieldset is a set of fields, the questions of a form, one after another.
// The cursor is on one item of one field: up and down move item by item
// through every field as through one list, and left and right go to the
// group or the field before or after, stopping at the ends. Enter does what
// the field does with it, and a field that takes the answer, by enter or a
// number, goes on to the next field, and the last completes the fieldset. A
// field gone to this way, or opened on, starts on its pick, and one without
// a pick on its first item. Esc goes out of the fieldset; in one that is a
// Form's step, it goes back to the field before, on the item its cursor was
// on, and out from the first field. / calls a field's search filter to
// narrow its options or rows; the enter that takes the answer releases it,
// whether the field takes the answer or not, and esc releases it before
// going out or back. Use a fieldset as a ScreenStack's or a Form's Screen;
// after it closes, each field holds its answer.
type Fieldset struct {
	Title string
	// Body is the explanation under the title; nil for none.
	Body   func(width int) string
	Fields []FieldsetField
	// After draws separators at the end.
	After []string
	Hint  string
	// Across lays the fields side by side, each in a column that scrolls on
	// its own below its first row, where every column is at least 20 cells
	// wide inside its Border; elsewhere the fields stack. Groups, Before, and
	// After show only while the fields stack. Up and down move within
	// each field as in a list of its own.
	Across bool
	// Border frames the columns laid across; the zero value draws a line
	// between them.
	Border Border

	blank
	at      int         // the field at the cursor
	shown   bool        // the fieldset was shown before
	answers []string    // each field's answer when the fieldset was shown
	tops    map[int]int // the first row each column shows below its first, across
	needs   map[int]int // the width each field takes as first drawn across, for the width in needsAt
	needsAt int
}

// FieldsetField places a field in a fieldset. Before draws separators before the
// field and any headers it introduces; an empty string draws a line.
type FieldsetField struct {
	Field  Field
	Group  *Group
	Before []string
	// Shows reports whether the field is shown, and may read what the other
	// fields hold, such as the Pick of a SelectField. A field it hides is
	// skipped and left unchecked. Nil shows the field.
	Shows func() bool
}

// Field is a field of a Fieldset: an InputField, a SelectField, a CheckField,
// an OrderField, or a ToggleField. A fieldset reaches its fields only through
// these methods.
type Field interface {
	// start readies the field for a new showing.
	start()
	// types reports that printable keys go into the field's text; elsewhere
	// letters act as keys.
	types() bool
	// stops returns the item at the cursor and how many items the field
	// has.
	stops() (at, n int)
	// home returns the item the cursor starts on when the focus goes to the
	// field: a SelectField's pick, and the first item elsewhere.
	home() int
	// point puts the cursor on item pos, and blur takes it away.
	point(pos int)
	blur()
	// jump moves the cursor as left and right do in a list, and reports
	// false when it is at the end already.
	jump(dir int) bool
	resize(width int)
	// update handles a message with the cursor in the field. completed
	// means the item at the cursor took the answer, or on enter that the
	// field has nothing to take; outOpen and outLink go out of the
	// fieldset, which then passes on what opened and linked return.
	update(msg tea.Msg, form bool) (outcome, tea.Cmd)
	// editing reports that the field takes every key, as a text row being
	// edited or a filter being typed in does; the fieldset then passes it every
	// message.
	editing() bool
	// filterAt returns the field's search filter, which esc releases before
	// going back; nil for a field without one.
	filterAt() *searchFilter
	// accepted checks the answer and keeps why it was rejected.
	accepted() bool
	// held returns the answer as it stands, to tell whether it changed.
	held() string
	// draw returns the field's rows, with the cursor in it when here, which
	// of them the cursor is on, and how many from the first one stay as the
	// rest scroll in a column.
	draw(width int, here bool) (rows []string, cursor, head int)
	// settle offers the field's options for what the other fields hold,
	// undoes a pick or check no longer offered, and reports whether it undid
	// one.
	settle() bool
	// reviewed, tally, opened, and linked are as a Page's.
	reviewed(g *Group) []reviewPage
	tally(widest bool) tally
	opened() (Screen, func())
	linked() Page
}

func (f *Fieldset) entering() bool {
	return f.at < len(f.Fields) && (f.Fields[f.at].Field.types() || f.Fields[f.at].Field.editing())
}

func (f *Fieldset) land(last bool) {
	all := f.places()
	if len(all) == 0 {
		return
	}
	if last {
		f.goTo(all[len(all)-1])
	} else {
		f.goTo(all[0])
	}
}

func (f *Fieldset) loses() bool {
	for i, item := range f.Fields {
		if item.Field.held() != f.answers[i] {
			return true
		}
	}
	return false
}

// start readies the fieldset for a showing: shown again, the cursor starts on
// the place it was on where that still shows, and otherwise in the first field.
func (f *Fieldset) start() {
	last, again := place{field: f.at}, f.shown && f.at < len(f.Fields)
	if again {
		last.item, _ = f.Fields[f.at].Field.stops()
	}
	f.answers, f.shown, f.tops, f.needs = nil, true, nil, nil
	for _, item := range f.Fields {
		item.Field.start()
		item.Field.blur()
	}
	f.settle()
	for _, item := range f.Fields {
		f.answers = append(f.answers, item.Field.held())
	}
	shareKeys(f.reviewed(nil))
	if again && slices.Contains(f.places(), last) {
		f.goTo(last)
		return
	}
	if order := f.tree().order; len(order) > 0 {
		f.at = order[0]
	}
	if units := f.fields(); len(units) > 0 {
		f.enter(units[0])
	}
}

func (f *Fieldset) linked() Page {
	if f.at < len(f.Fields) {
		return f.Fields[f.at].Field.linked()
	}
	return nil
}

// opened returns the screen the field at the cursor asks to show; once it
// answers, the fields settle, as after a key.
func (f *Fieldset) opened() (Screen, func()) {
	if f.at >= len(f.Fields) {
		return nil, nil
	}
	screen, answered := f.Fields[f.at].Field.opened()
	if screen == nil {
		return nil, nil
	}
	return screen, func() {
		if answered != nil {
			answered()
		}
		f.settle()
	}
}

// filterAt returns the filter of the field at the cursor.
func (f *Fieldset) filterAt() *searchFilter {
	if f.at < len(f.Fields) {
		return f.Fields[f.at].Field.filterAt()
	}
	return nil
}

func (f *Fieldset) reviewed(g *Group) []reviewPage {
	var pages []reviewPage
	for _, item := range f.Fields {
		pages = append(pages, item.Field.reviewed(g)...)
	}
	return pages
}

func (f *Fieldset) narrow([]query) (int, bool) { return 0, true }

func (f *Fieldset) tally(widest bool) tally {
	var t tally
	for _, item := range f.Fields {
		t.add(item.Field.tally(widest))
	}
	return t
}

func (f *Fieldset) held() string {
	var parts []string
	for _, item := range f.Fields {
		parts = append(parts, item.Field.held())
	}
	return strings.Join(parts, "\x1f")
}

func (f *Fieldset) resize(width int) {
	for _, item := range f.Fields {
		item.Field.resize(max(width-item.Group.indent(), 1))
	}
}

func (f *Fieldset) shows(i int) bool {
	return f.Fields[i].Shows == nil || f.Fields[i].Shows()
}

func (f *Fieldset) tree() groupTree {
	return buildTree(len(f.Fields), func(i int) *Group { return f.Fields[i].Group }, f.shows)
}

// place is an item of a field.
type place struct{ field, item int }

// places lists the items of the fields shown in display order. A field
// without items has none.
func (f *Fieldset) places() []place {
	var all []place
	for _, i := range f.tree().order {
		_, n := f.Fields[i].Field.stops()
		for k := range n {
			all = append(all, place{i, k})
		}
	}
	return all
}

// here returns the position of the cursor in all, or -1 when it is on none.
func (f *Fieldset) here(all []place) int {
	item := 0
	if f.at < len(f.Fields) {
		item, _ = f.Fields[f.at].Field.stops()
	}
	return slices.Index(all, place{f.at, item})
}

// goTo moves the cursor to s, taking it away from the field it leaves.
func (f *Fieldset) goTo(s place) {
	if s.field != f.at && f.at < len(f.Fields) {
		f.Fields[f.at].Field.blur()
	}
	f.at = s.field
	if f.at < len(f.Fields) {
		if _, n := f.Fields[f.at].Field.stops(); n > 0 {
			f.Fields[f.at].Field.point(s.item)
		}
	}
}

// enter moves the cursor to field i, on the item it starts on.
func (f *Fieldset) enter(i int) { f.goTo(place{i, f.Fields[i].Field.home()}) }

// walk moves the cursor to the item before or after, as in a list: out at
// the ends where the edges allow, around them otherwise. Fields laid across
// are each a list of their own.
func (f *Fieldset) walk(key string, e edges) outcome {
	all := f.places()
	if f.Across {
		col := slices.DeleteFunc(slices.Clone(all), func(s place) bool { return s.field != f.at })
		if len(col) > 0 {
			all = col
		}
	}
	if len(all) == 0 {
		return kept
	}
	pos := f.here(all)
	if out := listEdge(key, e, pos, len(all)); out != kept {
		return out
	}
	dir := 1
	if key == "up" {
		dir = -1
	}
	f.goTo(all[Move(pos, dir, len(all))])
	return kept
}

// unit moves the cursor as left and right do in its field's list, then to
// the field before or after, stopping at the ends: left in the first field
// stops at its first item, so that it reaches the top item, where it leaves
// when the edges allow. Fields laid across stay in their column, which Tab
// and Shift+Tab leave.
func (f *Fieldset) unit(key string, e edges) outcome {
	all := f.places()
	if out := listEdge(key, e, f.here(all), len(all)); out != kept {
		return out
	}
	dir := groupDirection(key)
	switch {
	case f.at < len(f.Fields) && f.Fields[f.at].Field.jump(dir):
	case f.Across:
	case dir < 0 && len(all) > 0 && f.at == all[0].field:
		f.goTo(place{f.at, 0})
	default:
		f.jump(dir)
	}
	return kept
}

// fields lists the fields that have items, in display order.
func (f *Fieldset) fields() []int {
	var units []int
	for _, s := range f.places() {
		if len(units) == 0 || units[len(units)-1] != s.field {
			units = append(units, s.field)
		}
	}
	return units
}

// jump enters the field dir from the cursor, stopping at the ends.
func (f *Fieldset) jump(dir int) {
	units := f.fields()
	if len(units) == 0 {
		return
	}
	pos := max(slices.Index(units, f.at), 0)
	if to := units[min(max(pos+dir, 0), len(units)-1)]; to != f.at {
		f.enter(to)
	}
}

// settle offers each field's options for what the others hold, and undoes
// the picks and checks no longer offered until none is.
func (f *Fieldset) settle() {
	for undone := true; undone; {
		undone = false
		for _, item := range f.Fields {
			undone = item.Field.settle() || undone
		}
	}
}

func (f *Fieldset) press(msg tea.KeyPressMsg, e edges, _ func() int) (outcome, tea.Cmd) {
	out, cmd := f.key(msg, e)
	f.settle()
	return out, cmd
}

// key handles a key, before the fields settle.
func (f *Fieldset) key(msg tea.KeyPressMsg, e edges) (outcome, tea.Cmd) {
	if f.at < len(f.Fields) && f.Fields[f.at].Field.editing() {
		_, cmd := f.Fields[f.at].Field.update(msg, false)
		return kept, cmd
	}
	if !f.entering() {
		msg = letterKey(msg)
	}
	key := msg.String()
	switch key {
	case "esc":
		if at := f.filterAt(); at != nil && at.on() {
			return f.update(msg, e.form)
		}
		if !e.step {
			return outEsc, nil
		}
		return f.back(), nil
	case "backspace":
		if !f.entering() {
			return paneEdge(key, e), nil
		}
	case "up", "down":
		return f.walk(key, e), nil
	case "tab", "shift+tab":
		dir := 1
		if key == "shift+tab" {
			dir = -1
		}
		f.jump(dir)
		return kept, nil
	case "left", "right":
		if !f.entering() {
			return f.unit(key, e), nil
		}
	}
	if f.at >= len(f.Fields) {
		return kept, nil
	}
	return f.update(msg, e.form)
}

// back goes to the field before, on the item its cursor was on, or out of
// the fieldset from the first.
func (f *Fieldset) back() outcome {
	units := f.fields()
	pos := slices.Index(units, f.at)
	if pos <= 0 {
		return outEsc
	}
	item, _ := f.Fields[units[pos-1]].Field.stops()
	f.goTo(place{units[pos-1], item})
	return kept
}

// letterKey turns k, j, h, and l into the arrows they stand for.
func letterKey(msg tea.KeyPressMsg) tea.KeyPressMsg {
	switch msg.String() {
	case "k":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "j":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "h":
		return tea.KeyPressMsg{Code: tea.KeyLeft}
	case "l":
		return tea.KeyPressMsg{Code: tea.KeyRight}
	}
	return msg
}

func (f *Fieldset) edit(msg tea.Msg) tea.Cmd {
	if f.at >= len(f.Fields) {
		return nil
	}
	_, cmd := f.update(msg, false)
	f.settle()
	return cmd
}

// update passes a message to the field at the cursor. A field that takes
// the answer goes on to the next, and the last completes the fieldset.
func (f *Fieldset) update(msg tea.Msg, form bool) (outcome, tea.Cmd) {
	out, cmd := f.Fields[f.at].Field.update(msg, form)
	switch out {
	case outOpen, outLink, submitted, outBack:
		return out, cmd
	case completed:
		// The pick changes what the fields after it offer, so the next
		// field is the one shown once they settle.
		f.settle()
		units := f.fields()
		if slices.Index(units, f.at) == len(units)-1 {
			return completed, cmd
		}
		f.jump(1)
	}
	return kept, cmd
}

// accepted checks every answer again, since one can be rejected for what
// another field holds, and moves to the first rejected one as displayed.
func (f *Fieldset) accepted() bool {
	for _, i := range f.tree().order {
		if !f.Fields[i].Field.accepted() {
			f.enter(i)
			return false
		}
	}
	return true
}

func (f *Fieldset) chrome() chrome {
	return chrome{title: f.Title, body: f.Body, hint: f.filterAt().hint(f.Hint)}
}

func (f *Fieldset) items(width int, focus bool) paneRows {
	if f.Across {
		if cols := f.columns(width); cols != nil {
			return f.across(cols, focus)
		}
		f.resize(width)
	}
	v := listView{
		groupTree: f.tree(), cursor: f.at, after: f.After, gaps: true,
		before: func(i int) []string { return f.Fields[i].Before },
	}
	r := v.rows(width, func(i, _, width int) ([]string, int) {
		rows, cursor, _ := f.Fields[i].Field.draw(width, i == f.at && focus)
		return rows, cursor
	})
	if filter := f.filterAt(); filter != nil && filter.caret {
		r.lead = 1 // the top of the filter's box
	}
	return paneRows{all: r.items, window: r.window}
}

// indented wraps text that does not fit in what is left of width after prefix,
// and continues its lines under the first one. Text that fits keeps its spaces,
// which may line up columns.
func indented(prefix, text string, width int) string {
	indent := ansi.StringWidth(prefix)
	if room := max(width-indent, 1); lipgloss.Width(text) > room {
		text = Wrap(text, room)
	}
	return prefix + strings.ReplaceAll(text, "\n", "\n"+strings.Repeat(" ", indent))
}

// drawField draws a field's title and help above its answer; a field with
// neither has no rows above it.
func drawField(title, help string, width int, here bool) []string {
	if title == "" && help == "" {
		return nil
	}
	role := Subhead
	if here {
		role = Header
	}
	rows := strings.Split(role.Render(indented("  ", title, width)), "\n")
	if help != "" {
		rows = append(rows, strings.Split(Muted.Render(indented("  ", help, width)), "\n")...)
	}
	return rows
}

// answerIndent is the column of a field's answer, after its marker.
const answerIndent = 4

// drawUnder draws what is said about a field's answer.
func drawUnder(role Role, text string, width int) []string {
	if text == "" {
		return nil
	}
	return strings.Split(role.Render(indented(strings.Repeat(" ", answerIndent), text, width)), "\n")
}

// drawItems draws a field's items below lines, under its filter's box, which
// kept shows while the filter is off, and returns the row of the cursor: on
// the box's text while the caret is in it. The rows down to the box stay as
// the items scroll, or the first one where no box shows.
func drawItems(lines []string, filter *searchFilter, kept bool, r rows, width int, here bool) ([]string, int, int) {
	cursor, head := 0, 1
	if here && filter.caret {
		cursor = len(lines) + 1
	}
	if box := filter.lines(width-2, kept); box != nil {
		for _, line := range box {
			lines = append(lines, "  "+line)
		}
		head = len(lines)
	}
	if here && !filter.caret {
		cursor = len(lines) + r.row
	}
	for _, line := range r.items {
		lines = append(lines, "  "+line)
	}
	return lines, cursor, head
}

// InputField is a Fieldset's field for typing text.
type InputField struct {
	Title string
	Input
	// Note, when set, remarks on the text as it stands, such as that it names
	// no file yet; empty for nothing.
	Note func(text string) string

	note string // what Note gave for Value
}

func (f *InputField) start() {
	f.Input.start()
	f.remark()
}

func (f *InputField) remark() {
	if f.Note != nil {
		f.note = f.Note(f.Value)
	}
}

func (f *InputField) point(int) {
	f.text.CursorEnd()
	f.text.Focus()
}

func (f *InputField) types() bool       { return true }
func (f *InputField) stops() (int, int) { return 0, 1 }
func (f *InputField) home() int         { return 0 }
func (f *InputField) blur()             { f.text.Blur() }

func (f *InputField) editing() bool                { return false }
func (f *InputField) reviewed(*Group) []reviewPage { return nil }
func (f *InputField) jump(int) bool                { return false }
func (f *InputField) opened() (Screen, func())     { return nil, nil }
func (f *InputField) linked() Page                 { return nil }
func (f *InputField) tally(bool) tally             { return tally{} }
func (f *InputField) filterAt() *searchFilter      { return nil }
func (f *InputField) settle() bool                 { return false }

func (f *InputField) resize(width int) {
	// The cursor takes one column past the text's end, before the unit.
	f.room = max(width-answerIndent-1-ansi.StringWidth(f.Unit), 1)
	f.fit()
}

// update takes the text on enter once it passes its check, and edits it on
// any other message.
func (f *InputField) update(msg tea.Msg, _ bool) (outcome, tea.Cmd) {
	if m, ok := msg.(tea.KeyPressMsg); ok && m.String() == "enter" {
		if f.check() {
			return completed, nil
		}
		return kept, nil
	}
	before := f.Value
	cmd := f.edit(msg)
	if f.Value != before {
		f.remark()
	}
	return kept, cmd
}

func (f *InputField) accepted() bool { return f.check() }

func (f *InputField) held() string { return f.Value }

func (f *InputField) draw(width int, here bool) ([]string, int, int) {
	rows := drawField(f.Title, "", width, here)
	cursor := 0
	switch {
	case here:
		cursor = len(rows)
		rows = append(rows, Focus.Render("  ❯ ")+f.view())
	case f.Value == "":
		rows = append(rows, "    "+f.view())
	default:
		rows = append(rows, f.answer())
	}
	rows = append(rows, drawUnder(Error, f.text.invalid, width)...)
	return append(rows, drawUnder(Muted, f.note, width)...), cursor, 1
}

// answer draws the text while the cursor is elsewhere.
func (f *InputField) answer() string {
	text := "  > " + ansi.Truncate(f.shown(f.Value), f.room, "…")
	if f.text.invalid == "" {
		text = Chosen.Render(text)
	}
	if f.Unit != "" {
		text += Muted.Render(" " + f.Unit)
	}
	return text
}

// SelectField is a Fieldset's field that takes one of its numbered options.
// Pick is the index in Options, even when groups change their display
// order. Enter picks the option at the cursor and goes on; a number picks
// its option, and space the one at the cursor or, on the pick, undoes it,
// which two fields that narrow each other need to change both.
type SelectField struct {
	Title   string
	Help    string
	Options []Option
	// After draws separators after the last option.
	After []string
	// Offers reports whether option i is offered, and may read what the other
	// fields hold. It runs again after every change, from opening on, and a
	// pick it no longer offers is undone. The search filter only narrows what
	// is shown, and undoes nothing. Nil offers every option.
	Offers func(i int) bool
	// Filter lets / call the search filter.
	Filter bool
	// FilterShown keeps the search filter's box shown while it is off, and lets
	// / call it as Filter does.
	FilterShown bool
	// Typed, when set, notes a last row that takes typed text of its own, for
	// a value the options do not offer. The search filter does not narrow
	// it. Picking it sets Text.
	Typed string
	// Pick is the option picked, or -1 for none yet, which the fieldset does not
	// accept unless Text holds a typed value.
	Pick int
	// Text is the text picked from the Typed row, while Pick is -1.
	Text string

	listState
	at      int   // the option at the cursor, or the Typed row past them
	entry   Input // the Typed row's text
	invalid string
}

// list returns the field as the list it is, whose keys it takes: a number
// or enter picks, and / calls its filter.
func (f *SelectField) list() list {
	l := list{listState: &f.listState, options: f.Options, after: f.After, cursor: &f.at,
		one: true, pick: &f.Pick, text: &f.Text, filters: f.Filter || f.FilterShown, kept: f.FilterShown}
	if f.Typed != "" {
		l.options = append(f.Options[:len(f.Options):len(f.Options)], Option{Note: f.Typed})
		l.input = &f.entry
	}
	return l
}

func (f *SelectField) start() {
	f.invalid = ""
	if f.Pick >= 0 {
		f.Text = ""
	}
	f.entry = Input{Value: f.Text}
	if at := f.pickedRow(); at >= 0 {
		f.at = at
	}
	f.list().start()
}

func (f *SelectField) stops() (int, int) { return f.list().tree().at(f.at) }

func (f *SelectField) home() int {
	pos, _ := f.list().tree().at(f.pickedRow())
	return pos
}

// pickedRow returns the option picked, or the Typed row where Text came from
// it, or -1 for none.
func (f *SelectField) pickedRow() int {
	if f.Pick < 0 && f.Text != "" && f.Typed != "" {
		return len(f.Options)
	}
	return f.Pick
}

func (f *SelectField) point(pos int) {
	l := f.list()
	f.at, f.digit = l.tree().stops[pos], ""
	l.focusInput()
}

func (f *SelectField) jump(dir int) bool {
	l := f.list()
	f.digit = ""
	defer l.focusInput()
	return l.tree().step(&f.at, dir)
}

func (f *SelectField) blur() {
	f.message = message{}
	f.entry.text.Blur()
}
func (f *SelectField) types() bool                  { return f.list().typing() }
func (f *SelectField) editing() bool                { return f.filter.caret }
func (f *SelectField) reviewed(*Group) []reviewPage { return nil }
func (f *SelectField) resize(int)                   {}
func (f *SelectField) opened() (Screen, func())     { return nil, nil }
func (f *SelectField) linked() Page                 { return nil }
func (f *SelectField) tally(bool) tally             { return tally{} }
func (f *SelectField) filterAt() *searchFilter      { return f.list().filterAt() }

// settle offers the options for what the other fields hold, and undoes a
// pick no longer offered.
func (f *SelectField) settle() bool {
	if f.Offers == nil {
		return false
	}
	f.hidden = withheld(f.Options, f.Offers)
	undone := f.Pick >= 0 && f.Pick < len(f.Options) && f.hidden[f.Pick]
	if undone {
		f.Pick = -1
	}
	f.list().keepCursor()
	return undone
}

// update picks the option at the cursor on enter, or the option a complete
// number names. Either releases the filter, picked or not; after the pick,
// which the Typed row needs the filter's text for.
func (f *SelectField) update(msg tea.Msg, form bool) (outcome, tea.Cmd) {
	m, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return kept, f.list().edit(msg)
	}
	r := f.list().press(m, edges{form: form})
	if !r.entered {
		return r.out, r.cmd
	}
	picked := f.pick()
	f.list().release()
	if picked {
		return completed, r.cmd
	}
	return kept, r.cmd
}

// pick takes the row at the cursor unless it is refused.
func (f *SelectField) pick() bool {
	l := f.list()
	if !slices.Contains(l.tree().stops, f.at) {
		f.message = message{Error, "Choose one."}
		return false
	}
	if !l.pickAt() {
		return false
	}
	f.invalid = ""
	return true
}

func (f *SelectField) held() string { return strconv.Itoa(f.Pick) + "\x1f" + f.Text }

// accepted refuses a field without a pick while it has an option to pick.
func (f *SelectField) accepted() bool {
	i := f.Pick
	if i < 0 && f.Text == "" && f.pickable() || i >= 0 && i < len(f.Options) && f.Options[i].Excluded {
		f.invalid = "Choose one."
		return false
	}
	return true
}

// pickable reports whether an option offered can be picked.
func (f *SelectField) pickable() bool {
	for j, o := range f.Options {
		if !o.Excluded && !o.Unfocusable && o.ReadOnly == "" && (f.hidden == nil || !f.hidden[j]) {
			return true
		}
	}
	return false
}

func (f *SelectField) draw(width int, here bool) ([]string, int, int) {
	l := f.list()
	shown := l.shown()
	v := listView{
		groupTree: optionsTree(shown, l.input != nil), cursor: f.at, after: f.After,
		before: func(i int) []string { return shown[i].Before },
	}
	r := v.rows(width-2, func(i, rank, width int) ([]string, int) {
		o, picked := shown[i], l.picked(i)
		focused := here && !f.filter.caret && rank >= 0 && i == f.at
		marker := "  "
		switch {
		case focused:
			marker = "❯ "
		case !here && picked:
			marker = "> "
		}
		label := o.Label
		if l.entered(i) {
			label = f.entry.view()
		}
		drawn := indented(marker+numbered(rank, len(v.numbers)), o.annotated(label, ""), width)
		switch {
		case o.ReadOnly != "" && !focused:
			drawn = Muted.Render(drawn)
		case picked:
			drawn = Chosen.Render(drawn)
		}
		return strings.Split(drawn, "\n"), 0
	})
	lines, cursor, head := drawItems(drawField(f.Title, f.Help, width, here), &f.filter.searchFilter, f.FilterShown, r, width, here)
	return append(lines, drawUnder(Error, cmp.Or(f.message.text, f.invalid), width)...), cursor, head
}

// withheld returns which options offers leaves out, the Excluded ones
// included.
func withheld(options []Option, offers func(i int) bool) []bool {
	hidden := make([]bool, len(options))
	for i, o := range options {
		hidden[i] = o.Excluded || !offers(i)
	}
	return hidden
}

// CheckField is a Fieldset's field that checks any number of its numbered
// options, as a MultiSelect does: space or x checks or unchecks the option at
// the cursor, a checks every option, and n clears the direct checks. A number
// moves to its option.
type CheckField struct {
	Title   string
	Help    string
	Options []Option
	// After draws separators after the last option.
	After []string
	// Checked has one entry per option in input order, set in place; a
	// missing one is unchecked, as is an option appended while it shows.
	Checked []bool
	// Origins and LockDependencies are as in MultiSelect.
	Origins          []CheckOrigin
	LockDependencies bool
	// Accept, when set, checks the answer on submission. Its error is shown
	// under the options until the next key.
	Accept func(checked []bool) error
	// Offers is as in SelectField: a check of an option it no longer offers
	// is undone, with the options that require it, whatever LockDependencies
	// says.
	Offers func(i int) bool
	// Order lists the checked options by index in Options, in the order they
	// were checked, set in place: checking appends at the end, unchecking
	// removes, and an OrderField rearranges them. Opening appends checked
	// options it lacks in input order.
	Order []int
	// Filter lets / call the search filter.
	Filter bool
	// FilterShown keeps the search filter's box shown while it is off, and lets
	// / call it as Filter does.
	FilterShown bool
	// Add, when set, is a last row that opens a screen to add an option. The
	// search filter does not narrow it, and is released once that screen
	// answers, so that the option shows.
	Add *AddRow

	listState
	cursor  int      // an option, or addRow
	opening *opening // the screen the Add row asks to show
}

func (f *CheckField) list() list {
	return list{listState: &f.listState, options: f.Options, after: f.After, cursor: &f.cursor, filters: f.Filter || f.FilterShown, kept: f.FilterShown, add: f.Add,
		checks: &checkList{checked: f.Checked, origins: &f.Origins, order: &f.Order, lock: f.LockDependencies, accept: f.Accept}}
}

func (f *CheckField) start() {
	for len(f.Checked) < len(f.Options) {
		f.Checked = append(f.Checked, false)
	}
	f.list().start()
}

func (f *CheckField) stops() (int, int) { return f.list().tree().at(f.cursor) }
func (f *CheckField) home() int         { return 0 }
func (f *CheckField) point(pos int)     { f.cursor = f.list().tree().stops[pos] }
func (f *CheckField) jump(dir int) bool { return f.list().tree().step(&f.cursor, dir) }

// settle readies options added since the last call, unchecked where Checked
// lacks them, offers the options for what the other fields hold, and undoes
// the checks no longer offered.
func (f *CheckField) settle() bool {
	for len(f.Checked) < len(f.Options) {
		f.Checked = append(f.Checked, false)
	}
	if len(f.Origins) < len(f.Options) {
		for i := len(f.Origins); i < len(f.Options); i++ {
			f.Origins = append(f.Origins, CheckOrigin{Direct: f.Checked[i]})
		}
		f.list().checks.keepOrder()
	}
	if f.Offers == nil {
		return false
	}
	f.hidden = withheld(f.Options, f.Offers)
	undone := f.list().checks.withdraw(f.Options, f.hidden)
	f.list().keepCursor()
	return undone
}

func (f *CheckField) filterAt() *searchFilter { return f.list().filterAt() }
func (f *CheckField) blur()                   { f.message = message{} }

// update completes on enter, as a MultiSelect does.
func (f *CheckField) update(msg tea.Msg, form bool) (outcome, tea.Cmd) {
	m, ok := msg.(tea.KeyPressMsg)
	switch {
	case !ok:
		return kept, f.list().edit(msg)
	case f.filter.caret:
		return kept, f.list().press(m, edges{}).cmd
	}
	key := m.String()
	if f.cursor == addRow && (key == "enter" || key == "space" || key == "e" || key == "x") {
		f.message = message{}
		if f.opening = f.Add.ask(key); f.opening != nil {
			return outOpen, nil
		}
		return kept, nil
	}
	switch key {
	case "enter":
		l := f.list()
		out := kept
		if form {
			out = l.formEnter(edges{form: true}, "enter", l.tree())
		}
		l.release()
		if out == kept {
			out = completed
		}
		return out, nil
	case "x":
		m = tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}
	}
	return kept, f.list().press(m, edges{}).cmd
}

func (f *CheckField) accepted() bool               { return f.list().accepted() }
func (f *CheckField) held() string                 { return fmt.Sprint(f.Checked) }
func (f *CheckField) tally(widest bool) tally      { return checkTally(f.Options, f.Checked, widest) }
func (f *CheckField) types() bool                  { return false }
func (f *CheckField) editing() bool                { return f.filter.caret }
func (f *CheckField) reviewed(*Group) []reviewPage { return nil }
func (f *CheckField) resize(int)                   {}
func (f *CheckField) linked() Page                 { return nil }

func (f *CheckField) opened() (Screen, func()) {
	o := f.opening
	f.opening = nil
	return o.screen, func() {
		if o.answered != nil {
			o.answered()
		}
		f.list().release()
	}
}

func (f *CheckField) draw(width int, here bool) ([]string, int, int) {
	r := f.list().optionList(here).rows(width - 2)
	lines, cursor, head := drawItems(drawField(f.Title, f.Help, width, here), &f.filter.searchFilter, f.FilterShown, r, width, here)
	return append(lines, drawUnder(f.message.role, f.message.text, width)...), cursor, head
}

// AddRow is a last row of an OrderField's or a CheckField's list, whose
// enter, space, and e show the screen Opens returns in place of the whole
// view, as an OpenRow does; esc there comes back with the field as it was.
// Answered runs when that screen answers, and may append an option, which
// shows above the row while the cursor stays on it. The row directly follows the
// options, without a number, and shows › after Label. It is no option:
// nothing checks, counts, moves, or removes it, and it stays while the field
// has no option to show.
type AddRow struct {
	Label    string
	Opens    func() Screen
	Answered func()
}

// addRow is the cursor on the AddRow. It is no index, so it stays on the row
// as options are added.
const addRow = -1

// ask returns the screen key asks to show on the row; nil for none.
func (a *AddRow) ask(key string) *opening {
	if key != "enter" && key != "space" && key != "e" || a.Opens == nil {
		return nil
	}
	screen := a.Opens()
	if screen == nil {
		return nil
	}
	return &opening{row: addRow, screen: screen, answered: a.Answered}
}

func (a *AddRow) draw(width int, focused bool) []string {
	text := a.Label + "  ›"
	if focused {
		return strings.Split(Focus.Render(indented("❯ ", text, width)), "\n")
	}
	return strings.Split(indented("  ", text, width), "\n")
}

// OrderField is a Fieldset's field that holds the options checked in Pool, in
// its Order, which it rearranges: shift+up and shift+down move the option at
// the cursor, stopping at the ends, and d or delete unchecks it in Pool.
// Enter takes the order, or with Opens shows the screen of the option at the
// cursor.
type OrderField struct {
	Title string
	Help  string
	// Pool holds the options. It need not be a field of the fieldset itself,
	// where the user has nothing to check.
	Pool *CheckField
	// Heads head positions of the order: each is drawn over the position of
	// its index, and the last over every position from its own on, such as
	// "Primary" and "Fallback". They keep their positions as the options
	// move, and the numbers run on across them.
	Heads []string
	// Value returns what option i of Pool shows in a column beside the
	// options, under ValueHead, which stands on the line of Title. It runs on
	// every draw. Nil for no values.
	Value     func(i int) string
	ValueHead string
	// Opens returns the screen that enter, space, and e show for option i of
	// Pool in place of the whole view, as an OpenRow does; esc there comes
	// back with the field as it was. Answered runs when that screen answers,
	// and may change the option. Each option shows › after its value.
	// Without a screen from Opens, the keys leave the option as it is.
	Opens    func(i int) Screen
	Answered func(i int)
	// OnChange runs after a key here moves or removes an option, with Pool
	// already changed. Its error undoes the change, and is shown under the
	// options until the next key.
	OnChange func() error
	// Add, when set, is a last row that opens a screen to add an option,
	// under none of the Heads.
	Add *AddRow
	// Empty is shown in place of the options while there are none; unset, it
	// is "None checked".
	Empty string

	cursor  int // in Pool.Order, or addRow
	message message
	refused string   // why the last key was refused
	opening *opening // the screen the option at the cursor asks to show
}

func (f *OrderField) home() int                    { return 0 }
func (f *OrderField) blur()                        { f.message, f.refused = message{}, "" }
func (f *OrderField) types() bool                  { return false }
func (f *OrderField) editing() bool                { return false }
func (f *OrderField) reviewed(*Group) []reviewPage { return nil }
func (f *OrderField) resize(int)                   {}
func (f *OrderField) linked() Page                 { return nil }
func (f *OrderField) tally(bool) tally             { return tally{} }
func (f *OrderField) filterAt() *searchFilter      { return nil }
func (f *OrderField) accepted() bool               { return true }
func (f *OrderField) held() string                 { return fmt.Sprint(f.Pool.Order) }

func (f *OrderField) start() {
	f.message, f.refused, f.opening = message{}, "", nil
	f.Pool.start()
}

// stops counts the Add row past the options.
func (f *OrderField) stops() (at, n int) {
	at, n = f.cursor, len(f.Pool.Order)
	if f.Add != nil {
		if at == addRow {
			at = n
		}
		n++
	}
	return at, n
}

func (f *OrderField) point(pos int) {
	f.cursor, f.refused = pos, ""
	if f.Add != nil && pos >= len(f.Pool.Order) {
		f.cursor = addRow
	}
}

func (f *OrderField) jump(dir int) bool {
	at, n := f.stops()
	to := min(max(at+dir*jumpSpan, 0), max(n-1, 0))
	f.point(to)
	return to != at
}

func (f *OrderField) opened() (Screen, func()) {
	o := f.opening
	f.opening = nil
	return o.screen, o.answered
}

// settle settles the pool, which may be no field of the fieldset, and keeps
// the cursor on an option it still holds.
func (f *OrderField) settle() bool {
	undone := f.Pool.settle()
	switch n := len(f.Pool.Order); {
	case f.Add != nil && (n == 0 || f.cursor == addRow):
		f.cursor = addRow
	default:
		f.cursor = max(min(f.cursor, n-1), 0)
	}
	return undone
}

// update moves or unchecks the option at the cursor, opens its screen, or
// takes the order on enter.
func (f *OrderField) update(msg tea.Msg, _ bool) (outcome, tea.Cmd) {
	m, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return kept, nil
	}
	f.message, f.refused = message{}, ""
	order, k := f.Pool.Order, f.cursor
	key := m.String()
	if k == addRow {
		if f.opening = f.Add.ask(key); f.opening != nil {
			return outOpen, nil
		}
		return kept, nil
	}
	switch key {
	case "enter", "space", "e":
		if f.Opens != nil && k < len(order) {
			return f.show(order[k]), nil
		}
		if key == "enter" {
			return completed, nil
		}
	case "shift+up", "shift+down":
		to := k - 1
		if key == "shift+down" {
			to = k + 1
		}
		if to >= 0 && to < len(order) {
			f.change(func() {
				order[k], order[to] = order[to], order[k]
				f.cursor = to
			})
		}
	case "d", "delete":
		if k < len(order) {
			f.change(func() {
				pool := f.Pool.list()
				pool.changeChecks("space", order[k])
				f.message, pool.message = pool.message, message{}
			})
		}
	}
	return kept, nil
}

// show asks to show option i's screen, unless the option is read-only or has
// none.
func (f *OrderField) show(i int) outcome {
	if f.refused = f.Pool.Options[i].ReadOnly; f.refused != "" {
		return kept
	}
	screen := f.Opens(i)
	if screen == nil {
		return kept
	}
	f.opening = &opening{row: i, screen: screen, answered: func() {
		if f.Answered != nil {
			f.Answered(i)
		}
	}}
	return outOpen
}

// change runs do, then OnChange where do changed the order, and puts back
// what the pool held when OnChange refuses it.
func (f *OrderField) change(do func()) {
	pool, order, cursor := f.Pool, f.Pool.Order, f.cursor
	before, checked, origins := slices.Clone(order), slices.Clone(pool.Checked), slices.Clone(pool.Origins)
	do()
	if f.OnChange == nil || slices.Equal(pool.Order, before) {
		return
	}
	err := f.OnChange()
	if err == nil {
		return
	}
	copy(order, before)
	copy(pool.Checked, checked)
	copy(pool.Origins, origins)
	pool.Order, f.cursor = order, cursor
	f.message, f.refused = message{}, err.Error()
}

// options returns the options in their order, under their heads.
func (f *OrderField) options() []Option {
	heads := make([]*Group, len(f.Heads))
	for i, label := range f.Heads {
		heads[i] = &Group{Label: label}
	}
	var options []Option
	for pos, k := range f.Pool.Order {
		o := f.Pool.Options[k]
		option := Option{Label: o.Label, Note: o.Note, ReadOnly: o.ReadOnly}
		if len(heads) > 0 {
			option.Group = heads[min(pos, len(heads)-1)]
		}
		options = append(options, option)
	}
	return options
}

// values returns what each option shows beside it, in their order; nil for
// nothing.
func (f *OrderField) values() []string {
	if f.Value == nil && f.Opens == nil {
		return nil
	}
	values := make([]string, len(f.Pool.Order))
	for pos, k := range f.Pool.Order {
		var parts []string
		if f.Value != nil {
			parts = append(parts, f.Value(k))
		}
		if f.Opens != nil {
			parts = append(parts, "›")
		}
		values[pos] = strings.TrimLeft(strings.Join(parts, " "), " ")
	}
	return values
}

func (f *OrderField) draw(width int, here bool) ([]string, int, int) {
	l := optionList{options: f.options(), add: f.Add, cursor: f.cursor, blurred: !here}
	var lines []string
	if values := f.values(); len(values) > 0 {
		l.values = newValueColumn(l.options, values, f.Title, f.ValueHead, width-2)
		lines = drawField(l.values.head(f.Title, f.ValueHead), f.Help, width, here)
	} else {
		lines = drawField(f.Title, f.Help, width, here)
	}
	cursor := 0
	if len(l.options) == 0 {
		empty := Muted.Render(indented("    ", cmp.Or(f.Empty, "None checked"), width))
		lines = append(lines, strings.Split(empty, "\n")...)
	}
	if len(l.options) > 0 || f.Add != nil {
		lines, cursor, _ = drawItems(lines, &searchFilter{}, false, l.rows(width-2), width, here)
	}
	lines = append(lines, drawUnder(f.message.role, f.message.text, width)...)
	if here {
		lines = append(lines, drawUnder(Error, f.refused, width)...)
	}
	return lines, cursor, 1
}

// ToggleField is a Fieldset's field that is a Rows: space and e act on the row
// at the cursor as in Rows, such as taking a toggle row's next value,
// editing a text row, or opening an open row's screen. Use it where the user
// can predict the values; a SelectField or a CheckField lists them. A row
// that takes enter in Rows takes it here too, and the field waits; on
// another row, enter takes the answer, as it completes Rows. While a row takes every key, such as
// a text row being edited, enter and esc go to the row. Rows that hold the
// same key are refused as in Rows.
type ToggleField struct {
	Title string
	Help  string
	Rows  []Row
	// Picked has one value per row in input order, set in place, as in
	// Rows.
	Picked []string
	// Filter lets / call the search filter.
	Filter bool
	// FilterShown keeps the search filter's box shown while it is off, and lets
	// / call it as Filter does.
	FilterShown bool

	c Rows
}

// Result returns the values in effect in input order, as Rows.Result does.
func (f *ToggleField) Result() []string { return f.c.Result() }

func (f *ToggleField) start() {
	f.c = Rows{Rows: f.Rows, Picked: f.Picked, Filter: f.Filter, FilterShown: f.FilterShown}
	f.c.start()
	f.Picked = f.c.Picked
}

func (f *ToggleField) stops() (int, int) { return f.c.tree().at(f.c.Cursor) }
func (f *ToggleField) home() int         { return 0 }
func (f *ToggleField) point(pos int)     { f.c.Cursor = f.c.tree().stops[pos] }
func (f *ToggleField) jump(dir int) bool { return f.c.tree().step(&f.c.Cursor, dir) }

func (f *ToggleField) blur()            { f.c.message = message{} }
func (f *ToggleField) resize(width int) { f.c.resize(width) }

// update passes a message to the rows. Enter on a row that does not take it
// takes the answer.
func (f *ToggleField) update(msg tea.Msg, form bool) (outcome, tea.Cmd) {
	m, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return kept, f.c.edit(msg)
	}
	out, cmd := f.c.press(m, edges{form: form}, func() int { return 1 })
	switch out {
	case completed, submitted, outBack:
		// The enter that takes the answer releases the filter, as in the
		// other fields.
		if f.c.filter.on() {
			f.c.filter.release()
			f.c.keepCursor()
		}
		return out, cmd
	case outOpen, outLink:
		return out, cmd
	}
	return kept, cmd
}

func (f *ToggleField) types() bool              { return false }
func (f *ToggleField) settle() bool             { return false }
func (f *ToggleField) editing() bool            { return f.c.entering() }
func (f *ToggleField) filterAt() *searchFilter  { return f.c.filterAt() }
func (f *ToggleField) opened() (Screen, func()) { return f.c.opened() }
func (f *ToggleField) linked() Page             { return f.c.linked() }

func (f *ToggleField) accepted() bool          { return f.c.accepted() }
func (f *ToggleField) held() string            { return f.c.held() }
func (f *ToggleField) tally(widest bool) tally { return f.c.tally(widest) }

func (f *ToggleField) reviewed(g *Group) []reviewPage {
	return []reviewPage{{&Group{Label: f.Title, parent: g}, &f.c}}
}

func (f *ToggleField) draw(width int, here bool) ([]string, int, int) {
	r := f.c.rows(width-2, here)
	lines, cursor, head := drawItems(drawField(f.Title, f.Help, width, here), &f.c.filter.searchFilter, f.FilterShown, r, width, here)
	// What a key row's typed entry holds so far.
	if field := f.c.chrome().field; field != "" {
		lines = append(lines, "  "+field)
	}
	return append(lines, drawUnder(f.c.message.role, f.c.message.text, width)...), cursor, head
}

package teakit

import (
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
// first item of the group or the field before or after, stopping at the
// ends. Enter does what the field does with it, and a field that takes the
// answer, by enter or a number, goes on to the first item of the next field,
// such as a SubmitField the tool places there, and the last completes the
// fieldset. Esc goes back to the field before, on the item its cursor was
// on, and from the first field out of the fieldset. / calls the search
// filter of a field that has one, which narrows its options or rows; the
// enter that takes the answer releases it, whether the field takes the
// answer or not, and esc releases it before going back. Use a fieldset as a
// ScreenStack's or a Form's Screen; after it closes, each field holds its
// answer.
type Fieldset struct {
	Title string
	// Body is the explanation under the title; nil for none.
	Body   func(width int) string
	Fields []FieldsetField
	// After draws separators at the end.
	After []string
	Hint  string
	// Across lays the fields side by side, each in a column that scrolls on
	// its own below its first row, with the SubmitFields below them, where
	// every column is at least 20 cells wide inside its Border; elsewhere the
	// fields stack. Groups, Before, and After show only while the fields stack.
	Across bool
	// Border frames the columns laid across; the zero value draws a line
	// between them.
	Border Border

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
	// point puts the cursor on item pos, and blur takes it away.
	point(pos int)
	blur()
	// group moves the cursor to the first item of the group before or after
	// it, and reports false when there is none.
	group(dir int) bool
	resize(width int)
	// update handles a message with the cursor in the field. completed
	// means the item at the cursor took the answer, or on enter that the
	// field has nothing to take; outOpen and outLink go out of the
	// fieldset, which then passes on what opened and linked return.
	update(msg tea.Msg) (outcome, tea.Cmd)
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
	// draw returns the field's rows, with the cursor in it when here, and
	// which of them the cursor is on.
	draw(width int, here bool) (rows []string, cursor int)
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
// the place it was on where that still shows, and otherwise at the top.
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
	f.land(false)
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
func (f *Fieldset) narrow([]query) (int, bool) { return 0, true }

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
		room := width
		for g := item.Group; g != nil; g = g.parent {
			if g.Label != "" {
				room -= len(groupIndent)
			}
		}
		item.Field.resize(max(room, 1))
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

// walk moves the cursor to the item before or after, as in a list: out at
// the ends where the edges allow, around them otherwise.
func (f *Fieldset) walk(key string, e edges) outcome {
	all := f.places()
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

// unit moves the cursor to the first item of the group before or after
// inside its field, then of the field before or after, stopping at the
// ends: left in the first field stops at its first item, so that it reaches
// the top item, where it leaves when the edges allow.
func (f *Fieldset) unit(key string, e edges) outcome {
	all := f.places()
	if out := listEdge(key, e, f.here(all), len(all)); out != kept {
		return out
	}
	dir := groupDirection(key)
	switch {
	case f.at < len(f.Fields) && f.Fields[f.at].Field.group(dir):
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

// jump goes to the first item of the field dir from the cursor, stopping at
// the ends.
func (f *Fieldset) jump(dir int) {
	units := f.fields()
	if len(units) == 0 {
		return
	}
	pos := max(slices.Index(units, f.at), 0)
	if to := units[min(max(pos+dir, 0), len(units)-1)]; to != f.at {
		f.goTo(place{to, 0})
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
		_, cmd := f.Fields[f.at].Field.update(msg)
		return kept, cmd
	}
	if !f.entering() {
		msg = letterKey(msg)
	}
	key := msg.String()
	switch key {
	case "esc":
		if at := f.filterAt(); at != nil && at.on() {
			return f.update(msg)
		}
		return f.back(), nil
	case "backspace":
		if !f.entering() {
			return paneEdge(key, e), nil
		}
	case "up", "down":
		return f.walk(key, e), nil
	case "left", "right":
		if !f.entering() {
			return f.unit(key, e), nil
		}
	}
	if f.at >= len(f.Fields) {
		return kept, nil
	}
	return f.update(msg)
}

// back goes to the field before, on the item its cursor was on, or out of
// the fieldset from the first.
func (f *Fieldset) back() outcome {
	units := f.fields()
	pos := slices.Index(units, f.at)
	if pos <= 0 {
		return outEsc
	}
	to := place{field: units[pos-1]}
	if to.field < len(f.Fields) {
		to.item, _ = f.Fields[to.field].Field.stops()
	}
	f.goTo(to)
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
	_, cmd := f.update(msg)
	f.settle()
	return cmd
}

// update passes a message to the field at the cursor. A field that takes
// the answer goes on to the next, and the last completes the fieldset.
func (f *Fieldset) update(msg tea.Msg) (outcome, tea.Cmd) {
	out, cmd := f.Fields[f.at].Field.update(msg)
	switch out {
	case outOpen, outLink, submitted:
		return out, cmd
	case completed:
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
			f.goTo(place{i, 0})
			return false
		}
	}
	return true
}

func (f *Fieldset) chrome() chrome {
	hint := f.Hint
	if at := f.filterAt(); at != nil && at.caret {
		hint = filterHint
	}
	return chrome{title: f.Title, body: f.Body, hint: hint}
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
		return f.Fields[i].Field.draw(width, i == f.at && focus)
	})
	return paneRows{r.items, r.window}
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

// drawField draws what is above a field's answer.
func drawField(title, help string, width int, here bool) []string {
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

// SubmitField is a Fieldset's field the tool places where it submits the
// Form that holds the fieldset: its enter and space submit from the last
// step, and from an earlier one go on to the next once that step passes its
// checks. Outside a Form it does nothing.
type SubmitField struct {
	Label string
}

func (s *SubmitField) start()                       {}
func (s *SubmitField) types() bool                  { return false }
func (s *SubmitField) stops() (at, n int)           { return 0, 1 }
func (s *SubmitField) point(int)                    {}
func (s *SubmitField) blur()                        {}
func (s *SubmitField) group(int) bool               { return false }
func (s *SubmitField) resize(int)                   {}
func (s *SubmitField) editing() bool                { return false }
func (s *SubmitField) filterAt() *searchFilter      { return nil }
func (s *SubmitField) accepted() bool               { return true }
func (s *SubmitField) held() string                 { return "" }
func (s *SubmitField) settle() bool                 { return false }
func (s *SubmitField) reviewed(*Group) []reviewPage { return nil }
func (s *SubmitField) tally(bool) tally             { return tally{} }
func (s *SubmitField) opened() (Screen, func())     { return nil, nil }
func (s *SubmitField) linked() Page                 { return nil }

func (s *SubmitField) update(msg tea.Msg) (outcome, tea.Cmd) {
	if k, ok := msg.(tea.KeyPressMsg); ok && (k.String() == "enter" || k.String() == "space") {
		return submitted, nil
	}
	return kept, nil
}

func (s *SubmitField) draw(_ int, here bool) ([]string, int) {
	if here {
		return []string{Focus.Render("❯ " + s.Label)}, 0
	}
	return []string{"  " + s.Label}, 0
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

func (f *InputField) types() bool                  { return true }
func (f *InputField) stops() (int, int)            { return 0, 1 }
func (f *InputField) blur()                        { f.text.Blur() }
func (f *InputField) group(int) bool               { return false }
func (f *InputField) editing() bool                { return false }
func (f *InputField) filterAt() *searchFilter      { return nil }
func (f *InputField) opened() (Screen, func())     { return nil, nil }
func (f *InputField) linked() Page                 { return nil }
func (f *InputField) reviewed(*Group) []reviewPage { return nil }
func (f *InputField) tally(bool) tally             { return tally{} }
func (f *InputField) settle() bool                 { return false }

func (f *InputField) resize(width int) {
	// The cursor takes one column past the text's end, before the unit.
	f.room = max(width-answerIndent-1-ansi.StringWidth(f.Unit), 1)
	f.fit()
}

// update takes the text on enter once it passes its check, and edits it on
// any other message.
func (f *InputField) update(msg tea.Msg) (outcome, tea.Cmd) {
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

func (f *InputField) draw(width int, here bool) ([]string, int) {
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
	return append(rows, drawUnder(Muted, f.note, width)...), cursor
}

// answer draws the text while the cursor is elsewhere.
func (f *InputField) answer() string {
	text := "  > " + ansi.Truncate(f.Value, f.room, "…")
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
	// Typed, when set, notes a last row that holds the filter's text while it
	// has any, for a value the options do not offer, and lets / call the
	// filter without Filter. Picking it sets Text.
	Typed string
	// Pick is the option picked, or -1 for none yet, which the fieldset does not
	// accept unless Text holds a typed value.
	Pick int
	// Text is the filter's text picked from the Typed row, while Pick is -1.
	Text string

	listState
	at      int // the option at the cursor, or the Typed row past them
	invalid string
}

// list returns the field as the list it is, whose keys it takes: a number
// or enter picks, and / calls its filter.
func (f *SelectField) list() list {
	return list{listState: &f.listState, options: f.Options, after: f.After, cursor: &f.at,
		typed: f.Typed, one: true, pick: &f.Pick, text: &f.Text, filters: f.Filter || f.Typed != ""}
}

func (f *SelectField) start() {
	f.invalid = ""
	if f.Pick >= 0 {
		f.Text = ""
	}
	f.list().start()
}

func (f *SelectField) stops() (int, int) {
	stops := f.list().tree().stops
	return max(slices.Index(stops, f.at), 0), len(stops)
}

func (f *SelectField) point(pos int) {
	f.at, f.digit = f.list().tree().stops[pos], ""
}

func (f *SelectField) group(dir int) bool {
	to, ok := f.list().tree().group(f.at, dir, 1)
	f.at, f.digit = to, ""
	return ok
}

func (f *SelectField) types() bool                  { return false }
func (f *SelectField) blur()                        { f.message = message{} }
func (f *SelectField) resize(int)                   {}
func (f *SelectField) reviewed(*Group) []reviewPage { return nil }
func (f *SelectField) tally(bool) tally             { return tally{} }
func (f *SelectField) editing() bool                { return f.filter.caret }
func (f *SelectField) filterAt() *searchFilter      { return f.list().filterAt() }
func (f *SelectField) opened() (Screen, func())     { return nil, nil }
func (f *SelectField) linked() Page                 { return nil }

// settle offers the options for what the other fields hold, and undoes a
// pick no longer offered.
func (f *SelectField) settle() bool {
	if f.Offers == nil {
		return false
	}
	f.offered = offers(f.Options, f.Offers)
	undone := f.Pick >= 0 && f.Pick < len(f.Options) && !f.offered[f.Pick]
	if undone {
		f.Pick = -1
	}
	f.list().keepCursor()
	return undone
}

// update picks the option at the cursor on enter, or the option a complete
// number names. Either releases the filter, picked or not; after the pick,
// which the Typed row needs the filter's text for.
func (f *SelectField) update(msg tea.Msg) (outcome, tea.Cmd) {
	m, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return kept, f.list().edit(msg)
	}
	r := f.list().press(m, edges{}, func() int { return 1 })
	if !r.entered {
		return kept, r.cmd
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
	switch {
	case i < 0 && f.Text == "" && f.pickable(), i >= 0 && i < len(f.Options) && f.Options[i].Excluded:
		f.invalid = "Choose one."
		return false
	}
	return true
}

// pickable reports whether an option offered can be picked.
func (f *SelectField) pickable() bool {
	for j, o := range f.Options {
		if !o.Excluded && !o.Unfocusable && o.ReadOnly == "" && (f.offered == nil || f.offered[j]) {
			return true
		}
	}
	return false
}

func (f *SelectField) draw(width int, here bool) ([]string, int) {
	lines := drawField(f.Title, f.Help, width, here)
	l := f.list()
	shown := l.shown()
	at := -1
	tree := optionsTree(shown, false)
	if here && !f.filter.caret && slices.Contains(tree.stops, f.at) {
		at = f.at
	}
	cursor := 0
	if here && f.filter.caret {
		cursor = len(lines)
	}
	for _, line := range f.filter.line(width - 2) {
		lines = append(lines, "  "+line)
	}
	v := listView{
		groupTree: tree, cursor: at, after: f.After,
		before: func(i int) []string { return shown[i].Before },
	}
	digits := len(strconv.Itoa(len(v.stops)))
	r := v.rows(width, func(i, rank, width int) ([]string, int) {
		marker := "    "
		switch {
		case i == at:
			marker = "  ❯ "
		case !here && l.picked(i):
			marker = "  > "
		}
		o := shown[i]
		number := spaces(digits + 2)
		if rank >= 0 {
			number = fmt.Sprintf("%*d. ", digits, rank+1)
		}
		drawn := indented(marker+number, o.annotated(o.Label, ""), width)
		if i != at && o.ReadOnly != "" {
			drawn = Muted.Render(drawn)
		} else if l.picked(i) {
			drawn = Chosen.Render(drawn)
		}
		return strings.Split(drawn, "\n"), 0
	})
	if at >= 0 {
		cursor = len(lines) + r.row
	}
	lines = append(lines, r.items...)
	// A typed pick shows below the options once its row is gone.
	if f.Pick < 0 && f.Text != "" && l.typedText() == "" {
		lines = append(lines, Chosen.Render(indented("    "+spaces(digits+2), f.Text, width))+"  "+Muted.Render(f.Typed))
	}
	if f.message.text != "" {
		return append(lines, drawUnder(Error, f.message.text, width)...), cursor
	}
	return append(lines, drawUnder(Error, f.invalid, width)...), cursor
}

// offers returns which options shows offers, the Excluded ones aside.
func offers(options []Option, shows func(i int) bool) []bool {
	offered := make([]bool, len(options))
	for i, o := range options {
		offered[i] = !o.Excluded && shows(i)
	}
	return offered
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

	listState
	cursor int
}

func (f *CheckField) list() list {
	return list{listState: &f.listState, options: f.Options, after: f.After, cursor: &f.cursor, filters: f.Filter,
		checks: &checkList{checked: f.Checked, origins: &f.Origins, order: &f.Order, lock: f.LockDependencies, accept: f.Accept}}
}

func (f *CheckField) start() {
	for len(f.Checked) < len(f.Options) {
		f.Checked = append(f.Checked, false)
	}
	f.list().start()
}

func (f *CheckField) stops() (int, int) {
	stops := f.list().tree().stops
	return max(slices.Index(stops, f.cursor), 0), len(stops)
}

func (f *CheckField) point(pos int) { f.cursor = f.list().tree().stops[pos] }

func (f *CheckField) group(dir int) bool {
	to, ok := f.list().tree().group(f.cursor, dir, 1)
	f.cursor = to
	return ok
}

func (f *CheckField) types() bool { return false }

// settle readies options added since the last call, unchecked, offers the
// options for what the other fields hold, and undoes the checks no longer
// offered.
func (f *CheckField) settle() bool {
	for len(f.Checked) < len(f.Options) {
		f.Checked = append(f.Checked, false)
	}
	for len(f.Origins) < len(f.Options) {
		f.Origins = append(f.Origins, CheckOrigin{})
	}
	if f.Offers == nil {
		return false
	}
	f.offered = offers(f.Options, f.Offers)
	undone := f.list().checks.withdraw(f.Options, f.offered)
	f.list().keepCursor()
	return undone
}

func (f *CheckField) filterAt() *searchFilter { return f.list().filterAt() }
func (f *CheckField) blur()                   { f.message = message{} }
func (f *CheckField) resize(int)              {}

// update completes on enter, as a MultiSelect does.
func (f *CheckField) update(msg tea.Msg) (outcome, tea.Cmd) {
	m, ok := msg.(tea.KeyPressMsg)
	switch {
	case !ok:
		return kept, f.list().edit(msg)
	case f.filter.caret:
		return kept, f.list().press(m, edges{}, func() int { return 1 }).cmd
	}
	switch m.String() {
	case "enter":
		f.list().release()
		return completed, nil
	case "x":
		m = tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}
	}
	return kept, f.list().press(m, edges{}, func() int { return 1 }).cmd
}

func (f *CheckField) accepted() bool               { return f.list().accepted() }
func (f *CheckField) held() string                 { return fmt.Sprint(f.Checked) }
func (f *CheckField) reviewed(*Group) []reviewPage { return nil }
func (f *CheckField) tally(widest bool) tally      { return checkTally(f.Options, f.Checked, widest) }
func (f *CheckField) editing() bool                { return f.filter.caret }
func (f *CheckField) opened() (Screen, func())     { return nil, nil }
func (f *CheckField) linked() Page                 { return nil }

func (f *CheckField) draw(width int, here bool) ([]string, int) {
	lines := drawField(f.Title, f.Help, width, here)
	r := f.list().optionList(here).rows(width - 2)
	cursor := 0
	if here && f.filter.caret {
		cursor = len(lines)
	}
	for _, line := range f.filter.line(width - 2) {
		lines = append(lines, "  "+line)
	}
	if here && !f.filter.caret {
		cursor = len(lines) + r.row
	}
	for _, line := range r.items {
		lines = append(lines, "  "+line)
	}
	return append(lines, drawUnder(f.message.role, f.message.text, width)...), cursor
}

// OrderField is a Fieldset's field that holds the options checked in Pool, in
// its Order, which it rearranges: shift+up and shift+down move the option at
// the cursor, stopping at the ends, and d or delete unchecks it in Pool.
// Enter takes the order.
type OrderField struct {
	Title string
	Help  string
	Pool  *CheckField
	// Heads head positions of the order: each is drawn over the position of
	// its index, and the last over every position from its own on, such as
	// "Primary" and "Fallback". They keep their positions as the options
	// move, and the numbers run on across them.
	Heads []string

	cursor  int // in Pool.Order
	message message
}

func (f *OrderField) start()                       { f.message = message{} }
func (f *OrderField) types() bool                  { return false }
func (f *OrderField) stops() (int, int)            { return f.cursor, len(f.Pool.Order) }
func (f *OrderField) point(pos int)                { f.cursor = pos }
func (f *OrderField) blur()                        { f.message = message{} }
func (f *OrderField) group(int) bool               { return false }
func (f *OrderField) resize(int)                   {}
func (f *OrderField) editing() bool                { return false }
func (f *OrderField) filterAt() *searchFilter      { return nil }
func (f *OrderField) accepted() bool               { return true }
func (f *OrderField) held() string                 { return fmt.Sprint(f.Pool.Order) }
func (f *OrderField) reviewed(*Group) []reviewPage { return nil }
func (f *OrderField) tally(bool) tally             { return tally{} }
func (f *OrderField) opened() (Screen, func())     { return nil, nil }
func (f *OrderField) linked() Page                 { return nil }

// settle keeps the cursor on an option the pool still holds.
func (f *OrderField) settle() bool {
	f.cursor = max(min(f.cursor, len(f.Pool.Order)-1), 0)
	return false
}

// update moves or unchecks the option at the cursor, or takes the order on
// enter.
func (f *OrderField) update(msg tea.Msg) (outcome, tea.Cmd) {
	m, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return kept, nil
	}
	f.message = message{}
	order, k := f.Pool.Order, f.cursor
	switch key := m.String(); key {
	case "enter":
		return completed, nil
	case "shift+up", "shift+down":
		to := k - 1
		if key == "shift+down" {
			to = k + 1
		}
		if to >= 0 && to < len(order) {
			order[k], order[to] = order[to], order[k]
			f.cursor = to
		}
	case "d", "delete":
		if k < len(order) {
			pool := f.Pool.list()
			pool.changeChecks("space", order[k])
			f.message, pool.message = pool.message, message{}
		}
	}
	return kept, nil
}

func (f *OrderField) draw(width int, here bool) ([]string, int) {
	lines := drawField(f.Title, f.Help, width, here)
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
	if len(options) == 0 {
		lines = append(lines, Muted.Render("    None checked"))
		return append(lines, drawUnder(f.message.role, f.message.text, width)...), 0
	}
	r := optionList{options: options, cursor: f.cursor, blurred: !here}.rows(width - 2)
	cursor := 0
	if here {
		cursor = len(lines) + r.row
	}
	for _, line := range r.items {
		lines = append(lines, "  "+line)
	}
	return append(lines, drawUnder(f.message.role, f.message.text, width)...), cursor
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

	c Rows
}

// Result returns the values in effect in input order, as Rows.Result does.
func (f *ToggleField) Result() []string { return f.c.Result() }

func (f *ToggleField) start() {
	f.c = Rows{Rows: f.Rows, Picked: f.Picked, Filter: f.Filter}
	f.c.start()
	f.Picked = f.c.Picked
}

func (f *ToggleField) stops() (int, int) {
	stops := f.c.tree().stops
	return max(slices.Index(stops, f.c.Cursor), 0), len(stops)
}

func (f *ToggleField) point(pos int) { f.c.Cursor = f.c.tree().stops[pos] }

func (f *ToggleField) group(dir int) bool {
	to, ok := f.c.tree().group(f.c.Cursor, dir, 1)
	f.c.Cursor = to
	return ok
}

func (f *ToggleField) types() bool      { return false }
func (f *ToggleField) settle() bool     { return false }
func (f *ToggleField) blur()            { f.c.message = message{} }
func (f *ToggleField) resize(width int) { f.c.resize(width) }

// update passes a message to the rows. Enter on a row that does not take it
// takes the answer.
func (f *ToggleField) update(msg tea.Msg) (outcome, tea.Cmd) {
	m, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return kept, f.c.edit(msg)
	}
	out, cmd := f.c.press(m, edges{}, func() int { return 1 })
	switch out {
	case completed:
		// The enter that takes the answer releases the filter, as in the
		// other fields.
		if f.c.filter.on() {
			f.c.filter.release()
			f.c.keepCursor()
		}
		return completed, cmd
	case outOpen, outLink:
		return out, cmd
	}
	return kept, cmd
}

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

func (f *ToggleField) draw(width int, here bool) ([]string, int) {
	lines := drawField(f.Title, f.Help, width, here)
	r := f.c.rows(width-2, here)
	cursor := 0
	if here && f.c.filter.caret {
		cursor = len(lines)
	}
	for _, line := range f.c.filter.line(width - 2) {
		lines = append(lines, "  "+line)
	}
	if here && !f.c.filter.caret {
		cursor = len(lines) + r.row
	}
	for _, line := range r.items {
		lines = append(lines, "  "+line)
	}
	// What a key row's typed entry holds so far.
	if field := f.c.chrome().field; field != "" {
		lines = append(lines, "  "+field)
	}
	return append(lines, drawUnder(f.c.message.role, f.c.message.text, width)...), cursor
}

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

// Form is a screen of fields above a Submit row. The cursor is on one item
// of one field: up and down move item by item through every field as
// through one list, left and right go to the first item of the group or the
// field before or after, stopping at the ends, and tab and shift+tab to the
// field before or after. Enter takes the item at the cursor where the field
// takes one, picking an option or checking text, and once it is taken goes
// on to the first item of the next field, and from the last to the Submit
// row; on the Submit row it checks every answer again and submits. Esc goes
// back to the field before, on the item its cursor was on, and from the
// first field out of the form. / calls the search filter of a field that
// lists options or rows, which narrows them; enter in the field releases
// it, whether the field takes the answer or not, and esc releases it before
// going back. A form of one
// field has no Submit row, and enter answers there as the same control does
// alone. Use a form as a Step's Screen; after the step, each field holds its
// answer.
type Form struct {
	Title string
	// Body is the explanation under the title; nil for none.
	Body   func(width int) string
	Fields []FormField
	// After draws separators at the end, after Submit if present.
	After []string
	Hint  string

	at          int      // the field at the cursor, or len(Fields) for the Submit row
	shown       bool     // the form was shown before
	answers     []string // each field's answer when the form was shown
	outerSubmit bool     // a container's Submit item submits it, in place of the Submit row
}

// FormField places a field in a form. Before draws separators before the
// field and any headers it introduces; an empty string draws a line.
type FormField struct {
	Field  Field
	Group  *Group
	Before []string
	// Shows reports whether the field is shown, and may read what the other
	// fields hold, such as the Pick of a SelectField. A field it hides is
	// skipped and left unchecked. Nil shows the field.
	Shows func() bool
}

// Field is a field of a Form: an InputField, a SelectField, a CheckField,
// or a ToggleField. A form reaches its fields only through these methods.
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
	// update handles a message with the cursor in the field. alone reports
	// that no Submit row is in view, so that enter answers as the same
	// control does alone. answered means the item at the cursor took the
	// answer, or on enter, where no Submit row is in view, that the field
	// has nothing to take; outOpen and outLink go out of the form, which
	// then passes on what opened and linked return.
	update(msg tea.Msg, alone bool) (outcome, tea.Cmd)
	// editing reports that the field takes every key, as a text row being
	// edited or a filter being typed in does; the form then passes it every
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
	// reviewed, tally, opened, and linked are as a Page's.
	reviewed(g *Group) []reviewPage
	tally(widest bool) tally
	opened() (Screen, func())
	linked() Page
}

// single reports that the form is one field.
func (f *Form) single() bool { return len(f.Fields) == 1 }

// alone reports that no Submit row is in view, so that enter answers from
// the field.
func (f *Form) alone() bool { return f.single() && !f.outerSubmit }

func (f *Form) entering() bool {
	return f.at < len(f.Fields) && (f.Fields[f.at].Field.types() || f.Fields[f.at].Field.editing())
}

func (f *Form) land(last bool) {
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

func (f *Form) loses() bool {
	for i, item := range f.Fields {
		if item.Field.held() != f.answers[i] {
			return true
		}
	}
	return false
}

// start readies the form for a showing: shown again, the cursor starts on
// the place it was on where that still shows, and otherwise at the top.
func (f *Form) start() {
	last, again := place{field: f.at}, f.shown && f.at <= len(f.Fields)
	if again && f.at < len(f.Fields) {
		last.item, _ = f.Fields[f.at].Field.stops()
	}
	f.answers, f.outerSubmit, f.shown = nil, false, true
	for _, item := range f.Fields {
		item.Field.start()
		item.Field.blur()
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

func (f *Form) hold(held bool) { f.outerSubmit = held }
func (f *Form) accepted() bool { return f.submit() }
func (f *Form) linked() Page {
	if f.at < len(f.Fields) {
		return f.Fields[f.at].Field.linked()
	}
	return nil
}

func (f *Form) opened() (Screen, func()) {
	if f.at < len(f.Fields) {
		return f.Fields[f.at].Field.opened()
	}
	return nil, nil
}
func (f *Form) narrow([]query) (int, bool) { return 0, true }

// filterAt returns the filter of the field at the cursor; nil on the Submit
// row.
func (f *Form) filterAt() *searchFilter {
	if f.at < len(f.Fields) {
		return f.Fields[f.at].Field.filterAt()
	}
	return nil
}

func (f *Form) reviewed(g *Group) []reviewPage {
	var pages []reviewPage
	for _, item := range f.Fields {
		pages = append(pages, item.Field.reviewed(g)...)
	}
	return pages
}

func (f *Form) tally(widest bool) tally {
	var t tally
	for _, item := range f.Fields {
		t.add(item.Field.tally(widest))
	}
	return t
}

func (f *Form) held() string {
	var parts []string
	for _, item := range f.Fields {
		parts = append(parts, item.Field.held())
	}
	return strings.Join(parts, "\x1f")
}

func (f *Form) resize(width int) {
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

func (f *Form) shows(i int) bool {
	return f.Fields[i].Shows == nil || f.Fields[i].Shows()
}

func (f *Form) tree() groupTree {
	t := buildTree(len(f.Fields), func(i int) *Group { return f.Fields[i].Group }, f.shows)
	if !f.single() && !f.outerSubmit {
		t.addLast()
	}
	return t
}

// place is an item of a field, or the Submit row at field len(Fields).
type place struct{ field, item int }

// places lists the items of the fields shown in display order, then the
// Submit row. A field without items has none.
func (f *Form) places() []place {
	var all []place
	for _, i := range f.tree().order {
		n := 1
		if i < len(f.Fields) {
			_, n = f.Fields[i].Field.stops()
		}
		for k := range n {
			all = append(all, place{i, k})
		}
	}
	return all
}

// here returns the position of the cursor in all, or -1 when it is on none.
func (f *Form) here(all []place) int {
	item := 0
	if f.at < len(f.Fields) {
		item, _ = f.Fields[f.at].Field.stops()
	}
	return slices.Index(all, place{f.at, item})
}

// goTo moves the cursor to s, taking it away from the field it leaves.
func (f *Form) goTo(s place) {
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

// step moves the cursor to the item before or after, as in a list: out at
// the ends where the edges allow, around them otherwise.
func (f *Form) step(key string, e edges) outcome {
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
func (f *Form) unit(key string, e edges) outcome {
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

// fields lists the fields that have items, and the Submit row, in display
// order.
func (f *Form) fields() []int {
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
func (f *Form) jump(dir int) {
	units := f.fields()
	if len(units) == 0 {
		return
	}
	pos := max(slices.Index(units, f.at), 0)
	if to := units[min(max(pos+dir, 0), len(units)-1)]; to != f.at {
		f.goTo(place{to, 0})
	}
}

func (f *Form) press(msg tea.KeyPressMsg, e edges, _ func() int) (outcome, tea.Cmd) {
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
			return f.update(msg)
		}
		return f.back(), nil
	case "backspace":
		if !f.entering() {
			return paneEdge(key, e), nil
		}
	case "up", "down":
		return f.step(key, e), nil
	case "left", "right":
		if !f.entering() {
			return f.unit(key, e), nil
		}
	case "tab", "shift+tab":
		if !f.single() {
			dir := 1
			if key == "shift+tab" {
				dir = -1
			}
			f.jump(dir)
		}
		return kept, nil
	}
	if f.at == len(f.Fields) {
		if key == "enter" && f.submit() {
			return answered, nil
		}
		return kept, nil
	}
	if key == "enter" && !f.alone() {
		out, cmd := f.Fields[f.at].Field.update(msg, false)
		f.release()
		if out == answered {
			f.jump(1)
		}
		return kept, cmd
	}
	out, cmd := f.update(msg)
	if key == "enter" {
		f.release()
	}
	return out, cmd
}

// back goes to the field before, on the item its cursor was on, or out of
// the form from the first.
func (f *Form) back() outcome {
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

func (f *Form) edit(msg tea.Msg) tea.Cmd {
	if f.at == len(f.Fields) {
		return nil
	}
	_, cmd := f.update(msg)
	return cmd
}

// release releases the filter of the field at the cursor, as enter there
// completes the field's selection.
func (f *Form) release() {
	if at := f.filterAt(); at != nil {
		at.release()
	}
}

// update passes a message to the field at the cursor, and answers when the
// field takes the answer with no Submit row in view.
func (f *Form) update(msg tea.Msg) (outcome, tea.Cmd) {
	out, cmd := f.Fields[f.at].Field.update(msg, f.alone())
	switch {
	case out == outOpen || out == outLink:
		return out, cmd
	case out == answered && f.alone():
		return answered, cmd
	}
	return kept, cmd
}

// submit checks every answer again, since one can be rejected for what
// another field holds, and moves to the first rejected one as displayed.
func (f *Form) submit() bool {
	for _, i := range f.tree().order {
		if i < len(f.Fields) && !f.Fields[i].Field.accepted() {
			f.goTo(place{i, 0})
			return false
		}
	}
	return true
}

func (f *Form) chrome() chrome {
	hint := f.Hint
	if at := f.filterAt(); at != nil && at.caret {
		hint = filterHint
	}
	return chrome{title: f.Title, body: f.Body, hint: hint}
}

func (f *Form) items(width int, focus bool) paneRows {
	v := listView{
		groupTree: f.tree(), cursor: f.at, after: f.After, gaps: true,
		before: func(i int) []string {
			if i < len(f.Fields) {
				return f.Fields[i].Before
			}
			return nil
		},
	}
	r := v.rows(width, func(i, _, width int) ([]string, int) {
		if i == len(f.Fields) {
			if f.at == i && focus {
				return []string{Focus.Render("❯ Submit")}, 0
			}
			return []string{"  Submit"}, 0
		}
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

// InputField is a Form's field for typing text.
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
			return answered, nil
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

// SelectField is a Form's field that takes one of its numbered options.
// Pick is the index in Options, even when groups change their display
// order.
type SelectField struct {
	Title   string
	Help    string
	Options []Option
	// After draws separators after the last option.
	After []string
	// Pick is the option picked, or -1 for none yet, which the form does
	// not submit.
	Pick int

	listState
	at      int // the option at the cursor
	invalid string
	refusal string
}

// list returns the field as the list it is, whose keys it takes: a number
// or enter picks, and / calls its filter.
func (f *SelectField) list() list {
	return list{listState: &f.listState, options: f.Options, after: f.After, cursor: &f.at, one: true}
}

func (f *SelectField) start() {
	f.invalid, f.refusal = "", ""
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
func (f *SelectField) blur()                        { f.refusal = "" }
func (f *SelectField) resize(int)                   {}
func (f *SelectField) reviewed(*Group) []reviewPage { return nil }
func (f *SelectField) tally(bool) tally             { return tally{} }
func (f *SelectField) editing() bool                { return f.filter.caret }
func (f *SelectField) filterAt() *searchFilter      { return &f.filter }
func (f *SelectField) opened() (Screen, func())     { return nil, nil }
func (f *SelectField) linked() Page                 { return nil }

// update picks the option at the cursor on enter, or the option a complete
// number names. Either releases the filter, picked or not.
func (f *SelectField) update(msg tea.Msg, _ bool) (outcome, tea.Cmd) {
	m, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return kept, f.list().edit(msg)
	}
	f.refusal = ""
	r := f.list().press(m, edges{}, func() int { return 1 })
	if r.entered {
		f.filter.release()
	}
	if r.entered && f.pick() {
		return answered, r.cmd
	}
	return kept, r.cmd
}

// pick takes the option at the cursor unless it is refused.
func (f *SelectField) pick() bool {
	if i := f.at; i >= 0 && i < len(f.Options) {
		o := f.Options[i]
		if o.Excluded || o.Unfocusable {
			f.refusal = "Choose one."
			return false
		}
		if o.ReadOnly != "" && i != f.Pick {
			f.refusal = o.ReadOnly
			return false
		}
	}
	f.Pick, f.invalid, f.refusal = f.at, "", ""
	return true
}

func (f *SelectField) held() string { return strconv.Itoa(f.Pick) }

func (f *SelectField) accepted() bool {
	if i := f.Pick; i < 0 || i < len(f.Options) && f.Options[i].Excluded {
		f.invalid = "Choose one."
		return false
	}
	return true
}

func (f *SelectField) draw(width int, here bool) ([]string, int) {
	lines := drawField(f.Title, f.Help, width, here)
	at := -1
	tree := f.list().tree()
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
		before: func(i int) []string { return f.Options[i].Before },
	}
	digits := len(strconv.Itoa(len(v.stops)))
	r := v.rows(width, func(i, rank, width int) ([]string, int) {
		marker := "    "
		switch {
		case i == at:
			marker = "  ❯ "
		case !here && i == f.Pick:
			marker = "  > "
		}
		o := f.Options[i]
		number := spaces(digits + 2)
		if rank >= 0 {
			number = fmt.Sprintf("%*d. ", digits, rank+1)
		}
		drawn := indented(marker+number, o.annotated(o.Label, ""), width)
		if i != at && o.ReadOnly != "" {
			drawn = Muted.Render(drawn)
		} else if i == f.Pick {
			drawn = Chosen.Render(drawn)
		}
		return strings.Split(drawn, "\n"), 0
	})
	if at >= 0 && at < len(f.Options) && !f.Options[at].Excluded {
		cursor = len(lines) + r.row
	}
	lines = append(lines, r.items...)
	if f.refusal != "" {
		return append(lines, drawUnder(Error, f.refusal, width)...), cursor
	}
	return append(lines, drawUnder(Error, f.invalid, width)...), cursor
}

// CheckField is a Form's field that checks any number of its numbered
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
	// missing one is unchecked.
	Checked []bool
	// Origins and LockDependencies are as in MultiSelect.
	Origins          []CheckOrigin
	LockDependencies bool
	// Accept, when set, checks the answer on submission. Its error is shown
	// under the options until the next key.
	Accept func(checked []bool) error

	listState
	cursor int
}

func (f *CheckField) list() list {
	return list{listState: &f.listState, options: f.Options, after: f.After, cursor: &f.cursor,
		checks: &checkList{checked: f.Checked, origins: &f.Origins, lock: f.LockDependencies, accept: f.Accept}}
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

func (f *CheckField) filterAt() *searchFilter { return &f.filter }
func (f *CheckField) blur()                   { f.message = message{} }
func (f *CheckField) resize(int)              {}

// update answers on enter, once the checks pass when alone, as a
// MultiSelect does; elsewhere enter takes nothing.
func (f *CheckField) update(msg tea.Msg, alone bool) (outcome, tea.Cmd) {
	m, ok := msg.(tea.KeyPressMsg)
	switch {
	case !ok:
		return kept, f.list().edit(msg)
	case f.filter.caret:
		return kept, f.list().press(m, edges{}, func() int { return 1 }).cmd
	}
	switch m.String() {
	case "enter":
		if alone && !f.accepted() {
			return kept, nil
		}
		return answered, nil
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

// ToggleField is a Form's field that is a Rows: space and e act on the row
// at the cursor as in Rows, such as taking a toggle row's next value,
// editing a text row, or opening an open row's screen. Use it where the user
// can predict the values; a SelectField or a CheckField lists them. Enter
// answers when the field is alone, as Rows does, and elsewhere takes
// nothing; while a row takes every key, such as a text row being edited,
// enter and esc go to the row. Rows that hold the same key are refused as in
// Rows.
type ToggleField struct {
	Title string
	Help  string
	Rows  []Row
	// Picked has one value per row in input order, set in place, as in
	// Rows.
	Picked []string

	c Rows
}

// Result returns the values in effect in input order, as Rows.Result does.
func (f *ToggleField) Result() []string { return f.c.Result() }

func (f *ToggleField) start() {
	f.c = Rows{Rows: f.Rows, Picked: f.Picked}
	f.c.start()
	f.c.hold(true)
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
func (f *ToggleField) blur()            { f.c.message = message{} }
func (f *ToggleField) resize(width int) { f.c.resize(width) }

// update passes a message to the rows. Enter answers once the rows pass
// their checks when alone, as Rows does, and elsewhere takes nothing.
func (f *ToggleField) update(msg tea.Msg, alone bool) (outcome, tea.Cmd) {
	m, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return kept, f.c.edit(msg)
	}
	if m.String() == "enter" && !f.c.entering() {
		if alone && !f.c.accepted() {
			return kept, nil
		}
		return answered, nil
	}
	out, cmd := f.c.press(m, edges{}, func() int { return 1 })
	if out == outOpen || out == outLink {
		return out, cmd
	}
	return kept, cmd
}

func (f *ToggleField) editing() bool            { return f.c.entering() }
func (f *ToggleField) filterAt() *searchFilter  { return &f.c.filter }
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

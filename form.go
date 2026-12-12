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

// Form is a screen of fields above a Submit row. A field is opened to answer
// it and locked once its answer is accepted, and enter then opens the next;
// submitting checks every answer again. PgUp and PgDn go to the field before
// or after, at its first item, stopping at the ends. A form of one field
// keeps it open and has no Submit row. Use a form as a Step's Screen; after
// the step, each field holds its answer.
type Form struct {
	Title string
	// Body is the explanation under the title; nil for none.
	Body   func(width int) string
	Fields []FormField
	// After draws separators at the end, after Submit if present.
	After []string
	Hint  string
	// OpenHint replaces Hint while a field is open.
	OpenHint string

	at          int // the field at the cursor, or len(Fields) for the Submit row
	open        bool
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
	// fields hold, such as the Pick of a SelectField, which is set when it
	// is locked. A field it hides is skipped and left unchecked. Nil shows
	// the field.
	Shows func() bool
}

// Field is a field of a Form: an InputField, a SelectField, a CheckField,
// or a ToggleField. A form reaches its fields only through these methods.
type Field interface {
	// start readies the field for a new showing.
	start()
	// opens reports whether msg opens the field, which then handles it.
	opens(msg tea.Msg) bool
	// types reports that printable keys go into the field's text, shut or
	// open; elsewhere letters act as keys.
	types() bool
	// open gives the field the keys, and shut takes them away.
	open()
	shut()
	// openFirst opens the field as PgUp and PgDn reach it: a select field
	// where open puts it, another at its first item. It reports false for a
	// field without items, which stays shut.
	openFirst() bool
	resize(width int)
	// update handles a message while the field is open. answered locks the
	// answer; outOpen and outLink go out of the form, which then passes on
	// what opened and linked return.
	update(msg tea.Msg) (outcome, tea.Cmd)
	// editing reports that a row of the field takes every key, as a text
	// row being edited does; the form then passes it every message.
	editing() bool
	// lock takes the answer unless it is rejected.
	lock() bool
	// undo puts back the answer the field had when it was opened.
	undo()
	// accepted checks the answer and keeps why it was rejected.
	accepted() bool
	// held returns the answer as it stands, to tell whether it changed.
	held() string
	// draw returns the field's rows and which of them the cursor is on.
	draw(width int, state fieldState) (rows []string, cursor int)
	// reviewed, tally, opened, and linked are as a Page's.
	reviewed(g *Group) []reviewPage
	tally(widest bool) tally
	opened() (Screen, func())
	linked() Page
}

type fieldState int

const (
	fieldAway fieldState = iota // the cursor is elsewhere
	fieldHere                   // the cursor is on the field
	fieldOpen                   // the cursor is inside it
)

// single reports that the form is one field, which stays open.
func (f *Form) single() bool { return len(f.Fields) == 1 }

// editing reports whether esc undoes the open field's change.
func (f *Form) editing() bool { return f.open && !f.single() }

func (f *Form) entering() bool {
	return f.at < len(f.Fields) && (f.Fields[f.at].Field.types() || f.rowEditing())
}

// rowEditing reports that a row of the open field takes every key.
func (f *Form) rowEditing() bool {
	return f.open && f.Fields[f.at].Field.editing()
}

func (f *Form) land(last bool) {
	if !f.single() {
		f.move(f.tree().end(last, f.at))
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

func (f *Form) start() {
	f.open, f.answers, f.outerSubmit = false, nil, false
	f.at = f.tree().order[0]
	for _, item := range f.Fields {
		item.Field.start()
		f.answers = append(f.answers, item.Field.held())
	}
	shareKeys(f.reviewed(nil))
	if f.single() {
		f.enter()
	}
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

func (f *Form) enter() {
	f.open = true
	f.Fields[f.at].Field.open()
}

// move shuts an open field and moves the cursor to the field or row at to.
func (f *Form) move(to int) {
	if f.open {
		f.open = false
		f.Fields[f.at].Field.shut()
	}
	f.at = to
}

func (f *Form) tree() groupTree {
	t := buildTree(len(f.Fields), func(i int) *Group { return f.Fields[i].Group }, f.shows)
	if !f.single() && !f.outerSubmit {
		t.addLast()
	}
	return t
}

func (f *Form) moveBy(delta int) {
	order := f.tree().order
	pos := slices.Index(order, f.at)
	f.move(order[min(max(pos+delta, 0), len(order)-1)])
}

// jump goes to the field dir from the cursor, without locking the one it
// leaves, and opens it at its first item; the Submit row past the last.
func (f *Form) jump(dir int) {
	order := f.tree().order
	pos := slices.Index(order, f.at)
	to := order[min(max(pos+dir, 0), len(order)-1)]
	if to == f.at {
		return
	}
	f.move(to)
	if f.at < len(f.Fields) && f.Fields[f.at].Field.openFirst() {
		f.open = true
	}
}

// atFirst reports whether the cursor is on the first row shown, or none
// shows.
func (f *Form) atFirst() bool {
	order := f.tree().order
	return len(order) == 0 || f.at == order[0]
}

func (f *Form) press(msg tea.KeyPressMsg, e edges, room func() int) (outcome, tea.Cmd) {
	if f.rowEditing() {
		_, cmd := f.Fields[f.at].Field.update(msg)
		return kept, cmd
	}
	if !f.entering() {
		msg = letterKey(msg)
	}
	key := msg.String()
	switch {
	case key == "backspace" && e.level && !f.open:
		return outEsc, nil
	case key == "esc":
		if !f.editing() {
			return outEsc, nil
		}
	case key == "up" && e.up && !f.open && f.atFirst():
		return outUp, nil
	case (key == "left" || key == "right") && !f.open:
		if out := paneEdge(key, e); out != kept {
			return out, nil
		}
		return kept, nil
	case key == "pgup" || key == "pgdown":
		f.jump(groupDirection(key))
		return kept, nil
	}
	return f.update(msg)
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
	_, cmd := f.update(msg)
	return cmd
}

// update handles a message, and returns answered once the form is
// submitted, or what an open field passes out.
func (f *Form) update(msg tea.Msg) (outcome, tea.Cmd) {
	key := ""
	if m, ok := msg.(tea.KeyPressMsg); ok {
		key = m.String()
	}
	if f.open {
		return f.updateOpen(key, msg)
	}
	if len(f.tree().order) == 0 {
		return kept, nil
	}
	switch key {
	case "up", "shift+tab":
		f.moveBy(-1)
	case "down", "tab":
		f.moveBy(1)
	case "enter":
		if f.at == len(f.Fields) {
			if f.submit() {
				return answered, nil
			}
			return kept, nil
		}
		f.enter()
	default:
		if f.at < len(f.Fields) && f.Fields[f.at].Field.opens(msg) {
			f.enter()
			// Space only opens a field, at its first item.
			if key == "space" {
				return kept, nil
			}
			return f.updateOpen(key, msg)
		}
	}
	return kept, nil
}

func (f *Form) updateOpen(key string, msg tea.Msg) (outcome, tea.Cmd) {
	field := f.Fields[f.at].Field
	locks := key == "enter" || key == "tab"
	var cmd tea.Cmd
	switch {
	case f.single() && (key == "tab" || key == "shift+tab"):
		return kept, nil
	case key == "shift+tab":
		f.moveBy(-1)
	case key == "esc":
		field.undo()
		f.move(f.at)
	case !locks:
		var out outcome
		out, cmd = field.update(msg)
		if out == outOpen || out == outLink {
			return out, cmd
		}
		locks = out == answered
	}
	if locks && field.lock() {
		if f.single() {
			if f.outerSubmit {
				return kept, cmd
			}
			return answered, cmd
		}
		last := f.at
		f.moveBy(1)
		if f.at != last && f.at < len(f.Fields) {
			f.enter()
		}
	}
	return kept, cmd
}

// submit checks every answer again, since one can be rejected for what
// another field holds, and moves to the first rejected one as displayed.
func (f *Form) submit() bool {
	for _, i := range f.tree().order {
		if i < len(f.Fields) && !f.Fields[i].Field.accepted() {
			f.move(i)
			if f.single() {
				f.enter()
			}
			return false
		}
	}
	return true
}

func (f *Form) chrome() chrome {
	hint := f.Hint
	if f.open && f.OpenHint != "" {
		hint = f.OpenHint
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
		state := fieldAway
		switch {
		case i == f.at && focus && f.open:
			state = fieldOpen
		case i == f.at && focus:
			state = fieldHere
		}
		return f.Fields[i].Field.draw(width, state)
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
func drawField(title, help string, width int, state fieldState) []string {
	marker, role := "  ", Subhead
	if state != fieldAway {
		role = Header
	}
	if state == fieldHere {
		marker = "❯ "
	}
	rows := strings.Split(role.Render(indented(marker, title, width)), "\n")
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

	note   string // what Note gave for Value
	before string // Value when the field was opened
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

func (f *InputField) opens(msg tea.Msg) bool {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		return msg.Key().Text != ""
	case tea.PasteMsg:
		return true
	}
	return false
}

func (f *InputField) open() {
	f.before = f.Value
	f.text.CursorEnd()
	f.text.Focus()
}

func (f *InputField) types() bool                  { return true }
func (f *InputField) shut()                        { f.text.Blur() }
func (f *InputField) openFirst() bool              { return false }
func (f *InputField) editing() bool                { return false }
func (f *InputField) opened() (Screen, func())     { return nil, nil }
func (f *InputField) linked() Page                 { return nil }
func (f *InputField) reviewed(*Group) []reviewPage { return nil }
func (f *InputField) tally(bool) tally             { return tally{} }

func (f *InputField) undo() {
	f.Value = f.before
	f.start()
}

func (f *InputField) resize(width int) {
	// The cursor takes one column past the text's end, before the unit.
	f.room = max(width-answerIndent-1-ansi.StringWidth(f.Unit), 1)
	f.fit()
}

func (f *InputField) update(msg tea.Msg) (outcome, tea.Cmd) {
	before := f.Value
	cmd := f.edit(msg)
	if f.Value != before {
		f.remark()
	}
	return kept, cmd
}

func (f *InputField) lock() bool { return f.check() }

func (f *InputField) accepted() bool { return f.check() }

func (f *InputField) held() string { return f.Value }

func (f *InputField) draw(width int, state fieldState) ([]string, int) {
	rows := drawField(f.Title, "", width, state)
	cursor := 0
	switch {
	case state == fieldOpen:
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

// answer draws the text of a shut field.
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
	// Pick is the option locked, or -1 for none yet, which the form does
	// not submit.
	Pick int

	at      int    // the option at the cursor while the field is open
	digit   string // the first digit of a two-digit option number
	invalid string
	refusal string
}

func (f *SelectField) start() { f.invalid, f.refusal = "", "" }
func (f *SelectField) open() {
	f.at, f.digit = max(f.Pick, 0), ""
	tree := optionsTree(f.Options, false)
	if f.Pick < 0 && len(tree.stops) > 0 {
		f.at = tree.stops[0]
	}
	f.at = tree.visibleFocus(f.at)
}
func (f *SelectField) types() bool                  { return false }
func (f *SelectField) shut()                        { f.refusal = "" }
func (f *SelectField) undo()                        {}
func (f *SelectField) resize(int)                   {}
func (f *SelectField) reviewed(*Group) []reviewPage { return nil }
func (f *SelectField) tally(bool) tally             { return tally{} }
func (f *SelectField) editing() bool                { return false }
func (f *SelectField) opened() (Screen, func())     { return nil, nil }
func (f *SelectField) linked() Page                 { return nil }

func (f *SelectField) openFirst() bool {
	if len(optionsTree(f.Options, false).stops) == 0 {
		return false
	}
	f.open()
	return true
}

func (f *SelectField) opens(msg tea.Msg) bool {
	m, ok := msg.(tea.KeyPressMsg)
	return ok && len(m.String()) == 1 && m.String() >= "1" && m.String() <= "9"
}

func (f *SelectField) update(msg tea.Msg) (outcome, tea.Cmd) {
	m, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return kept, nil
	}
	f.refusal = ""
	if optionsTree(f.Options, false).pick(m.String(), &f.at, &f.digit) {
		return answered, nil
	}
	return kept, nil
}

func (f *SelectField) lock() bool {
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

func (f *SelectField) draw(width int, state fieldState) ([]string, int) {
	lines := drawField(f.Title, f.Help, width, state)
	at := -1
	tree := optionsTree(f.Options, false)
	if state == fieldOpen && slices.Contains(tree.stops, f.at) {
		at = f.at
	}
	v := listView{
		groupTree: tree, cursor: at, after: f.After,
		before: func(i int) []string { return f.Options[i].Before },
	}
	digits := len(strconv.Itoa(len(v.stops)))
	r := v.rows(width, func(i, _, width int) ([]string, int) {
		marker := "    "
		switch {
		case i == at:
			marker = "  ❯ "
		case state != fieldOpen && i == f.Pick:
			marker = "  > "
		}
		o := f.Options[i]
		number := spaces(digits + 2)
		if pos := slices.Index(v.stops, i); pos >= 0 {
			number = fmt.Sprintf("%*d. ", digits, pos+1)
		}
		drawn := indented(marker+number, o.annotated(o.Label, ""), width)
		if i != at && o.ReadOnly != "" {
			drawn = Muted.Render(drawn)
		} else if i == f.Pick {
			drawn = Chosen.Render(drawn)
		}
		return strings.Split(drawn, "\n"), 0
	})
	cursor := 0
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
// options, as a MultiSelect does: space checks or unchecks the option at the
// cursor, a checks every option, and n clears the direct checks. A number
// moves to its option, and opens a shut field there.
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
	// Accept, when set, checks the answer when the field is locked and on
	// submission. Its error is shown under the options until the next key.
	Accept func(checked []bool) error

	listState
	cursor  int
	checked []bool        // Checked when the field was opened
	origins []CheckOrigin // Origins then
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

func (f *CheckField) opens(msg tea.Msg) bool {
	m, ok := msg.(tea.KeyPressMsg)
	key := m.String()
	return ok && (key == "space" || len(key) == 1 && key >= "1" && key <= "9")
}

func (f *CheckField) open() {
	f.checked, f.origins = slices.Clone(f.Checked), slices.Clone(f.Origins)
	f.cursor = f.list().tree().end(false, f.cursor)
}

func (f *CheckField) openFirst() bool {
	f.open()
	return len(f.list().tree().stops) > 0
}

func (f *CheckField) types() bool { return false }
func (f *CheckField) shut()       { f.message = message{} }
func (f *CheckField) resize(int)  {}

func (f *CheckField) undo() {
	copy(f.Checked, f.checked)
	copy(f.Origins, f.origins)
}

func (f *CheckField) update(msg tea.Msg) (outcome, tea.Cmd) {
	m, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return kept, nil
	}
	return kept, f.list().press(m, edges{}, func() int { return 1 }).cmd
}

func (f *CheckField) lock() bool                   { return f.list().accepted() }
func (f *CheckField) accepted() bool               { return f.list().accepted() }
func (f *CheckField) held() string                 { return fmt.Sprint(f.Checked) }
func (f *CheckField) reviewed(*Group) []reviewPage { return nil }
func (f *CheckField) tally(widest bool) tally      { return checkTally(f.Options, f.Checked, widest) }
func (f *CheckField) editing() bool                { return false }
func (f *CheckField) opened() (Screen, func())     { return nil, nil }
func (f *CheckField) linked() Page                 { return nil }

func (f *CheckField) draw(width int, state fieldState) ([]string, int) {
	lines := drawField(f.Title, f.Help, width, state)
	r := f.list().optionList(state == fieldOpen).rows(width - 2)
	cursor := 0
	if state == fieldOpen {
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
// locks the field, never a Submit row of its own; while a row takes every
// key, such as a text row being edited, enter and esc go to the row. Rows
// that hold the same key are refused as in Rows.
type ToggleField struct {
	Title string
	Help  string
	Rows  []Row
	// Picked has one value per row in input order, set in place, as in
	// Rows.
	Picked []string

	c      Rows
	picked []string // Picked when the field was opened
}

// Result returns the values in effect in input order, as Rows.Result does.
func (f *ToggleField) Result() []string { return f.c.Result() }

func (f *ToggleField) start() {
	f.c = Rows{Rows: f.Rows, Picked: f.Picked}
	f.c.start()
	f.c.hold(true)
	f.Picked = f.c.Picked
}

func (f *ToggleField) opens(msg tea.Msg) bool {
	m, ok := msg.(tea.KeyPressMsg)
	return ok && m.String() == "space"
}

func (f *ToggleField) open() {
	f.picked = slices.Clone(f.Picked)
	f.c.Cursor = f.c.tree().end(false, f.c.Cursor)
}

func (f *ToggleField) openFirst() bool {
	f.open()
	return len(f.c.tree().stops) > 0
}

func (f *ToggleField) types() bool      { return false }
func (f *ToggleField) shut()            { f.c.message = message{} }
func (f *ToggleField) resize(width int) { f.c.resize(width) }

func (f *ToggleField) undo() {
	copy(f.Picked, f.picked)
	f.c.settle()
}

func (f *ToggleField) update(msg tea.Msg) (outcome, tea.Cmd) {
	m, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return kept, f.c.edit(msg)
	}
	out, cmd := f.c.press(m, edges{}, func() int { return 1 })
	if out == outOpen || out == outLink {
		return out, cmd
	}
	return kept, cmd
}

func (f *ToggleField) editing() bool            { return f.c.entering() }
func (f *ToggleField) opened() (Screen, func()) { return f.c.opened() }
func (f *ToggleField) linked() Page             { return f.c.linked() }

func (f *ToggleField) lock() bool              { return f.c.accepted() }
func (f *ToggleField) accepted() bool          { return f.c.accepted() }
func (f *ToggleField) held() string            { return f.c.held() }
func (f *ToggleField) tally(widest bool) tally { return f.c.tally(widest) }

func (f *ToggleField) reviewed(g *Group) []reviewPage {
	return []reviewPage{{&Group{Label: f.Title, parent: g}, &f.c}}
}

func (f *ToggleField) draw(width int, state fieldState) ([]string, int) {
	lines := drawField(f.Title, f.Help, width, state)
	r := f.c.rows(width-2, state == fieldOpen)
	cursor := 0
	if state == fieldOpen {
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

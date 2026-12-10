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

// Form is a screen of fields above a Submit row. Up and down, or shift+tab and
// tab, move between them. Enter opens the field at the cursor, as typing does
// for an InputField and a number for a SelectField. In an open field, enter or
// tab locks an accepted answer and opens the next field, and esc undoes what
// was changed and shuts it. Submitting checks every answer. A form of one
// field keeps it open and has no Submit row: enter locks and submits it. Use
// a form as a Step's Screen; after the step, each field holds its answer.
// Leaving a form whose answers changed asks first. PgUp and PgDn jump between
// field groups, or move a page without them, while the field is shut. Fields
// that do not fit the terminal scroll with the cursor.
type Form struct {
	// Title is shown above the fields; empty for none.
	Title string
	// Body is the explanation under the title; nil for none.
	Body   func(width int) string
	Fields []FormField
	// After draws separators at the end, after Submit if present.
	After []string
	// JumpDepth is the depth PgUp/PgDn jump between; 0 means root groups.
	JumpDepth int
	Hint      string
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
	// fields hold, such as the Choice of a SelectField, which is set when it
	// is locked. A field it hides is skipped and left unchecked. Nil shows
	// the field.
	Shows func() bool
}

// Field is a field of a Form: an InputField or a SelectField.
type Field interface {
	// start readies the field for a new showing.
	start()
	// opens reports whether msg opens the field, which then handles it.
	opens(msg tea.Msg) bool
	// open gives the field the keys, and shut takes them away.
	open()
	shut()
	resize(width int)
	// update handles a message while the field is open, and reports whether
	// it also locks the answer.
	update(msg tea.Msg) (bool, tea.Cmd)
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

func (f *Form) entering() bool { return f.open }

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
	if f.single() {
		f.enter()
	}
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

// shows reports whether field i is shown.
func (f *Form) shows(i int) bool {
	return f.Fields[i].Shows == nil || f.Fields[i].Shows()
}

// enter opens the field at the cursor.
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

// atFirst reports whether the cursor is on the first row shown, or none
// shows.
func (f *Form) atFirst() bool {
	order := f.tree().order
	return len(order) == 0 || f.at == order[0]
}

func (f *Form) press(msg tea.KeyPressMsg, e edges, room func() int) (outcome, tea.Cmd) {
	key := msg.String()
	switch {
	case key == "backspace" && e.level && !f.entering():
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
	case (key == "pgup" || key == "pgdown") && !f.open:
		// A field takes at least its title, its answer, and the row between.
		f.move(f.tree().jump(f.at, groupDirection(key), f.JumpDepth, pageSize(room())/3))
		return kept, nil
	case (key == "pgup" || key == "pgdown") && f.at < len(f.Fields):
		if s, ok := f.Fields[f.at].Field.(*SelectField); ok {
			s.page = pageSize(room())
		}
	}
	submitted, cmd := f.update(msg)
	if submitted {
		return answered, nil
	}
	return kept, cmd
}

func (f *Form) edit(msg tea.Msg) tea.Cmd {
	_, cmd := f.update(msg)
	return cmd
}

// update handles a message and reports whether the form was submitted.
func (f *Form) update(msg tea.Msg) (bool, tea.Cmd) {
	key := ""
	if m, ok := msg.(tea.KeyPressMsg); ok {
		key = m.String()
	}
	if f.open {
		return f.updateOpen(key, msg)
	}
	if len(f.tree().order) == 0 {
		return false, nil
	}
	switch key {
	case "up", "shift+tab":
		f.moveBy(-1)
	case "down", "tab":
		f.moveBy(1)
	case "enter":
		if f.at == len(f.Fields) {
			return f.submit(), nil
		}
		f.enter()
	default:
		if f.at < len(f.Fields) && f.Fields[f.at].Field.opens(msg) {
			f.enter()
			return f.updateOpen(key, msg)
		}
	}
	return false, nil
}

func (f *Form) updateOpen(key string, msg tea.Msg) (bool, tea.Cmd) {
	field := f.Fields[f.at].Field
	locks := key == "enter" || key == "tab"
	var cmd tea.Cmd
	switch {
	case f.single() && (key == "tab" || key == "shift+tab"):
		return false, nil
	case key == "shift+tab":
		f.moveBy(-1)
	case key == "esc":
		field.undo()
		f.move(f.at)
	case !locks:
		locks, cmd = field.update(msg)
	}
	if locks && field.lock() {
		if f.single() {
			return !f.outerSubmit, cmd
		}
		last := f.at
		f.moveBy(1)
		if f.at != last && f.at < len(f.Fields) {
			f.enter()
		}
	}
	return false, cmd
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

func (f *InputField) shut() { f.text.Blur() }

func (f *InputField) undo() {
	f.Value = f.before
	f.start()
}

func (f *InputField) resize(width int) {
	// The cursor takes one column past the text's end, before the unit.
	f.room = max(width-answerIndent-1-ansi.StringWidth(f.Unit), 1)
	f.fit()
}

func (f *InputField) update(msg tea.Msg) (bool, tea.Cmd) {
	before := f.Value
	cmd := f.edit(msg)
	if f.Value != before {
		f.remark()
	}
	return false, cmd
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

// SelectField is a Form's field that takes one of its numbered options. A
// number also locks its option; with more than nine options, a digit waits for
// a second digit or enter. PgUp and PgDn jump between root groups, or move a
// page without them. Choice is the index in Options, even when groups change
// their display order.
// A read-only option can keep an existing answer but cannot replace it.
type SelectField struct {
	Title   string
	Help    string
	Options []Option
	// After draws separators after the last option.
	After []string
	// Choice is the option locked, or -1 for none yet, which the form does
	// not submit.
	Choice int

	at      int    // the option at the cursor while the field is open
	digit   string // the first digit of a two-digit option number
	page    int    // how many options PgUp and PgDn move past without groups
	invalid string
	refusal string
}

func (f *SelectField) start() { f.invalid, f.refusal = "", "" }
func (f *SelectField) open() {
	f.at, f.digit = max(f.Choice, 0), ""
	tree := optionsTree(f.Options, false)
	if f.Choice < 0 && len(tree.stops) > 0 {
		f.at = tree.stops[0]
	}
	f.at = tree.visibleFocus(f.at)
}
func (f *SelectField) shut()      { f.refusal = "" }
func (f *SelectField) undo()      {}
func (f *SelectField) resize(int) {}

func (f *SelectField) opens(msg tea.Msg) bool {
	m, ok := msg.(tea.KeyPressMsg)
	return ok && len(m.String()) == 1 && m.String() >= "1" && m.String() <= "9"
}

func (f *SelectField) update(msg tea.Msg) (bool, tea.Cmd) {
	m, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return false, nil
	}
	f.refusal = ""
	return optionsTree(f.Options, false).navigate(m.String(), &f.at, &f.digit, 1, f.page), nil
}

func (f *SelectField) lock() bool {
	if i := f.at; i >= 0 && i < len(f.Options) {
		o := f.Options[i]
		if o.Excluded || o.Unfocusable {
			f.refusal = "Choose one."
			return false
		}
		if o.ReadOnly != "" && i != f.Choice {
			f.refusal = o.ReadOnly
			return false
		}
	}
	f.Choice, f.invalid, f.refusal = f.at, "", ""
	return true
}

func (f *SelectField) held() string { return strconv.Itoa(f.Choice) }

func (f *SelectField) accepted() bool {
	if i := f.Choice; i < 0 || i < len(f.Options) && f.Options[i].Excluded {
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
		case state != fieldOpen && i == f.Choice:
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
		} else if i == f.Choice {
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

package teakit

import (
	"slices"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// Row is a row of Rows: a *ToggleRow, *LinkRow, *TextRow, *OpenRow,
// *SubmitRow, or *LeaveRow. Rows reaches a row only through these methods. What a key does
// on a row is one of the actions of rowAction, which Rows carries out, so a
// new kind of row built from those actions changes nothing in Rows.
type Row interface {
	option() *Option
	spec() rowSpec
	// show returns how the row shows value v.
	show(v string) string
	// act returns what enter, space, or e does on the row while it stands
	// at value v.
	act(key, v string) rowAction
	// start readies the row for a new showing.
	start()
	// editing reports that the row takes every key, which press and edit
	// then handle, with field the line typed below the list, hint the hint
	// shown meanwhile, and lines what goes below the row.
	editing() bool
	press(msg tea.KeyPressMsg, at rowAt) tea.Cmd
	edit(msg tea.Msg, at rowAt) tea.Cmd
	field() string
	hint(at rowAt) string
	lines(cells int) []string
}

// rowSpec is what Rows reads of a row to settle it, lay it out, and draw it.
type rowSpec struct {
	values   []string // what space moves through; nil for a row that holds text or follows something
	current  string   // the value the row starts from
	off      []string
	whileOff string
	gated    bool // Requires applies to the row
	cells    []string
	detail   []DetailLine
	errs     []int // ValueErrors
	widest   int   // the most cells a value can take besides those it moves through
	headed   bool  // the row's value is under a column head even without cells
	// owns reports whether v can be the value the row takes anew, at ownAt
	// among values, in place of the one there; nil for a row that takes none.
	owns  func(v string) bool
	ownAt int
	// keys returns the keys value v holds, and whether it holds them itself
	// rather than through one of its values; nil for a row that holds none.
	keys  func(v string) (keys []string, own bool)
	scope string // KeyScope
}

// actionKind is what a key does on a row.
type actionKind int

const (
	actNone   actionKind = iota // the key does nothing on the row
	actNext                     // take the next value the prerequisites allow
	actEnter                    // the row takes the keys, from enter on
	actFollow                   // move the focus to the row link names
	actOpen                     // show open's screen in place of the view; answered runs on its answer
	actSubmit                   // submit the Form that holds the list
	actLeave                    // leave the Form that holds the list
)

// rowAction is what a key does on a row, for Rows to carry out.
type rowAction struct {
	kind     actionKind
	enter    func(at rowAt) tea.Cmd
	link     RowLink
	open     func() Screen
	answered func()
}

// rowAt is row i of list c, through which a row reaches its list.
type rowAt struct {
	c *Rows
	i int
}

func (a rowAt) value() string           { return a.c.value[a.i] }
func (a rowAt) take(v, note string)     { a.c.take(a.i, v, note) }
func (a rowAt) say(role Role, t string) { a.c.message = message{role, t} }

// still is what a row that never takes the keys does meanwhile.
type still struct{}

func (still) start()                               {}
func (still) editing() bool                        { return false }
func (still) press(tea.KeyPressMsg, rowAt) tea.Cmd { return nil }
func (still) edit(tea.Msg, rowAt) tea.Cmd          { return nil }
func (still) field() string                        { return "" }
func (still) hint(rowAt) string                    { return "" }
func (still) lines(int) []string                   { return nil }

// DetailLine is a line below a focused row: a label in the label column,
// then Marks, each starting under the part of the value shown at its
// position, the parts being separated by ", ". Marks past the last part are
// left out.
type DetailLine struct {
	Label string
	Marks []string
}

// RowLink names a row of a Rows page.
type RowLink struct {
	// Page holds the row; nil for the page of the link.
	Page *Rows
	Row  int
}

// first returns current, or the first of values when it is empty.
func first(current string, values []string) string {
	if current == "" && len(values) > 0 {
		return values[0]
	}
	return current
}

// ToggleRow is a row that holds one of its values, which space moves
// through. Enter and e act on the value the row stands at, as its kind says;
// on a Text, enter completes the list and e does what space does. A
// prerequisite in Requires is on while its value is not one of its Off
// values. While one is off, the row can only stay at its Current value or
// turn off, and turning one off moves the row to its Current value if that
// is off, or else to its first Off value. An excluded prerequisite is
// ignored. A ReadOnly row keeps its value whatever its prerequisites hold.
type ToggleRow struct {
	Option
	// Values are what space moves through, in order. A row holds at most one
	// KeyValue.
	Values []Value
	// Current is the value the row starts from; empty for its first value.
	Current string
	// Off holds the values that leave the row off.
	Off []string
	// WhileOff, one of Values, is offered with the Off values while a
	// prerequisite is being turned off, and taken in place of a value that is
	// not off. Set Current to it for a row whose prerequisite is off already.
	// When the prerequisites are on again, the row takes its first value.
	WhileOff string
	// Cells are the columns after the label, before the value or around it
	// as Rows.ValueColumn places it.
	Cells []string
	// Format shows a value; nil shows it as it is, or a row's keys with the
	// symbols of macOS and none as none where it has a KeyValue. It runs on
	// every change, so it may show what other rows hold.
	Format func(value string) string
	// DefaultKey is the key of the row while it stands at one of its values
	// that is not Off and holds no key itself. A row with one or with a
	// KeyValue competes for its key with the others.
	DefaultKey string
	// KeyScope sets the rows that compete: only those of the same scope.
	KeyScope string
	// Detail holds lines shown in the Muted role below the row while it has
	// the focus.
	Detail []DetailLine
	// ValueErrors holds positions, from 0, of the parts of the value shown
	// to draw in the Error role. The parts are separated by ", ", as keys
	// are.
	ValueErrors []int
}

// Value is a value of a ToggleRow: a Text, an OpenValue, or a *KeyValue.
type Value interface {
	// text is the value as Picked holds it, or where it starts.
	text() string
	// act returns what enter or e does while the row stands at the value.
	act(r *ToggleRow, key string) rowAction
}

// Text is a value that stands for itself.
type Text string

// Texts returns texts as values.
func Texts(texts ...string) []Value {
	values := make([]Value, len(texts))
	for i, t := range texts {
		values[i] = Text(t)
	}
	return values
}

func (t Text) text() string { return string(t) }

func (Text) act(_ *ToggleRow, key string) rowAction {
	if key == "e" {
		return rowAction{kind: actNext}
	}
	return rowAction{}
}

// OpenValue is a value whose enter and e show the screen Opens returns, as
// an OpenRow does, with Answered run on its answer. The row shows › after it.
type OpenValue struct {
	Text     string
	Opens    func() Screen
	Answered func()
}

func (o OpenValue) text() string { return o.Text }

func (o OpenValue) act(*ToggleRow, string) rowAction {
	return rowAction{kind: actOpen, open: o.Opens, answered: o.Answered}
}

func (r *ToggleRow) option() *Option { return &r.Option }

func (r *ToggleRow) spec() rowSpec {
	texts := make([]string, len(r.Values))
	for i, v := range r.Values {
		texts[i] = v.text()
	}
	s := rowSpec{values: texts, current: first(r.Current, texts), off: r.Off, whileOff: r.WhileOff, gated: true,
		cells: r.Cells, detail: r.Detail, errs: r.ValueErrors, scope: r.KeyScope}
	if r.DefaultKey != "" || r.key() != nil {
		s.keys = r.keys
	}
	if k := r.key(); k != nil {
		// The widest key is five modifiers with Space, and keys are
		// separated by ", ".
		key := ansi.StringWidth(FormatKey("fn+ctrl+option+shift+cmd+space"))
		s.headed, s.widest = true, (key+2)*k.maxKeys()-2
		s.ownAt = slices.IndexFunc(r.Values, func(v Value) bool { return v == Value(k) })
		s.owns = func(v string) bool {
			_, ok := k.holds(v)
			return ok && !slices.Contains(r.fixed(), v)
		}
	}
	return s
}

func (r *ToggleRow) show(v string) string {
	switch {
	case r.Format != nil:
		return r.Format(v)
	case r.key() == nil:
		return v
	case v == "":
		return "none"
	}
	return FormatKey(v)
}

func (r *ToggleRow) act(key, v string) rowAction {
	if key == "space" {
		return rowAction{kind: actNext}
	}
	if at := r.at(v); at != nil {
		return at.act(r, key)
	}
	return Text(v).act(r, key)
}

// at returns the value v stands for: one of the row's values, or else its
// KeyValue; nil for none.
func (r *ToggleRow) at(v string) Value {
	for _, value := range r.Values {
		if _, ok := value.(*KeyValue); !ok && value.text() == v {
			return value
		}
	}
	if k := r.key(); k != nil {
		return k
	}
	return nil
}

// key returns the row's KeyValue, or nil.
func (r *ToggleRow) key() *KeyValue {
	for _, v := range r.Values {
		if k, ok := v.(*KeyValue); ok {
			return k
		}
	}
	return nil
}

// fixed returns the texts of the values other than the KeyValue.
func (r *ToggleRow) fixed() []string {
	var texts []string
	for _, v := range r.Values {
		if _, ok := v.(*KeyValue); !ok {
			texts = append(texts, v.text())
		}
	}
	return texts
}

func (r *ToggleRow) start() {
	if k := r.key(); k != nil {
		k.entry, k.menu = nil, nil
	}
}

func (r *ToggleRow) editing() bool {
	k := r.key()
	return k != nil && (k.entry != nil || k.menu != nil)
}

func (r *ToggleRow) press(msg tea.KeyPressMsg, at rowAt) tea.Cmd { return r.key().press(r, msg, at) }
func (r *ToggleRow) edit(msg tea.Msg, at rowAt) tea.Cmd          { return r.key().edit(r, msg, at) }
func (r *ToggleRow) hint(at rowAt) string                        { return r.key().hint(at) }

func (r *ToggleRow) field() string {
	if k := r.key(); k != nil {
		return k.field()
	}
	return ""
}

func (r *ToggleRow) lines(cells int) []string {
	if k := r.key(); k != nil && k.menu != nil {
		return k.menu.lines(cells)
	}
	return nil
}

func formatted(format func(string) string, v string) string {
	if format != nil {
		return format(v)
	}
	return v
}

// defaultKey returns the key text names as ParseKey writes it, or none.
func defaultKey(text string) []string {
	k, err := ParseKey(text)
	if err != nil {
		return nil
	}
	return []string{k.Value}
}

// LinkRow is a row whose space and e move the focus to the row Link names.
// A row on another page is followed only in a container that holds both
// pages, which opens the tabs on the way.
type LinkRow struct {
	Option
	// Value is shown in the value column, such as "go to".
	Value string
	Link  RowLink

	still
}

func (r *LinkRow) option() *Option      { return &r.Option }
func (r *LinkRow) spec() rowSpec        { return rowSpec{current: r.Value} }
func (r *LinkRow) show(v string) string { return v }
func (r *LinkRow) act(key, _ string) rowAction {
	if key == "enter" {
		return rowAction{}
	}
	return rowAction{kind: actFollow, link: r.Link}
}

// OpenRow is a row whose enter, space, and e show the screen Opens returns
// in place of the whole view, as an action tab does; esc there comes back
// with the rows as they were. Answered runs when that screen answers, and
// may set Picked and append rows as OnChange does; the rows then settle,
// and OnChange runs for the row. The row shows its picked value followed by ›. Without a
// screen from Opens, the keys leave the row as it is.
type OpenRow struct {
	Option
	// Current is the value the row starts from.
	Current  string
	Opens    func() Screen
	Answered func()

	still
}

func (r *OpenRow) option() *Option      { return &r.Option }
func (r *OpenRow) spec() rowSpec        { return rowSpec{current: r.Current} }
func (r *OpenRow) show(v string) string { return v }

func (r *OpenRow) act(string, string) rowAction {
	return rowAction{kind: actOpen, open: r.Opens, answered: r.Answered}
}

// TextRow is a row that holds a line of text, which enter, space, and e edit
// in place: enter takes it once Accept passes, and esc puts back the text
// the row had. Input.Value is the text the row starts from; Picked holds the
// text taken, and OnChange runs for the row.
type TextRow struct {
	Option
	Input

	typing *Input // the text while it is edited
}

func (r *TextRow) option() *Option { return &r.Option }
func (r *TextRow) spec() rowSpec   { return rowSpec{current: r.trimUnit(r.Value)} }

func (r *TextRow) show(v string) string {
	switch {
	case r.typing != nil:
		return r.typing.view()
	case v == "":
		return "none"
	case r.Unit != "":
		return v + " " + Muted.Render(r.Unit)
	}
	return v
}

func (r *TextRow) act(string, string) rowAction { return rowAction{kind: actEnter, enter: r.begin} }

func (r *TextRow) begin(at rowAt) tea.Cmd {
	r.typing = &Input{Value: at.value(), Placeholder: r.Placeholder, Unit: r.Unit, Accept: r.Accept}
	r.typing.start()
	r.typing.text.CursorEnd()
	r.typing.text.Focus()
	return nil
}

func (r *TextRow) start()        { r.typing = nil }
func (r *TextRow) editing() bool { return r.typing != nil }
func (r *TextRow) field() string { return "" }

func (r *TextRow) hint(at rowAt) string {
	if at.c.TextHint != "" {
		return at.c.TextHint
	}
	return at.c.Hint
}

func (r *TextRow) press(msg tea.KeyPressMsg, at rowAt) tea.Cmd {
	switch msg.String() {
	case "enter":
		if !r.typing.check() {
			return nil
		}
		v := r.typing.Value
		r.typing = nil
		at.take(v, "")
	case "esc":
		r.typing = nil
	default:
		return r.typing.edit(msg)
	}
	return nil
}

func (r *TextRow) edit(msg tea.Msg, _ rowAt) tea.Cmd {
	return r.typing.edit(msg)
}

func (r *TextRow) lines(cells int) []string {
	if r.typing == nil || r.typing.text.invalid == "" {
		return nil
	}
	return []string{Error.Render(clip("    "+r.typing.text.invalid, cells))}
}

// SubmitRow is a row the tool places where it submits the Form that holds
// the list: its enter, space, and e submit from the last step, and from an
// earlier one go on to the next once that step passes its checks. Outside a
// Form it does nothing. After the Form submits, the list's Cursor is on the
// SubmitRow that submitted it.
type SubmitRow struct {
	Option

	still
}

func (r *SubmitRow) option() *Option              { return &r.Option }
func (r *SubmitRow) spec() rowSpec                { return rowSpec{} }
func (r *SubmitRow) show(string) string           { return "" }
func (r *SubmitRow) act(string, string) rowAction { return rowAction{kind: actSubmit} }

// LeaveRow is a row the tool places where it leaves the Form that holds the
// list, as Ctrl+C does: its enter, space, and e ask first while leaving
// loses changes. Outside a Form it ends the screen as esc does.
type LeaveRow struct {
	Option

	still
}

func (r *LeaveRow) option() *Option              { return &r.Option }
func (r *LeaveRow) spec() rowSpec                { return rowSpec{} }
func (r *LeaveRow) show(string) string           { return "" }
func (r *LeaveRow) act(string, string) rowAction { return rowAction{kind: actLeave} }

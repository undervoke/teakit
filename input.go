package teakit

import (
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// typedText is the text of an Input or an InputField as it is edited.
type typedText struct {
	textinput.Model
	invalid string // why the text was rejected
}

func newTypedText(value, placeholder string) typedText {
	in := textinput.New()
	in.Prompt = ""
	in.Placeholder = placeholder
	st := in.Styles()
	st.Focused.Text, st.Blurred.Text = lipgloss.NewStyle(), lipgloss.NewStyle()
	st.Focused.Placeholder, st.Blurred.Placeholder = roleStyles[Muted], roleStyles[Muted]
	st.Cursor.Blink = false
	in.SetStyles(st)
	in.SetValue(value)
	return typedText{Model: in}
}

// edit passes msg to the text. A key or a change to the text clears why it
// was rejected.
func (t *typedText) edit(msg tea.Msg) tea.Cmd {
	before := t.Value()
	var cmd tea.Cmd
	t.Model, cmd = t.Update(msg)
	if _, key := msg.(tea.KeyPressMsg); key || t.Value() != before {
		t.invalid = ""
	}
	return cmd
}

// check runs accept on value, the text's answer, and keeps why it was
// rejected. Without accept, any text is taken.
func (t *typedText) check(accept func(string) error, value string) bool {
	t.invalid = ""
	if accept != nil {
		if err := accept(value); err != nil {
			t.invalid = err.Error()
			return false
		}
	}
	return true
}

// Input is a typed answer: a Select's last option, or an InputField. Its unit
// follows the text as a fixed suffix, so only the number is typed; a unit
// typed after it anyway is dropped.
type Input struct {
	// Value is the text without its unit, which typing changes in place.
	Value string
	// Placeholder is the help shown in the text's place until there is any.
	Placeholder string
	Unit        string
	// Mask, when set, is drawn for each column of the text in its place, as
	// for a password; Value keeps the text itself.
	Mask rune
	// Reveal, with Mask set, is how many characters at the start of the text
	// are drawn as typed.
	Reveal int
	// Accept, when set, checks the text when the user enters or submits it.
	// Its error is shown under the text until the next key.
	Accept func(text string) error

	text typedText
	room int // the columns the text has, or 0 for as many as it takes
}

// start readies the input for a new showing.
func (in *Input) start() {
	in.Value = in.trimUnit(in.Value)
	in.text = newTypedText(in.Value, in.Placeholder)
	if in.Mask != 0 {
		in.text.EchoMode = textinput.EchoPassword
		in.text.EchoCharacter = in.Mask
	}
	in.fit()
}

func (in *Input) trimUnit(text string) string {
	if in.Unit == "" {
		return text
	}
	text = strings.TrimSpace(text)
	if n := len(text) - len(in.Unit); n >= 0 && strings.EqualFold(text[n:], in.Unit) {
		text = strings.TrimSpace(text[:n])
	}
	return text
}

// fit sizes the input to its text, since textinput pads to its width and the
// unit has to follow the text. Empty, it needs the placeholder's width, or it
// shows only the placeholder's first letter.
func (in *Input) fit() {
	w := 0
	if in.text.Value() == "" {
		w = lipgloss.Width(in.Placeholder)
	}
	if in.room > 0 && max(w, lipgloss.Width(in.shown(in.text.Value()))) > in.room {
		w = in.room
	}
	if w == in.text.Width() {
		return
	}
	in.text.SetWidth(w)
	// Recompute the visible span for the new width, from the end, since
	// textinput keeps a span that still holds the cursor.
	at := in.text.Position()
	in.text.CursorEnd()
	in.text.SetCursor(at)
}

// shown is v as the input draws it: masked past its first Reveal characters
// when Mask is set.
func (in *Input) shown(v string) string {
	if in.Mask == 0 {
		return v
	}
	r := []rune(v)
	n := min(max(in.Reveal, 0), len(r))
	return string(r[:n]) + strings.Repeat(string(in.Mask), lipgloss.Width(string(r[n:])))
}

func (in *Input) check() bool { return in.text.check(in.Accept, in.Value) }

func (in *Input) edit(msg tea.Msg) tea.Cmd {
	cmd := in.text.edit(msg)
	in.Value = in.trimUnit(in.text.Value())
	in.fit()
	return cmd
}

func (in *Input) view() string {
	if in.Unit == "" {
		return in.drawn()
	}
	unit := in.Unit
	// At the end, the cursor's cell already separates the unit.
	if in.text.Position() < len([]rune(in.text.Value())) {
		unit = " " + unit
	}
	return in.drawn() + Muted.Render(unit)
}

// drawn is the text's view, masked as shown says. textinput masks all of the
// text or none, so a masked text is drawn from a copy holding what is shown.
func (in *Input) drawn() string {
	if in.Mask == 0 {
		return in.text.View()
	}
	t := in.text.Model
	t.EchoMode = textinput.EchoNormal
	v, at := []rune(t.Value()), t.Position()
	t.SetValue(in.shown(string(v)))
	t.SetCursor(len([]rune(in.shown(string(v[:at])))))
	return t.View()
}

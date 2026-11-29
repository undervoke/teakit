package teakit

import tea "charm.land/bubbletea/v2"

// KeyBinding asks for one key combination, as a key row of Choices holds one:
// space enters another, and enter answers. Use it as a Step's Screen.
type KeyBinding struct {
	// Title is shown above the key, and on the window it is pressed in.
	Title string
	// Body is the explanation under the title; nil for none.
	Body func(width int) string
	// Value is the key as ParseKey writes it, set when the step answers or
	// goes back. One that cannot be entered stands for none yet, and entry
	// starts at once.
	Value string
	// Check is as Choices.CheckKey, for this key alone.
	Check func(key Key) (warning string, err error)
	Hint  string
	// KeyHint replaces Hint while the key is typed.
	KeyHint string

	c Choices
}

func (k *KeyBinding) start() {
	current := ""
	if key, err := ParseKey(k.Value); err == nil && usable(key) == nil {
		current = key.Value
	}
	k.c = Choices{
		Title: k.Title, Body: k.Body, Hint: k.Hint, KeyHint: k.KeyHint, keyTitle: k.Title,
		Rows: []ChoiceRow{{Option: Option{Label: "Key"}, Key: true, Current: current}},
	}
	if k.Check != nil {
		k.c.CheckKey = func(key Key, _ int) (string, error) { return k.Check(key) }
	}
	k.c.start()
}

// begin enters a key at once when there is none yet.
func (k *KeyBinding) begin() tea.Cmd {
	if k.c.value[0] != "" {
		return nil
	}
	return k.c.enter(0)
}

func (k *KeyBinding) resize(width int)                     { k.c.resize(width) }
func (k *KeyBinding) chrome() chrome                       { return k.c.chrome() }
func (k *KeyBinding) items(width int, focus bool) paneRows { return k.c.items(width, focus) }
func (k *KeyBinding) edit(msg tea.Msg) tea.Cmd             { return k.c.edit(msg) }
func (k *KeyBinding) typing() bool                         { return false }
func (k *KeyBinding) entering() bool                       { return k.c.entering() }
func (k *KeyBinding) loses() bool                          { return k.c.loses() }

func (k *KeyBinding) press(msg tea.KeyPressMsg, e edges, room func() int) (outcome, tea.Cmd) {
	if msg.String() == "enter" && !k.c.entering() && k.c.value[0] == "" {
		k.c.message = message{Error, "No key is entered yet."}
		return kept, nil
	}
	out, cmd := k.c.press(msg, e, room)
	if out == answered || out == outBack {
		k.Value = k.c.value[0]
	}
	return out, cmd
}

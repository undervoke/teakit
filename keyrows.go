package teakit

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// KeyRow is a row that holds a key combination, written as ParseKey writes
// it. Enter and e enter another: on macOS in a window, which receives what a
// terminal cannot, and otherwise, or on Tab there, typed below the list. Its
// Values that are Off stand for no key, those it could hold as its keys,
// such as ctrl+b, hold them, and the others stand for DefaultKey; space
// moves through them and the keys taken. Off and WhileOff are as in
// ToggleRow. Two rows that hold the same key are marked, and refused on
// submission, unless both stand at one of their Values.
type KeyRow struct {
	Option
	Values   []string
	Current  string
	Off      []string
	WhileOff string
	Cells    []string
	// Format shows a value; nil shows the keys with the symbols of macOS,
	// and none as none.
	Format func(value string) string
	// MaxKeys is how many keys the row may hold; 0 means one. Its keys are
	// joined with " | " and shown separated by ", ". With more than one, e
	// first offers, in a box below the row, to change the keys, add one while
	// there is room, or remove one.
	MaxKeys int
	// DefaultKey is the key of the row while it stands at one of its Values
	// that stands for it.
	DefaultKey string
	// KeyScope sets the rows that compete: only those of the same scope.
	KeyScope    string
	Detail      []DetailLine
	ValueErrors []int

	entry *keyEntry
	menu  *keyMenu // what e offers while it is up
}

// keyEntry is a key being entered: typed below the list, or pressed in a
// window while one is open. An added key follows the keys in keep.
type keyEntry struct {
	text   string
	window *keyWindow
	keep   []string
}

// keyMenu is what e offers on a row that may hold more than one key: to
// change its keys, add one, or remove one.
type keyMenu struct {
	at      int
	actions []keyAction
}

// keyAction is an entry of keyMenu: change or add, or else the key to
// remove.
type keyAction struct {
	label, kind, key string
}

// keyBoard holds the lists whose rows compete for their keys.
type keyBoard struct {
	pages []*Rows
	names map[*Rows]string // the tabs of a list, which name its rows elsewhere
}

func (r *KeyRow) option() *Option { return &r.Option }

func (r *KeyRow) spec() rowSpec {
	// The widest key is five modifiers with Space, and keys are separated
	// by ", ".
	key := ansi.StringWidth(FormatKey("fn+ctrl+option+shift+cmd+space"))
	return rowSpec{values: r.Values, current: first(r.Current, r.Values), off: r.Off, whileOff: r.WhileOff, gated: true,
		cells: r.Cells, detail: r.Detail, errs: r.ValueErrors, headed: true, enter: true, widest: (key+2)*r.maxKeys() - 2,
		keeps: func(v string) bool { _, ok := r.holds(v); return ok }, keys: r.keys, scope: r.KeyScope}
}

func (r *KeyRow) show(v string) string {
	switch {
	case r.Format != nil:
		return r.Format(v)
	case v == "":
		return "none"
	}
	return FormatKey(v)
}

func (r *KeyRow) act(key string) rowAction {
	if key == "e" {
		return rowAction{kind: actEnter, enter: r.choose}
	}
	return rowAction{kind: actNext}
}

func (r *KeyRow) maxKeys() int { return max(r.MaxKeys, 1) }

func (r *KeyRow) start()        { r.entry, r.menu = nil, nil }
func (r *KeyRow) editing() bool { return r.entry != nil || r.menu != nil }

func (r *KeyRow) hint(at rowAt) string {
	c := at.c
	switch {
	case r.menu != nil:
		return cmp.Or(c.MenuHint, c.Hint)
	case c.KeyHint != "" && r.entry.window == nil:
		return c.KeyHint
	}
	return c.Hint
}

func (r *KeyRow) press(msg tea.KeyPressMsg, at rowAt) tea.Cmd {
	if r.entry != nil {
		r.pressEntry(msg, at)
		return nil
	}
	return r.pressMenu(msg, at)
}

// edit takes what the window that receives a key says.
func (r *KeyRow) edit(msg tea.Msg, at rowAt) tea.Cmd {
	if m, ok := msg.(windowLine); ok && r.entry != nil && r.entry.window == m.w {
		return r.heard(m, at)
	}
	return nil
}

func (r *KeyRow) lines(cells int) []string {
	if r.menu == nil {
		return nil
	}
	return r.menu.lines(cells)
}

// holds returns the keys of v as ParseKey writes them, and whether the row
// can hold them: up to its MaxKeys keys that can be entered, none twice.
func (r *KeyRow) holds(v string) ([]string, bool) {
	keys := splitKeys(v)
	if len(keys) > r.maxKeys() {
		return nil, false
	}
	for k, text := range keys {
		key, err := ParseKey(text)
		if err != nil || usable(key) != nil || slices.Contains(keys[:k], key.Value) {
			return nil, false
		}
		keys[k] = key.Value
	}
	return keys, true
}

// keys returns the keys value v holds, and whether the row holds them itself
// rather than through one of its Values.
func (r *KeyRow) keys(v string) ([]string, bool) {
	if slices.Contains(r.Values, v) {
		if slices.Contains(r.Off, v) {
			return nil, false
		}
		if keys, ok := r.holds(v); ok {
			return keys, false
		}
		return defaultKey(r.DefaultKey), false
	}
	keys := splitKeys(v)
	for n, text := range keys {
		k, err := ParseKey(text)
		if err != nil {
			return nil, false
		}
		keys[n] = k.Value
	}
	return keys, true
}

// fixed returns the first value of the row that is Off, and the first that
// stands for its default; either may be empty.
func (r *KeyRow) fixed() (off, fixed string) {
	for _, v := range r.Values {
		if slices.Contains(r.Off, v) {
			off = cmp.Or(off, v)
		} else if _, own := r.holds(v); !own {
			fixed = cmp.Or(fixed, v)
		}
	}
	return off, fixed
}

// choose offers what e can do on the row, or enters a key at once when
// changing is all it can do. Change comes first, so enter at once changes.
func (r *KeyRow) choose(at rowAt) tea.Cmd {
	keys, _ := r.keys(at.value())
	m := &keyMenu{actions: []keyAction{{label: "Change", kind: "change"}}}
	if len(keys) > 0 && len(keys) < r.maxKeys() {
		m.actions = append(m.actions, keyAction{label: "Add key", kind: "add"})
	}
	if len(keys) > 1 {
		for _, k := range keys {
			m.actions = append(m.actions, keyAction{label: "Remove " + FormatKey(k), key: k})
		}
	}
	if len(m.actions) == 1 {
		return r.enter(at, nil)
	}
	r.menu = m
	return nil
}

func (r *KeyRow) pressMenu(msg tea.KeyPressMsg, at rowAt) tea.Cmd {
	m := r.menu
	key := msg.String()
	pick := -1
	switch key {
	case "left":
		m.at = max(m.at-1, 0)
	case "right":
		m.at = min(m.at+1, len(m.actions)-1)
	case "enter":
		pick = m.at
	case "esc":
		r.menu = nil
	default:
		if n, err := strconv.Atoi(key); err == nil && n >= 1 && n <= len(m.actions) {
			pick = n - 1
		}
	}
	if pick < 0 {
		return nil
	}
	r.menu = nil
	keys, _ := r.keys(at.value())
	switch a := m.actions[pick]; a.kind {
	case "change":
		return r.enter(at, nil)
	case "add":
		return r.enter(at, keys)
	default:
		at.take(strings.Join(slices.DeleteFunc(keys, func(k string) bool { return k == a.key }), keySeparator), "")
	}
	return nil
}

// lines draws the menu's entries in cells: in a box, or on one line where
// the box does not fit. < and > stand for the entries left out.
func (m *keyMenu) lines(cells int) []string {
	if row, ok := m.fit(cells - 4); ok {
		b := lightBox
		w := ansi.StringWidth(row)
		return []string{"  " + b.tl + b.rule(w+2) + b.tr, "  " + b.v + " " + row + " " + b.v, "  " + b.bl + b.rule(w+2) + b.br}
	}
	row, _ := m.fit(cells)
	return []string{"  " + clip(row, cells)}
}

// fit draws the entries from the first one on that fit in cells with the
// current one, and reports whether the current one fits at all.
func (m *keyMenu) fit(cells int) (string, bool) {
	n := len(m.actions)
	var row string
	for first := 0; first <= m.at; first++ {
		for last := n - 1; last >= m.at; last-- {
			var parts []string
			for k := first; k <= last; k++ {
				label := "  " + m.actions[k].label
				if k == m.at {
					label = Focus.Render("❯ " + m.actions[k].label)
				}
				parts = append(parts, label)
			}
			row = strings.Join(parts, " ")
			if first > 0 {
				row = Muted.Render("<") + row
			}
			if last < n-1 {
				row += " " + Muted.Render(">")
			}
			if ansi.StringWidth(row) <= cells {
				return row, true
			}
		}
	}
	return row, false
}

// enter starts entering a key, after the keys in keep: in a window where
// one opens, or typed below the list.
func (r *KeyRow) enter(at rowAt, keep []string) tea.Cmd {
	c := at.c
	r.entry = &keyEntry{keep: keep}
	if c.noWindow || !windowUsable() {
		return nil
	}
	title := cmp.Or(c.keyTitle, c.label(at.i))
	off, fixed := r.fixed()
	prompt := "Press the new key in the window."
	if keep != nil {
		// An added key goes with the others, so there is no value to take.
		off, fixed, prompt = "", "", "Press the key to add in the window."
	}
	w, err := openWindow(title, off, fixed)
	if err != nil {
		c.noWindow = true
		return nil
	}
	r.entry.window = w
	at.say(Muted, prompt)
	return w.read
}

// joined returns the keys of the entry with k after them.
func (e *keyEntry) joined(k Key) string {
	return strings.Join(append(slices.Clone(e.keep), k.Value), keySeparator)
}

func (r *KeyRow) pressEntry(msg tea.KeyPressMsg, at rowAt) {
	e := r.entry
	if e.window != nil {
		// A key pressed here was not meant for the list. Esc gives up on a
		// window that did not come up.
		if msg.String() == "esc" {
			e.window.close()
			r.entry = nil
			at.say(0, "")
		}
		return
	}
	switch msg.String() {
	case "enter":
		r.typed(at)
	case "esc":
		r.entry = nil
		at.say(0, "")
	case "backspace":
		_, size := utf8.DecodeLastRuneInString(e.text)
		e.text = e.text[:len(e.text)-size]
		at.say(0, "")
	default:
		text := msg.Key().Text
		if text != "" && !strings.ContainsFunc(text, func(r rune) bool { return !unicode.IsGraphic(r) || unicode.IsSpace(r) }) {
			e.text += text
			at.say(0, "")
		}
	}
}

// typed takes the text typed for the entry: one of the row's values as it
// is, or a key it can hold.
func (r *KeyRow) typed(at rowAt) {
	e := r.entry
	text := e.text
	if text != "" && e.keep == nil && slices.Contains(r.Values, text) {
		r.entry = nil
		at.take(text, "")
		return
	}
	k, err := ParseKey(text)
	var warning string
	if err == nil {
		warning, err = r.admit(at, k)
	}
	if err != nil {
		at.say(Error, err.Error())
		return
	}
	r.entry = nil
	at.take(e.joined(k), warning)
}

// admit reports whether the row can hold key k, with the check's warning.
func (r *KeyRow) admit(at rowAt, k Key) (string, error) {
	if err := usable(k); err != nil {
		return "", err
	}
	if slices.Contains(r.entry.keep, k.Value) {
		return "", errors.New(FormatKey(k.Value) + " is already on this row.")
	}
	if at.c.CheckKey == nil {
		return "", nil
	}
	return at.c.CheckKey(k, at.i)
}

// heard acts on a line the window wrote.
func (r *KeyRow) heard(m windowLine, at rowAt) tea.Cmd {
	w := m.w
	word, rest, _ := strings.Cut(m.line, " ")
	switch {
	case m.err != nil, word == "none":
		// A window that did not open once would only be waited for again.
		w.close()
		at.c.noWindow, r.entry.window = true, nil
		at.say(0, "")
		return nil
	case word == "open":
		return w.read
	case word == "key":
		var code, flags int
		fmt.Sscan(rest, &code, &flags)
		k, err := DecodeKey(code, flags)
		var warning string
		if err == nil {
			warning, err = r.admit(at, k)
		}
		if err != nil {
			w.reply(false, err.Error())
			return w.read
		}
		w.reply(true, FormatKey(k.Value))
		value := r.entry.joined(k)
		r.entry = nil
		at.say(0, "")
		at.take(value, warning)
		return w.wait
	}
	keep := r.entry.keep
	r.entry = nil
	at.say(0, "")
	off, fixed := r.fixed()
	switch word {
	case "off":
		at.take(off, "")
	case "default":
		at.take(fixed, "")
	case "type":
		r.entry = &keyEntry{keep: keep}
	}
	return w.wait
}

// field is the line a key is typed on.
func (r *KeyRow) field() string {
	e := r.entry
	if e == nil || e.window != nil {
		return ""
	}
	if e.text == "" {
		return "Key: _" + Muted.Render("  such as ctrl+option+f5")
	}
	return "Key: " + e.text + "_"
}

// keysAt returns the keys in effect on row i, and whether the row holds them
// itself rather than through one of its values.
func (c *Rows) keysAt(i int) (keys []string, own bool) {
	s := c.Rows[i].spec()
	if c.Rows[i].option().Excluded || s.keys == nil {
		return nil, false
	}
	return s.keys(c.value[i])
}

// findClashes marks the rows that hold the same key, on this page alone or
// with those it competes with.
func (c *Rows) findClashes() {
	b := c.keys
	if b == nil {
		b = &keyBoard{pages: []*Rows{c}}
	}
	b.find()
}

// find marks the rows that hold the same key in one scope. Rows that all
// stand at their default keep what they were given.
func (b *keyBoard) find() {
	type holder struct {
		at  rowAt
		own bool
	}
	seen := map[string][]holder{}
	for _, c := range b.pages {
		c.clash, c.clashKey = make([][]rowAt, len(c.Rows)), make([]string, len(c.Rows))
	}
	mark := func(a, o rowAt, key string) {
		if !slices.Contains(a.c.clash[a.i], o) {
			a.c.clash[a.i] = append(a.c.clash[a.i], o)
		}
		a.c.clashKey[a.i] = cmp.Or(a.c.clashKey[a.i], key)
	}
	for _, c := range b.pages {
		for i, r := range c.Rows {
			keys, own := c.keysAt(i)
			at := rowAt{c, i}
			for _, key := range keys {
				tag := key + " " + r.spec().scope
				for _, h := range seen[tag] {
					if own || h.own {
						mark(at, h.at, key)
						mark(h.at, at, key)
					}
				}
				seen[tag] = append(seen[tag], holder{at, own})
			}
		}
	}
}

// keyNames names the rows that hold the key of row i, with the tabs of those
// on another page.
func (c *Rows) keyNames(i int) string {
	names := make([]string, len(c.clash[i]))
	for k, o := range c.clash[i] {
		names[k] = o.c.label(o.i)
		if o.c != c && c.keys != nil {
			names[k] += " (" + c.keys.names[o.c] + ")"
		}
	}
	return strings.Join(names, ", ")
}

// accepted refuses the rows that hold the same key as another, and moves
// the cursor to the first of them, saying so; then the values Accept
// refuses.
func (c *Rows) accepted() bool {
	for i := range c.Rows {
		if len(c.clash[i]) > 0 {
			c.Cursor, c.message = i, message{Error, fmt.Sprintf("%s and %s have the same key, %s.", c.label(i), c.keyNames(i), FormatKey(c.clashKey[i]))}
			return false
		}
	}
	if c.Accept != nil {
		if err := c.Accept(c.Result()); err != nil {
			c.message = message{Error, err.Error()}
			return false
		}
	}
	return true
}

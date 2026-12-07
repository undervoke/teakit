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

// keyEntry is a key being entered for a row: typed below the list, or
// pressed in a window while one is open. An added key follows the keys in
// keep.
type keyEntry struct {
	row    int
	text   string
	window *keyWindow
	keep   []string
}

// keyMenu is what e offers on a row that may hold more than one key: to
// change its keys, add one, or remove one.
type keyMenu struct {
	row     int
	at      int
	actions []keyAction
}

// keyAction is a choice of keyMenu: change or add, or else the key to
// remove.
type keyAction struct {
	label, kind, key string
}

// keyBoard holds the pages whose rows compete for their keys.
type keyBoard struct {
	pages []*Choices
	names map[*Choices]string // the tabs of a page, which name its rows elsewhere
}

// keyRow is row i of page c.
type keyRow struct {
	c *Choices
	i int
}

func (r ChoiceRow) edits() bool { return r.Edit != nil || r.Key }

func (r ChoiceRow) maxKeys() int { return max(r.MaxKeys, 1) }

// holds returns the keys of v as ParseKey writes them, and whether key row i
// can hold them: up to its MaxKeys keys that can be entered, none twice.
func (c *Choices) holds(i int, v string) ([]string, bool) {
	r := c.Rows[i]
	keys := splitKeys(v)
	if !r.Key || len(keys) > r.maxKeys() {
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

// fixed returns the first value of row i that is Off, and the first that
// stands for its default; either may be empty.
func (c *Choices) fixed(i int) (off, fixed string) {
	for _, v := range c.Rows[i].Values {
		if c.isOff(i, v) {
			off = cmp.Or(off, v)
		} else if _, own := c.holds(i, v); !own {
			fixed = cmp.Or(fixed, v)
		}
	}
	return off, fixed
}

// choose offers what e can do on key row i, or enters a key at once when
// changing is all it can do. Change comes first, so enter at once changes.
func (c *Choices) choose(i int) tea.Cmd {
	keys, _, _ := c.held(i)
	m := &keyMenu{row: i, actions: []keyAction{{label: "Change", kind: "change"}}}
	if len(keys) > 0 && len(keys) < c.Rows[i].maxKeys() {
		m.actions = append(m.actions, keyAction{label: "Add key", kind: "add"})
	}
	if len(keys) > 1 {
		for _, k := range keys {
			m.actions = append(m.actions, keyAction{label: "Remove " + FormatKey(k), key: k})
		}
	}
	if len(m.actions) == 1 {
		return c.enter(i, nil)
	}
	c.menu = m
	return nil
}

// pressMenu handles a key while the choices of e are up: left and right move
// between them, enter takes one, a digit takes its own, and esc gives up.
func (c *Choices) pressMenu(msg tea.KeyPressMsg) tea.Cmd {
	m := c.menu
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
		c.menu = nil
	default:
		if n, err := strconv.Atoi(key); err == nil && n >= 1 && n <= len(m.actions) {
			pick = n - 1
		}
	}
	if pick < 0 {
		return nil
	}
	c.menu = nil
	keys, _, _ := c.held(m.row)
	switch a := m.actions[pick]; a.kind {
	case "change":
		return c.enter(m.row, nil)
	case "add":
		return c.enter(m.row, keys)
	default:
		c.take(m.row, strings.Join(slices.DeleteFunc(keys, func(k string) bool { return k == a.key }), keySeparator), "")
	}
	return nil
}

// lines draws the choices in cells: in a box, or on one line where the box
// does not fit. < and > stand for the choices left out.
func (m *keyMenu) lines(cells int) []string {
	if row, ok := m.fit(cells - 4); ok {
		b := lightBox
		w := ansi.StringWidth(row)
		return []string{"  " + b.tl + b.rule(w+2) + b.tr, "  " + b.v + " " + row + " " + b.v, "  " + b.bl + b.rule(w+2) + b.br}
	}
	row, _ := m.fit(cells)
	return []string{"  " + clip(row, cells)}
}

// fit draws the choices from the first one on that fit in cells with the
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

// enter starts entering a key for row i, after the keys in keep: in a window
// where one opens, or typed below the list.
func (c *Choices) enter(i int, keep []string) tea.Cmd {
	c.entry = &keyEntry{row: i, keep: keep}
	if c.noWindow || !windowUsable() {
		return nil
	}
	title := cmp.Or(c.keyTitle, c.label(i))
	off, fixed := c.fixed(i)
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
	c.entry.window = w
	c.message = message{Muted, prompt}
	return w.read
}

// joined returns the keys of the entry with k after them.
func (e *keyEntry) joined(k Key) string {
	return strings.Join(append(slices.Clone(e.keep), k.Value), keySeparator)
}

// pressEntry handles a key while one is entered. Only Enter, Esc, and
// Backspace act while a key is typed; letters are text.
func (c *Choices) pressEntry(msg tea.KeyPressMsg) {
	e := c.entry
	if e.window != nil {
		// A key pressed here was not meant for the list. Esc gives up on a
		// window that did not come up.
		if msg.String() == "esc" {
			e.window.close()
			c.entry, c.message = nil, message{}
		}
		return
	}
	switch msg.String() {
	case "enter":
		c.typed()
	case "esc":
		c.entry, c.message = nil, message{}
	case "backspace":
		_, size := utf8.DecodeLastRuneInString(e.text)
		e.text = e.text[:len(e.text)-size]
		c.message = message{}
	default:
		text := msg.Key().Text
		if text != "" && !strings.ContainsFunc(text, func(r rune) bool { return !unicode.IsGraphic(r) || unicode.IsSpace(r) }) {
			e.text += text
			c.message = message{}
		}
	}
}

// typed takes the text typed for the entry's row: one of its values as it
// is, or a key it can hold.
func (c *Choices) typed() {
	e := c.entry
	i, text := e.row, e.text
	if text != "" && e.keep == nil && slices.Contains(c.Rows[i].Values, text) {
		c.entry = nil
		c.take(i, text, "")
		return
	}
	k, err := ParseKey(text)
	var warning string
	if err == nil {
		warning, err = c.admit(i, k)
	}
	if err != nil {
		c.message = message{Error, err.Error()}
		return
	}
	c.entry = nil
	c.take(i, e.joined(k), warning)
}

// admit reports whether the entry's row can hold key k, with the check's
// warning.
func (c *Choices) admit(i int, k Key) (string, error) {
	if err := usable(k); err != nil {
		return "", err
	}
	if slices.Contains(c.entry.keep, k.Value) {
		return "", errors.New(FormatKey(k.Value) + " is already on this row.")
	}
	if c.CheckKey == nil {
		return "", nil
	}
	return c.CheckKey(k, i)
}

// heard acts on a line the window wrote.
func (c *Choices) heard(m windowLine) tea.Cmd {
	w, i := m.w, c.entry.row
	word, rest, _ := strings.Cut(m.line, " ")
	switch {
	case m.err != nil, word == "none":
		// A window that did not open once would only be waited for again.
		w.close()
		c.noWindow, c.entry.window, c.message = true, nil, message{}
		return nil
	case word == "open":
		return w.read
	case word == "key":
		var code, flags int
		fmt.Sscan(rest, &code, &flags)
		k, err := DecodeKey(code, flags)
		var warning string
		if err == nil {
			warning, err = c.admit(i, k)
		}
		if err != nil {
			w.reply(false, err.Error())
			return w.read
		}
		w.reply(true, FormatKey(k.Value))
		value := c.entry.joined(k)
		c.entry, c.message = nil, message{}
		c.take(i, value, warning)
		return w.wait
	}
	keep := c.entry.keep
	c.entry, c.message = nil, message{}
	off, fixed := c.fixed(i)
	switch word {
	case "off":
		c.take(i, off, "")
	case "default":
		c.take(i, fixed, "")
	case "type":
		c.entry = &keyEntry{row: i, keep: keep}
	}
	return w.wait
}

// field is the line a key is typed on.
func (c *Choices) field() string {
	e := c.entry
	if e == nil || e.window != nil {
		return ""
	}
	if e.text == "" {
		return "Key: _" + Muted.Render("  such as ctrl+option+f5")
	}
	return "Key: " + e.text + "_"
}

// held returns the keys in effect on row i, and whether the row holds them
// itself rather than through one of its Values.
func (c *Choices) held(i int) (keys []string, own, ok bool) {
	r := c.Rows[i]
	if r.Excluded || !r.Key && r.DefaultKey == "" {
		return nil, false, false
	}
	v := c.value[i]
	if slices.Contains(r.Values, v) {
		if c.isOff(i, v) {
			return nil, false, false
		}
		if keys, ok := c.holds(i, v); ok {
			return keys, false, true
		}
		k, err := ParseKey(r.DefaultKey)
		if err != nil {
			return nil, false, false
		}
		return []string{k.Value}, false, true
	}
	if !r.Key {
		return nil, false, false
	}
	keys = splitKeys(v)
	for n, text := range keys {
		k, err := ParseKey(text)
		if err != nil {
			return nil, false, false
		}
		keys[n] = k.Value
	}
	return keys, true, true
}

// findClashes marks the rows that hold the same key, on this page alone or
// with those it competes with.
func (c *Choices) findClashes() {
	b := c.keys
	if b == nil {
		b = &keyBoard{pages: []*Choices{c}}
	}
	b.find()
}

// find marks the rows that hold the same key in one scope. Rows that all
// stand at their default keep what they were given.
func (b *keyBoard) find() {
	type holder struct {
		at  keyRow
		own bool
	}
	seen := map[string][]holder{}
	for _, c := range b.pages {
		c.clash, c.clashKey = make([][]keyRow, len(c.Rows)), make([]string, len(c.Rows))
	}
	mark := func(a, o keyRow, key string) {
		if !slices.Contains(a.c.clash[a.i], o) {
			a.c.clash[a.i] = append(a.c.clash[a.i], o)
		}
		a.c.clashKey[a.i] = cmp.Or(a.c.clashKey[a.i], key)
	}
	for _, c := range b.pages {
		for i, r := range c.Rows {
			keys, own, ok := c.held(i)
			if !ok {
				continue
			}
			at := keyRow{c, i}
			for _, key := range keys {
				tag := key + " " + r.KeyScope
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
func (c *Choices) keyNames(i int) string {
	names := make([]string, len(c.clash[i]))
	for k, o := range c.clash[i] {
		names[k] = o.c.label(o.i)
		if o.c != c && c.keys != nil {
			names[k] += " (" + c.keys.names[o.c] + ")"
		}
	}
	return strings.Join(names, ", ")
}

// clashing returns the first row of pages that holds the same key as another,
// and says so.
func clashing(pages []*Choices) (*Choices, int, string) {
	for _, c := range pages {
		for i := range c.Rows {
			if len(c.clash[i]) > 0 {
				return c, i, fmt.Sprintf("%s and %s have the same key, %s.", c.label(i), c.keyNames(i), FormatKey(c.clashKey[i]))
			}
		}
	}
	return nil, 0, ""
}

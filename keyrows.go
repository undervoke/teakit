package teakit

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
)

// keyEntry is a key being entered for a row: typed below the list, or
// pressed in a window while one is open.
type keyEntry struct {
	row    int
	text   string
	window *keyWindow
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

// fixed returns the first value of row i that is Off, and the first that
// stands for its default; either may be empty.
func (c *Choices) fixed(i int) (off, fixed string) {
	for _, v := range c.Rows[i].Values {
		if c.isOff(i, v) {
			off = cmp.Or(off, v)
		} else {
			fixed = cmp.Or(fixed, v)
		}
	}
	return off, fixed
}

// enter starts entering a key for row i: in a window where one opens, or
// typed below the list.
func (c *Choices) enter(i int) tea.Cmd {
	c.entry = &keyEntry{row: i}
	if c.noWindow || !windowUsable() {
		return nil
	}
	title := cmp.Or(c.keyTitle, c.label(i))
	off, fixed := c.fixed(i)
	w, err := openWindow(title, off, fixed)
	if err != nil {
		c.noWindow = true
		return nil
	}
	c.entry.window = w
	c.message = message{Muted, "Press the new key in the window."}
	return w.read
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
	i, text := c.entry.row, c.entry.text
	if text != "" && slices.Contains(c.Rows[i].Values, text) {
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
	c.take(i, k.Value, warning)
}

// admit reports whether row i can hold key k, with the check's warning.
func (c *Choices) admit(i int, k Key) (string, error) {
	if err := usable(k); err != nil {
		return "", err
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
		c.entry, c.message = nil, message{}
		c.take(i, k.Value, warning)
		return w.wait
	}
	c.entry, c.message = nil, message{}
	off, fixed := c.fixed(i)
	switch word {
	case "off":
		c.take(i, off, "")
	case "default":
		c.take(i, fixed, "")
	case "type":
		c.entry = &keyEntry{row: i}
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

// held returns the key in effect on row i, and whether the row holds it
// itself rather than through a value that stands for its default.
func (c *Choices) held(i int) (key string, own, ok bool) {
	r := c.Rows[i]
	if r.Excluded || !r.Key && r.DefaultKey == "" {
		return "", false, false
	}
	v := c.value[i]
	if slices.Contains(r.Values, v) {
		k, err := ParseKey(r.DefaultKey)
		if c.isOff(i, v) || err != nil {
			return "", false, false
		}
		return k.Value, false, true
	}
	if k, err := ParseKey(v); r.Key && err == nil {
		return k.Value, true, true
	}
	return "", false, false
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
		c.clash = make([][]keyRow, len(c.Rows))
	}
	for _, c := range b.pages {
		for i, r := range c.Rows {
			key, own, ok := c.held(i)
			if !ok {
				continue
			}
			tag := key + " " + r.KeyScope
			at := keyRow{c, i}
			for _, h := range seen[tag] {
				if own || h.own {
					c.clash[i] = append(c.clash[i], h.at)
					h.at.c.clash[h.at.i] = append(h.at.c.clash[h.at.i], at)
				}
			}
			seen[tag] = append(seen[tag], holder{at, own})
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
				key, _, _ := c.held(i)
				return c, i, fmt.Sprintf("%s and %s have the same key, %s.", c.label(i), c.keyNames(i), FormatKey(key))
			}
		}
	}
	return nil, 0, ""
}

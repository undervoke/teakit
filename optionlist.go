package teakit

import (
	"cmp"
	"fmt"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// optionList draws the items of a numbered question.
type optionList struct {
	options []Option
	after   []string
	checked []bool // nil when the options cannot be checked
	input   *Input // drawn in the last option's place
	add     *AddRow
	cursor  int
	blurred bool // the cursor is drawn like the other options
	why     func(i int) string
	values  *valueColumn // drawn beside the options; nil for none
}

// valueColumn is a column of values, one beside each option.
type valueColumn struct {
	texts []string
	at    int // the column they start at
	room  int // the cells they take at most
}

// newValueColumn places values, one per option, past the options, their title,
// and two cells more. Options too wide for that wrap, down to a third of the
// width, and past it the values are shortened.
func newValueColumn(options []Option, values []string, title, head string, width int) *valueColumn {
	lead := ansi.StringWidth("  " + numbered(0, len(options)))
	at, widest := ansi.StringWidth(title), ansi.StringWidth(head)
	for i, o := range options {
		at = max(at, o.Group.indent()+lead+ansi.StringWidth(o.annotated(o.Label, "")))
		widest = max(widest, ansi.StringWidth(values[i]))
	}
	at = min(at, max(width-2-widest, width/3)) + 2
	c := &valueColumn{at: at, room: max(width-at, 0)}
	for _, v := range values {
		c.texts = append(c.texts, clip(v, c.room))
	}
	return c
}

// beside draws value past text, which starts at column from and wraps before
// the values.
func (c *valueColumn) beside(text, value string, from int) string {
	room := max(c.at-2-from, 1)
	if ansi.StringWidth(text) > room {
		text = Wrap(text, room)
	}
	first, rest, wrapped := strings.Cut(text, "\n")
	if value != "" {
		first = padTo(first, room) + "  " + value
	}
	if wrapped {
		first += "\n" + rest
	}
	return first
}

// head draws the column's head on the line of title.
func (c *valueColumn) head(title, head string) string {
	return c.beside(title, Muted.Render(clip(head, c.room)), 0)
}

func (l optionList) rows(width int) rows {
	v := listView{
		groupTree: optionsTree(l.options, l.input != nil),
		cursor:    l.cursor, checked: l.checked,
		before: func(i int) []string { return l.options[i].Before },
	}
	r := v.rows(width, func(i, rank, room int) ([]string, int) {
		return strings.Split(l.option(i, rank, len(v.numbers), width-room, room), "\n"), 0
	})
	if l.add != nil {
		if l.cursor == addRow {
			r.row = len(r.items)
		}
		r.addLines(nil, l.add.draw(width, l.cursor == addRow && !l.blurred)...)
	}
	r.separator(nil, l.after, width)
	return r
}

// option draws option i at position pos among the numbered options, indented
// by pad, in width cells; one without a number has pos -1.
func (l optionList) option(i, pos, total, pad, width int) string {
	number := numbered(pos, total)
	switch {
	case l.checked == nil:
	case l.checked[i]:
		number += "[x] "
	default:
		number += "[ ] "
	}
	o := l.options[i]
	why := ""
	if l.why != nil {
		why = l.why(i)
	}
	focused := i == l.cursor && !l.blurred && pos >= 0
	if l.input != nil && i == len(l.options)-1 {
		prefix := "  " + number
		if focused {
			prefix = Focus.Render("❯ " + number)
		}
		input := prefix + o.annotated(l.input.view(), why)
		if invalid := l.input.text.invalid; invalid != "" {
			pad := strings.Repeat(" ", lipgloss.Width(prefix))
			input += "\n" + Error.Render(indented(pad, invalid, width))
		}
		if !focused && o.ReadOnly != "" {
			return Muted.Render(input)
		}
		return input
	}
	if focused && o.Form == Submit && l.checked == nil && l.values == nil {
		// The fill takes a cell on each side where the line has room for it,
		// and the label and its notes stay in place.
		name, notes := o.Label, strings.TrimPrefix(o.annotated(o.Label, why), o.Label)
		if ansi.StringWidth("❯ "+number+name+cmp.Or(notes, " ")) <= width {
			name, notes = name+" ", strings.TrimPrefix(notes, " ")
		}
		return indented(Focus.Render("❯")+drawButton(" "+number), drawButton(name)+notes, width)
	}
	label := o.annotated(o.Label, why)
	if l.values != nil {
		label = l.values.beside(label, l.values.texts[i], pad+2+len(number))
	}
	if focused {
		return Focus.Render(indented("❯ "+number, label, width))
	}
	drawn := indented("  "+number, label, width)
	if o.ReadOnly != "" {
		return Muted.Render(drawn)
	}
	return drawn
}

// numbered returns the number of the option at position pos among total, or
// as many spaces for one without a number. Every number starts in the same
// column, whatever total is, and the labels after them line up.
func numbered(pos, total int) string {
	number := fmt.Sprintf("%-*s", len(strconv.Itoa(total))+2, strconv.Itoa(pos+1)+".")
	if pos < 0 {
		return spaces(len(number))
	}
	return number
}

func (o Option) annotated(label, why string) string {
	var notes []string
	for _, note := range [...]string{o.Note, why, o.ReadOnly} {
		if note != "" {
			notes = append(notes, note)
		}
	}
	if len(notes) > 0 {
		label += "  " + Muted.Render(strings.Join(notes, "; "))
	}
	return label
}

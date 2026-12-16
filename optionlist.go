package teakit

import (
	"fmt"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
)

// optionList draws the items of a numbered question.
type optionList struct {
	options []Option
	after   []string
	checked []bool // nil when the options cannot be checked
	input   *Input // drawn in the last option's place
	cursor  int
	blurred bool // the cursor is drawn like the other options
	why     func(i int) string
}

func (l optionList) rows(width int) rows {
	v := listView{
		groupTree: optionsTree(l.options, l.input != nil),
		cursor:    l.cursor, checked: l.checked, after: l.after,
		before: func(i int) []string { return l.options[i].Before },
	}
	return v.rows(width, func(i, rank, width int) ([]string, int) {
		return strings.Split(l.option(i, rank, len(v.numbers), width), "\n"), 0
	})
}

// option draws option i at position pos among the numbered options; one
// without a number has pos -1.
func (l optionList) option(i, pos, total, width int) string {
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
	label := o.annotated(o.Label, why)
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

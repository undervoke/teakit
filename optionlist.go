package teakit

import (
	"fmt"
	"slices"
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
	bare    bool             // without numbers, as in a lane
	picked  func(i int) bool // marks the picked option; nil for no marks
}

func (l optionList) items(width int) paneRows {
	v := listView{
		groupTree: optionsTree(l.options, l.input != nil),
		cursor:    l.cursor, checked: l.checked, after: l.after,
		before: func(i int) []string { return l.options[i].Before },
	}
	r := v.rows(width, func(i, _, width int) ([]string, int) {
		return strings.Split(l.option(i, slices.Index(v.stops, i), len(v.stops), width), "\n"), 0
	})
	return paneRows{r.items, r.window}
}

// option draws option i at position pos among the options the cursor stops
// at; one it passes over has no number.
func (l optionList) option(i, pos, total, width int) string {
	number := fmt.Sprintf("%*d. ", len(strconv.Itoa(total)), pos+1)
	switch {
	case l.bare:
		number = ""
	case pos < 0:
		number = spaces(len(strconv.Itoa(total)) + 2)
	}
	picked := l.picked != nil && l.picked(i)
	switch {
	case picked:
		number += "● "
	case l.picked != nil:
		number += "  "
	}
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
	if picked {
		return Chosen.Render(drawn)
	}
	if o.ReadOnly != "" {
		return Muted.Render(drawn)
	}
	return drawn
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

package teakit

import (
	"fmt"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
)

// optionList draws the items of a numbered question.
type optionList struct {
	options []string
	heads   map[int]string
	checked []bool // nil when the options cannot be checked
	input   *Input // drawn in the last option's place
	cursor  int
}

func (l optionList) items(width int) paneRows {
	r := rows{cursor: l.cursor}
	for i := range l.options {
		head, ok := l.heads[i]
		if ok && i > 0 {
			r.items = append(r.items, "")
		}
		if head != "" {
			r.items = append(r.items, strings.Split(Subhead.Render(head), "\n")...)
		}
		if i == l.cursor {
			r.row = len(r.items)
		}
		r.add(strings.Split(l.option(i, width), "\n"))
	}
	return paneRows{r.items, r.window}
}

// option draws option i.
func (l optionList) option(i, width int) string {
	number := fmt.Sprintf("%*d. ", len(strconv.Itoa(len(l.options))), i+1)
	switch {
	case l.checked == nil:
	case l.checked[i]:
		number += "[x] "
	default:
		number += "[ ] "
	}
	focused := i == l.cursor
	if l.input != nil && i == len(l.options)-1 {
		prefix := "  " + number
		if focused {
			prefix = Focus.Render("❯ " + number)
		}
		input := prefix + l.input.view()
		if invalid := l.input.text.invalid; invalid != "" {
			pad := strings.Repeat(" ", lipgloss.Width(prefix))
			input += "\n" + Error.Render(indented(pad, invalid, width))
		}
		return input
	}
	if focused {
		return Focus.Render(indented("❯ "+number, l.options[i], width))
	}
	return indented("  "+number, l.options[i], width)
}

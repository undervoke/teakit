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
}

func (l optionList) items(width int) paneRows {
	v := listView{
		groupTree: optionsTree(l.options, l.input != nil),
		cursor:    l.cursor, checked: l.checked, after: l.after,
		before: func(i int) []string { return l.options[i].Before },
	}
	r := v.rows(width, func(i, pos, width int) ([]string, int) {
		return strings.Split(l.option(i, pos, width), "\n"), 0
	})
	return paneRows{r.items, r.window}
}

// option draws option i at display position pos.
func (l optionList) option(i, pos, width int) string {
	number := fmt.Sprintf("%*d. ", len(strconv.Itoa(len(l.options))), pos+1)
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
		return Focus.Render(indented("❯ "+number, l.options[i].Label, width))
	}
	return indented("  "+number, l.options[i].Label, width)
}

package main

import (
	"fmt"
	"strings"

	"github.com/undervoke/teakit"
)

// setting is a toggle row that starts at its first value.
func setting(label string, values ...string) *teakit.ToggleRow {
	return &teakit.ToggleRow{Option: teakit.Option{Label: label}, Values: teakit.Texts(values...), Current: values[0]}
}

// changed lists the toggle rows of pages whose values changed, before and
// after.
func changed(pages []*teakit.Rows) []string {
	var changes []string
	for _, page := range pages {
		for i, value := range page.Result() {
			if row, ok := page.Rows[i].(*teakit.ToggleRow); ok && value != row.Current {
				changes = append(changes, fmt.Sprintf("%s: %s → %s", row.Label, row.Current, value))
			}
		}
	}
	return changes
}

// review is the page of the tab where the tool asks to submit: the changes
// listed above the rows that submit or leave, all drawn by the tool.
func review(title string, changes func() []teakit.Change, rows ...teakit.Row) *teakit.Rows {
	return &teakit.Rows{Title: title, Body: func(int) string { return listChanges(changes()) }, Rows: rows,
		Hint: "↑/↓ move · enter choose · [/] tab · esc/backspace tabs"}
}

// listChanges draws each change as its path and label, before and after.
func listChanges(changes []teakit.Change) string {
	if len(changes) == 0 {
		return teakit.Muted.Render("No changes.")
	}
	lines := make([]string, len(changes))
	for i, c := range changes {
		lines[i] = strings.Join(append(c.Path, c.Label), " › ") + "  " + teakit.Muted.Render(c.From+" → ") + teakit.Warning.Render(c.To)
	}
	return strings.Join(lines, "\n")
}

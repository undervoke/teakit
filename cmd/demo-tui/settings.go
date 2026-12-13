package main

import (
	"fmt"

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

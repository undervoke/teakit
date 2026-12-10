package main

import (
	"fmt"

	"github.com/undervoke/teakit"
)

// setting is a value row that starts at its first value.
func setting(label string, values ...string) teakit.ChoiceRow {
	return teakit.ChoiceRow{Option: teakit.Option{Label: label}, Values: values, Current: values[0]}
}

// changed lists the rows of pages whose values changed, before and after.
func changed(pages []*teakit.Choices) []string {
	var changes []string
	for _, page := range pages {
		for i, value := range page.Result() {
			if row := page.Rows[i]; value != row.Current {
				changes = append(changes, fmt.Sprintf("%s: %s → %s", row.Label, row.Current, value))
			}
		}
	}
	return changes
}

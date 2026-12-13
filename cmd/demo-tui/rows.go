package main

import (
	"context"
	_ "embed"
	"fmt"
	"strings"

	"github.com/undervoke/teakit"
)

//go:embed rows.go
var rowsSource string

func demoRows(ctx context.Context) (string, error) {
	editor, system := &teakit.Group{Label: "Editor"}, &teakit.Group{Label: "System"}
	power, network := system.Child("Power"), system.Child("Network")
	rows := []*teakit.ToggleRow{
		{Option: teakit.Option{Label: "Editor", Group: editor}, Cells: []string{"user"}, Values: teakit.Texts("installed", "update", "remove"), Current: "installed", Off: []string{"remove"}},
		{Option: teakit.Option{Label: "Editor key map", Group: editor, Requires: []int{0}}, Cells: []string{"user"}, Values: teakit.Texts("applied", "remove"), Current: "applied", Off: []string{"remove"}},
		{Option: teakit.Option{Label: "Editor font", Group: editor, Requires: []int{0}}, Cells: []string{"user"}, Values: teakit.Texts("not applied", "apply"), Current: "not applied", Off: []string{"not applied"}},
		{Option: teakit.Option{Label: "Editor sync service", Group: network, Requires: []int{0}}, Cells: []string{"all devices"}, Values: teakit.Texts("not applied", "apply"), Current: "apply", Off: []string{"not applied"}},
		{Option: teakit.Option{Label: "Sleep rules", Group: power}, Cells: []string{"this Mac"}, Values: teakit.Texts("custom", "laptop", "server"), Current: "custom"},
		{Option: teakit.Option{Label: "Firewall", Group: network, ReadOnly: "managed by your organization"}, Cells: []string{"this Mac"}, Values: teakit.Texts("on"), Current: "on"},
	}
	// The value comes before the cells, which read what it applies to.
	c := &teakit.Rows{
		Title:       "Settings",
		Columns:     []string{"Setting", "Value", "Applies to"},
		ValueColumn: 1,
		Hint:        "↑/↓ move · space next · enter done · esc back",
	}
	for _, r := range rows {
		c.Rows = append(c.Rows, r)
	}
	if err := (&teakit.ScreenStack{Screen: c, Home: hasHome}).Run(ctx); err != nil {
		return "", err
	}
	var changes []string
	for i, value := range c.Result() {
		if row := rows[i]; value != row.Current {
			changes = append(changes, fmt.Sprintf("%s: %s → %s", row.Label, row.Current, value))
		}
	}
	return strings.Join(changes, ", "), nil
}

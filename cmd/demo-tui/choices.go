package main

import (
	"context"
	_ "embed"
	"fmt"
	"strings"

	"github.com/undervoke/teakit"
)

//go:embed choices.go
var choicesSource string

func demoChoices(ctx context.Context) (string, error) {
	editor, system := &teakit.Group{Label: "Editor"}, &teakit.Group{Label: "System"}
	power, network := system.Child("Power"), system.Child("Network")
	c := &teakit.Choices{
		Title: "Settings",
		Rows: []teakit.ChoiceRow{
			{Option: teakit.Option{Label: "Editor", Group: editor}, Values: []string{"installed", "update", "remove"}, Current: "installed", Off: []string{"remove"}},
			{Option: teakit.Option{Label: "Editor key map", Group: editor, Requires: []int{0}}, Values: []string{"applied", "remove"}, Current: "applied", Off: []string{"remove"}},
			{Option: teakit.Option{Label: "Editor font", Group: editor, Requires: []int{0}}, Values: []string{"not applied", "apply"}, Current: "not applied", Off: []string{"not applied"}},
			{Option: teakit.Option{Label: "Editor sync service", Group: network, Requires: []int{0}}, Values: []string{"not applied", "apply"}, Current: "apply", Off: []string{"not applied"}},
			{Option: teakit.Option{Label: "Sleep rules", Group: power}, Values: []string{"custom", "laptop", "server"}, Current: "custom"},
			{Option: teakit.Option{Label: "Firewall", Group: network, ReadOnly: "managed by your organization"}, Values: []string{"on"}, Current: "on"},
		},
		Confirm: func(result []string) (teakit.Confirmation, error) {
			notes := make([]string, len(result))
			if result[4] != "custom" {
				notes[4] = "runs pmset with the " + result[4] + " profile"
			}
			return teakit.Confirmation{
				Title: "Apply these settings?",
				Notes: notes,
				Hint:  "←/→ choose · enter run · ↑/↓ scroll · esc back",
			}, nil
		},
		Hint: "↑/↓ move · ←/→ value · space next · enter review · shift+tab back · esc leave",
	}
	if err := (&teakit.Step{Screen: c, Back: true}).Run(ctx); err != nil {
		return "", err
	}
	var changes []string
	for i, value := range c.Result() {
		if row := c.Rows[i]; value != row.Current {
			changes = append(changes, fmt.Sprintf("%s: %s → %s", row.Label, row.Current, value))
		}
	}
	return strings.Join(changes, ", "), nil
}

package main

import (
	"context"
	_ "embed"
	"strings"

	"github.com/undervoke/teakit"
)

//go:embed groups.go
var groupsSource string

func demoGroups(ctx context.Context) (string, error) {
	tools := &teakit.Group{Label: "Tools"}
	terminal := tools.Child("Terminal")
	editors := terminal.Child("Editors")
	docs := &teakit.Group{Label: "Documentation", Tail: true}
	services := &teakit.Group{Label: "Services"}
	q := &teakit.MultiSelect{
		Title: "Which projects?",
		Options: []teakit.Option{
			{Label: "Runbook", Group: docs},
			{Label: "Vim", Group: editors},
			{Label: "Gateway", Group: services, Before: []string{"Deployed together", ""}},
			{Label: "Helix", Group: editors},
			{Label: "Neovim", Group: editors},
			{Label: "Formatter", Group: tools},
			{Label: "API", Group: services},
			{Label: "Release guide", Group: docs},
		},
		After:   []string{"End of projects"},
		Cursor:  1,
		Checked: []bool{false, true, true, false, false, true, false, false},
		Hint:    "↑/↓ move · ←/→ group · space/x check · enter continue · esc back",
	}
	if err := (&teakit.ScreenStack{Screen: q, Home: hasHome}).Run(ctx); err != nil {
		return "", err
	}
	var picked []string
	for i, option := range q.Options {
		if q.Checked[i] {
			picked = append(picked, option.Label)
		}
	}
	return strings.Join(picked, ", "), nil
}

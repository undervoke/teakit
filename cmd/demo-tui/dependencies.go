package main

import (
	"context"
	_ "embed"
	"strings"

	"github.com/undervoke/teakit"
)

//go:embed dependencies.go
var dependenciesSource string

func demoDependencies(ctx context.Context) (string, error) {
	mode := &teakit.Select{
		Title: "How should dependencies be unchecked?",
		Options: []teakit.Option{
			{Label: "Cascade", Note: "also uncheck dependents"},
			{Label: "Lock", Note: "refuse while still required"},
		},
		Hint: "↑/↓ move · enter choose · esc back",
	}
	if err := (&teakit.ScreenStack{Screen: mode, Home: hasHome}).Run(ctx); err != nil {
		return "", err
	}
	q := &teakit.MultiSelect{
		Title: "Which tools?",
		Options: []teakit.Option{
			{Label: "Runtime", Note: "shared libraries"},
			{Label: "Editor", Requires: []int{0}},
			{Label: "Workbench", Requires: []int{1}},
			{Label: "Managed settings", Note: "installed", ReadOnly: "managed by your administrator"},
		},
		Checked:          []bool{false, false, false, true},
		Cursor:           2,
		LockDependencies: mode.Cursor == 1,
		Hint:             "space/x check · a all · n clear · enter continue · esc back",
	}
	if err := (&teakit.ScreenStack{Screen: q, Home: hasHome}).Run(ctx); err != nil {
		return "", err
	}
	var picked []string
	for i, o := range q.Options {
		if q.Checked[i] {
			picked = append(picked, o.Label)
		}
	}
	return strings.Join(picked, ", "), nil
}

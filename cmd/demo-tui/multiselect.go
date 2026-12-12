package main

import (
	"context"
	_ "embed"
	"errors"
	"slices"
	"strings"

	"github.com/undervoke/teakit"
)

//go:embed multiselect.go
var multiSelectSource string

func demoMultiSelect(ctx context.Context) (string, error) {
	example := &teakit.Group{Label: "example"}
	tools := &teakit.Group{Label: "tools"}
	m := &teakit.MultiSelect{
		Title: "Which repositories?",
		Options: []teakit.Option{
			{Label: "example/web", Group: example}, {Label: "example/api", Group: example},
			{Label: "example/docs", Group: example}, {Label: "example/site", Group: example},
			{Label: "tools/lint", Group: tools}, {Label: "tools/release", Group: tools},
			{Label: "tools/bench", Group: tools}, {Label: "tools/fmt", Group: tools},
		},
		Checked: []bool{true, false, false, false, false, false, false, false},
		Accept: func(checked []bool) error {
			if !slices.Contains(checked, true) {
				return errors.New("Choose at least one repository.")
			}
			return nil
		},
		Search:     "Search repositories",
		SearchHint: "type to narrow · enter/↓ to the repositories · esc clear",
		Hint:       "↑/↓ move · space/x check · a all · n clear · / search · enter continue · esc back",
	}
	if err := (&teakit.Step{Screen: m, Back: true}).Run(ctx); err != nil {
		return "", err
	}
	var picked []string
	for i, option := range m.Options {
		if m.Checked[i] {
			picked = append(picked, option.Label)
		}
	}
	return strings.Join(picked, ", "), nil
}

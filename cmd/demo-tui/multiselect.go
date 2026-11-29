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
	m := &teakit.MultiSelect{
		Title:   "Which repositories?",
		Options: []teakit.Option{{Label: "example/web"}, {Label: "example/api"}, {Label: "example/docs"}, {Label: "example/site"}},
		Checked: []bool{true, false, false, false},
		Accept: func(checked []bool) error {
			if !slices.Contains(checked, true) {
				return errors.New("Choose at least one repository.")
			}
			return nil
		},
		Hint: "↑/↓ move · space check · a all · n clear · enter continue · shift+tab back · esc leave",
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

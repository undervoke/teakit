package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"strings"

	"github.com/undervoke/teakit"
)

//go:embed formsets.go
var formSetsSource string

func demoFormSets(ctx context.Context) (string, error) {
	name := &teakit.InputField{Title: "Profile", Input: teakit.Input{Value: "release"}}
	// Toggle rows suit values the user can predict; a check field lists what
	// they have to see.
	rule := func(label string) *teakit.ToggleRow {
		return &teakit.ToggleRow{Option: teakit.Option{Label: label}, Values: teakit.Texts("ask", "allow", "deny"), Current: "ask"}
	}
	// A set takes rows of any kind. A new pattern is a value to take, so its
	// row opens a form of its own, which is left or submitted on its own.
	var files *teakit.ToggleField
	pattern := &teakit.InputField{Title: "Which files does the pattern match?", Input: teakit.Input{Placeholder: "such as docs/**"}}
	add := &teakit.OpenRow{
		Option: teakit.Option{Label: "+ add pattern"},
		Opens: func() teakit.Screen {
			pattern.Value = files.Result()[3]
			return form(&teakit.Fieldset{Fields: []teakit.FieldsetField{{Field: pattern}}, Hint: "enter add · esc or ctrl+c back"})
		},
		Answered: func() { files.Picked[3] = pattern.Value },
	}
	files = &teakit.ToggleField{Title: "Files", Rows: []teakit.Row{rule("Read"), rule("Edit"), rule("Write"), add}}
	shell := &teakit.ToggleField{Title: "Shell", Rows: []teakit.Row{rule("Run commands"), rule("Use the network")}}
	include := &teakit.CheckField{
		Title: "Inherit from",
		Help:  "Profiles read before this one.",
		Options: []teakit.Option{
			{Label: "Project profile"},
			{Label: "Team profile", Requires: []int{0}},
			{Label: "Personal profile"},
		},
		Accept: func(checked []bool) error {
			if checked[2] && !checked[0] {
				return errors.New("A personal profile goes on top of the project profile.")
			}
			return nil
		},
	}
	f := &teakit.Fieldset{
		Title:  "Access rules",
		Fields: []teakit.FieldsetField{{Field: name}, {Field: files}, {Field: shell}, {Field: include}, {Field: &teakit.SubmitField{Label: "Submit"}}},
		Hint:   "↑/↓ move · space change · space/x check · enter open › or next set · ←/→ set · esc back",
	}
	if err := (&teakit.ScreenStack{Screen: form(f), Home: hasHome}).Run(ctx); err != nil {
		return "", err
	}
	var parts []string
	for _, field := range []*teakit.ToggleField{files, shell} {
		for i, value := range field.Result() {
			if r, ok := field.Rows[i].(*teakit.ToggleRow); ok && value != "ask" {
				parts = append(parts, r.Label+" "+value)
			}
		}
	}
	if p := files.Result()[3]; p != "" {
		parts = append(parts, "pattern "+p)
	}
	for i, o := range include.Options {
		if include.Checked[i] {
			parts = append(parts, "inherit "+o.Label)
		}
	}
	return fmt.Sprintf("%s: %s", name.Value, strings.Join(parts, ", ")), nil
}

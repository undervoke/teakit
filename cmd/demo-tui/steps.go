package main

import (
	"context"
	_ "embed"
	"errors"
	"strings"

	"github.com/undervoke/teakit"
)

//go:embed steps.go
var stepsSource string

func demoSteps(ctx context.Context) (string, error) {
	name := &teakit.InputField{
		Title: "Name",
		Input: teakit.Input{
			Placeholder: "such as work",
			Accept: func(text string) error {
				if text == "" {
					return errors.New("Enter a name.")
				}
				return nil
			},
		},
	}
	shell := &teakit.SelectField{
		Title:   "Shell",
		Options: []teakit.Option{{Label: "zsh"}, {Label: "bash"}, {Label: "fish"}},
		Pick:    -1, // none yet
	}
	editor := &teakit.SelectField{
		Title:   "Editor",
		Options: []teakit.Option{{Label: "vim"}, {Label: "nano"}, {Label: "code"}},
		Pick:    -1,
	}
	options := &teakit.CheckField{
		Title:   "Options",
		Options: []teakit.Option{{Label: "Restore sessions"}, {Label: "Show hidden files"}},
	}
	// The form goes on to the next page once a page's last set takes its
	// answer, and esc on a page's first set goes back to the page before,
	// which keeps what it holds and where its cursor was.
	pages := form(
		&teakit.Fieldset{
			Title:  "New profile (1/2)",
			Fields: []teakit.FieldsetField{{Field: name}, {Field: shell}},
			Hint:   "↑/↓ move · enter next set or page · esc set before or leave",
		},
		&teakit.Fieldset{
			Title:  "New profile (2/2)",
			Fields: []teakit.FieldsetField{{Field: editor}, {Field: options}, {Field: &teakit.SubmitField{Label: "Submit"}}},
			Hint:   "↑/↓ move · space/x check · enter next set or submit · esc set or page before",
		},
	)
	if err := (&teakit.ScreenStack{Screen: pages, Home: hasHome}).Run(ctx); err != nil {
		return "", err
	}
	answer := []string{name.Value, shell.Options[shell.Pick].Label, editor.Options[editor.Pick].Label}
	for k, o := range options.Options {
		if options.Checked[k] {
			answer = append(answer, o.Label)
		}
	}
	return strings.Join(answer, ", "), nil
}

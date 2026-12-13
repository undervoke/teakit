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
	// The pages are built once and shown again as they are, so that going
	// back and on keeps what each holds and where its cursor was.
	pages := []*teakit.Fieldset{
		{
			Title:  "New profile (1/2)",
			Fields: []teakit.FieldsetField{{Field: name}, {Field: shell}},
			Hint:   "↑/↓ move · enter next set or page · esc set before or leave",
		},
		{
			Title:  "New profile (2/2)",
			Fields: []teakit.FieldsetField{{Field: editor}, {Field: options}},
			Hint:   "↑/↓ move · space/x check · enter next set or submit · esc set or page before",
		},
	}
	went := false
	for i := 0; i < len(pages); {
		err := (&teakit.ScreenStack{
			Screen: pages[i],
			// Back: esc on the first set goes to the page before without
			// asking. Unsaved: once page 1 was submitted, leaving loses it,
			// so leaving asks in either page.
			Back:    i > 0,
			Home:    hasHome,
			Unsaved: went,
			Leave:   teakit.LeaveConfig{Title: "Leave without submitting?"},
		}).Run(ctx)
		switch {
		case err == nil:
			went = true
			i++
		case errors.Is(err, teakit.ErrBack):
			i--
		default:
			return "", err
		}
	}
	answer := []string{name.Value, shell.Options[shell.Pick].Label, editor.Options[editor.Pick].Label}
	for k, o := range options.Options {
		if options.Checked[k] {
			answer = append(answer, o.Label)
		}
	}
	return strings.Join(answer, ", "), nil
}

package main

import (
	"context"
	_ "embed"
	"errors"

	"github.com/undervoke/teakit"
)

//go:embed leave.go
var leaveSource string

// form holds steps in a Form that asks before leaving loses changes.
func form(steps ...teakit.Screen) *teakit.Form {
	return &teakit.Form{Steps: steps, Leave: leave}
}

// leave is the question the demo forms ask before leaving loses changes.
// The form decides when to ask; the tool draws the question, here as a
// Select.
func leave() (teakit.Screen, func() bool) {
	q := &teakit.Select{
		Title:   "Leave without submitting?",
		Body:    func(width int) string { return teakit.Wrap("What you entered will be lost.", width) },
		Options: []teakit.Option{{Label: "Stay"}, {Label: "Leave"}},
		Hint:    "↑/↓ move · 1/2 or enter choose · esc leave",
	}
	return q, func() bool { return q.Cursor == 1 }
}

func demoLeave(ctx context.Context) (string, error) {
	note := &teakit.InputField{Title: "Note", Input: teakit.Input{Placeholder: "type, then esc or ctrl+c"}}
	f := &teakit.Fieldset{
		Title:  "Leave a note",
		Fields: []teakit.FieldsetField{{Field: note}},
		Hint:   "enter submit · esc or ctrl+c leave, asking once something is typed",
	}
	err := (&teakit.ScreenStack{Screen: form(f), Home: hasHome}).Run(ctx)
	switch {
	case errors.Is(err, teakit.ErrInterrupt), errors.Is(err, teakit.ErrHome):
		return "", err
	case errors.Is(err, teakit.ErrLeave):
		return "left", nil
	case err != nil:
		return "", err
	}
	return "submitted " + note.Value, nil
}

package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/undervoke/teakit"
)

//go:embed waitstep.go
var waitStepSource string

func demoWaitStep(ctx context.Context) (string, error) {
	name := &teakit.InputField{Title: "Name", Input: teakit.Input{Placeholder: "try taken"}}
	// The wait step runs its work each time the form reaches it. An error
	// stays on the step until esc goes back to the name; going back from the
	// last step passes over the wait.
	check := &teakit.WaitStep{
		Title: "Checking the name…",
		Hint:  "esc back",
		Work: func(ctx context.Context) error {
			select {
			case <-time.After(2 * time.Second):
			case <-ctx.Done():
				return ctx.Err()
			}
			if strings.TrimSpace(name.Value) == "taken" {
				return errors.New("That name is taken. Go back and choose another.")
			}
			return nil
		},
	}
	confirm := &teakit.Select{
		Title:   "Create the profile?",
		Options: []teakit.Option{{Label: "Create"}},
		Hint:    "enter create · esc back to the name",
	}
	pages := form(
		&teakit.Fieldset{Title: "New profile", Fields: []teakit.FieldsetField{{Field: name}}, Hint: "enter check · esc leave"},
		check,
		confirm,
	)
	if err := (&teakit.ScreenStack{Screen: pages, Home: hasHome}).Run(ctx); err != nil {
		return "", err
	}
	return fmt.Sprintf("created %s", name.Value), nil
}

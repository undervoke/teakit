package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"strconv"

	"github.com/undervoke/teakit"
)

//go:embed form.go
var formSource string

func demoForm(ctx context.Context) (string, error) {
	name := &teakit.InputField{
		Title: "Name",
		Input: teakit.Input{
			Placeholder: "what jobs ask for with runs-on",
			Accept: func(text string) error {
				if text == "" {
					return errors.New("Enter a name.")
				}
				return nil
			},
		},
	}
	image := &teakit.SelectField{
		Title:   "Image",
		Options: []teakit.Option{{Label: "base"}, {Label: "xcode"}, {Label: "xcode with simulators"}},
		Choice:  -1, // none yet
	}
	disk := &teakit.InputField{
		Title: "Disk",
		Input: teakit.Input{
			Value:       "64",
			Placeholder: "size",
			Unit:        "GiB",
			Accept: func(text string) error {
				if n, err := strconv.Atoi(text); err != nil || n < 1 {
					return errors.New("Enter a whole number, such as 64.")
				}
				return nil
			},
		},
	}
	fallback := &teakit.InputField{
		Title: "Fallback name",
		Input: teakit.Input{
			Placeholder: "takes the jobs while this one is off",
			Accept: func(text string) error {
				if text == name.Value {
					return errors.New("Choose a name other than the first.")
				}
				return nil
			},
		},
	}
	f := &teakit.Form{
		Title:    "Add a runner",
		Fields:   []teakit.FormField{{Field: name}, {Field: image}, {Field: disk}, {Field: fallback}},
		Hint:     "↑/↓ move · enter open or submit · shift+tab back · esc leave",
		OpenHint: "enter lock · esc undo",
	}
	if err := (&teakit.Step{Screen: f, Back: true}).Run(ctx); err != nil {
		return "", err
	}
	return fmt.Sprintf("%q on %s with %s%s, then %q", name.Value, image.Options[image.Choice].Label, disk.Value, disk.Unit, fallback.Value), nil
}

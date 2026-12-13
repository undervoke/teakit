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
		Pick:    -1, // none yet
	}
	simulators := &teakit.InputField{
		Title: "Simulators",
		Input: teakit.Input{Value: "iPhone 17", Placeholder: "devices to install, separated by commas"},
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
	f := &teakit.Fieldset{
		Title: "Add a runner",
		Fields: []teakit.FieldsetField{
			{Field: name},
			{Field: image},
			// Simulators shows once the image with them is picked.
			{Field: simulators, Shows: func() bool { return image.Pick == 2 }},
			{Field: disk},
			{Field: fallback},
			{Field: &teakit.SubmitField{Label: "Submit"}},
		},
		Hint: "↑/↓ move · enter next or submit · ←/→ field · esc back",
	}
	if err := (&teakit.ScreenStack{Screen: form(f), Home: hasHome}).Run(ctx); err != nil {
		return "", err
	}
	label := image.Options[image.Pick].Label
	if image.Pick == 2 {
		label += " (" + simulators.Value + ")"
	}
	return fmt.Sprintf("%q on %s with %s%s, then %q", name.Value, label, disk.Value, disk.Unit, fallback.Value), nil
}

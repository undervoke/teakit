package main

import (
	"context"
	_ "embed"
	"fmt"
	"strings"

	"github.com/undervoke/teakit"
)

//go:embed keys.go
var keysSource string

// shortcut is a key row whose fixed values stand for no key or the default.
func shortcut(label, fallback string) teakit.ChoiceRow {
	return teakit.ChoiceRow{
		Option:     teakit.Option{Label: label},
		Key:        true,
		Values:     []string{"off", "default"},
		Off:        []string{"off"},
		Current:    "default",
		DefaultKey: fallback,
		Cells:      []string{teakit.FormatKey(fallback)},
	}
}

func demoKeys(ctx context.Context) (string, error) {
	c := &teakit.Choices{
		Title:   "Choose the keys that open each app",
		Columns: []string{"App", "Default", "Key"},
		Align:   []teakit.Align{teakit.AlignLeft, teakit.AlignCenter, teakit.AlignCenter},
		Rows: []teakit.ChoiceRow{
			shortcut("Terminal", "ctrl+option+t"),
			shortcut("Browser", "ctrl+option+b"),
			shortcut("Notes", "ctrl+option+n"),
			{Option: teakit.Option{Label: "Dictation", Note: "its own scope"}, Key: true, Current: "f5", KeyScope: "voice"},
			{Option: teakit.Option{Label: "Spotlight", Note: "macOS keeps this key", Unfocusable: true}, Values: []string{"system"}, Cells: []string{teakit.FormatKey("cmd+space")}},
		},
		CheckKey: func(key teakit.Key, row int) (string, error) {
			if key.Value == "cmd+q" {
				return "", fmt.Errorf("%s quits the app in front.", teakit.FormatKey(key.Value))
			}
			if strings.HasPrefix(key.Value, "cmd+") {
				return "Apps may use this key for a menu item.", nil
			}
			return "", nil
		},
		Hint:    "↑/↓ move · e enter a key · space off or default · enter save · esc back",
		KeyHint: "enter take · esc stop",
	}
	if err := (&teakit.Step{Screen: c, Back: true}).Run(ctx); err != nil {
		return "", err
	}
	var keys []string
	for i, value := range c.Result() {
		keys = append(keys, c.Rows[i].Label+": "+teakit.FormatKey(value))
	}
	return strings.Join(keys, ", "), nil
}

func demoKeyBinding(ctx context.Context) (string, error) {
	k := &teakit.KeyBinding{
		Title:   "Which key opens the terminal?",
		Hint:    "e enter another · enter save · esc back",
		KeyHint: "enter take · esc stop",
	}
	if err := (&teakit.Step{Screen: k, Back: true}).Run(ctx); err != nil {
		return "", err
	}
	key, err := teakit.ParseKey(k.Value)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s: key code %d, flags %#x", teakit.FormatKey(key.Value), key.Code, key.Flags), nil
}

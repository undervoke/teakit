package main

import (
	"context"
	"crypto/rand"
	_ "embed"
	"errors"
	"fmt"
	"slices"
	"strconv"

	"github.com/undervoke/teakit"
)

//go:embed rowtypes.go
var rowTypesSource string

func demoRowTypes(ctx context.Context) (string, error) {
	terminals := &teakit.Select{
		Title: "Which terminal opens the agents?",
		Options: []teakit.Option{{Label: "Ghostty"}, {Label: "iTerm2"}, {Label: "Terminal"}, {Label: "WezTerm"},
			{Label: "Alacritty"}, {Label: "kitty"}, {Label: "Warp"}, {Label: "tmux"}},
		Hint: "↑/↓ move · enter pick · esc back, keeping the rows as they were",
	}
	named := func(text string) error {
		if text == "" {
			return errors.New("Enter a name.")
		}
		return nil
	}
	c := &teakit.Rows{
		Title:    "Agents",
		Submit:   "Submit",
		Hint:     "↑/↓ move · enter edit, open, or new token · space change · enter on the rest submit · esc back",
		TextHint: "enter take · esc put back",
	}
	// Each row already holds a value, which the user changes in place.
	c.Rows = []teakit.Row{
		&teakit.TextRow{Option: teakit.Option{Label: "Main agent"}, Input: teakit.Input{Value: "claude-main", Accept: named}},
		&teakit.TextRow{Option: teakit.Option{Label: "Review agent"}, Input: teakit.Input{Value: "codex-review", Accept: named}},
		&teakit.TextRow{Option: teakit.Option{Label: "Parallel agents"}, Input: teakit.Input{
			Value: "3",
			Accept: func(text string) error {
				if n, err := strconv.Atoi(text); err != nil || n < 1 || n > 8 {
					return errors.New("Enter a whole number from 1 to 8.")
				}
				return nil
			},
		}},
		&teakit.ToggleRow{Option: teakit.Option{Label: "Research"}, Values: []string{"on", "off"}},
		// Too many terminals to toggle through, so enter opens a list of them.
		&teakit.OpenRow{
			Option:  teakit.Option{Label: "Terminal"},
			Current: "Ghostty",
			Opens: func() teakit.Screen {
				terminals.Cursor = slices.IndexFunc(terminals.Options, func(o teakit.Option) bool { return o.Label == c.Result()[4] })
				return terminals
			},
			Answered: func() { c.Picked[4] = terminals.Options[terminals.Cursor].Label },
		},
		// Enter or e takes a new value from Edit, which cannot use the
		// terminal; space goes back through the tokens taken.
		&teakit.EditRow{
			Option: teakit.Option{Label: "Hook token"},
			Values: []string{"none"},
			Edit:   func(string) (string, bool) { return rand.Text()[:12], true },
		},
	}
	if err := (&teakit.ScreenStack{Screen: form(c), Home: hasHome}).Run(ctx); err != nil {
		return "", err
	}
	v := c.Result()
	return fmt.Sprintf("%s and %s, %s at a time, research %s, in %s, hook token %s", v[0], v[1], v[2], v[3], v[4], v[5]), nil
}

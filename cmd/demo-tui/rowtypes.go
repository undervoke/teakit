package main

import (
	"context"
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
	depths := &teakit.Select{
		Title:   "How deep does research go?",
		Options: []teakit.Option{{Label: "quick"}, {Label: "deep"}},
		Hint:    "↑/↓ move · enter pick · esc back",
	}
	// Space turns research on or off; e while it is on opens its depth.
	research := &teakit.ToggleRow{Option: teakit.Option{Label: "Research", Note: "quick", Form: teakit.Submit}}
	research.Values = []teakit.Value{
		teakit.OpenValue{
			Text:     "on",
			Opens:    func() teakit.Screen { return depths },
			Answered: func() { research.Note = depths.Options[depths.Cursor].Label },
		},
		teakit.Text("off"),
	}
	named := func(text string) error {
		if text == "" {
			return errors.New("Enter a name.")
		}
		return nil
	}
	c := &teakit.Rows{
		Title:    "Agents",
		Hint:     "↑/↓ move · e edit or open · space change · enter submit · esc back",
		TextHint: "enter take · esc put back",
	}
	// Each row already holds a value, which the user changes in place.
	c.Rows = []teakit.Row{
		&teakit.TextRow{Option: teakit.Option{Label: "Main agent", Form: teakit.Submit}, Input: teakit.Input{Value: "claude-main", Accept: named}},
		&teakit.TextRow{Option: teakit.Option{Label: "Review agent", Form: teakit.Submit}, Input: teakit.Input{Value: "codex-review", Accept: named}},
		&teakit.TextRow{Option: teakit.Option{Label: "Parallel agents", Form: teakit.Submit}, Input: teakit.Input{
			Value: "3",
			Accept: func(text string) error {
				if n, err := strconv.Atoi(text); err != nil || n < 1 || n > 8 {
					return errors.New("Enter a whole number from 1 to 8.")
				}
				return nil
			},
		}},
		research,
		// Too many terminals to toggle through, so e opens a list of them.
		&teakit.OpenRow{
			Option:  teakit.Option{Label: "Terminal", Form: teakit.Submit},
			Current: "Ghostty",
			Opens: func() teakit.Screen {
				terminals.Cursor = slices.IndexFunc(terminals.Options, func(o teakit.Option) bool { return o.Label == c.Result()[4] })
				return terminals
			},
			Answered: func() { c.Picked[4] = terminals.Options[terminals.Cursor].Label },
		},
	}
	if err := (&teakit.ScreenStack{Screen: form(c), Home: hasHome}).Run(ctx); err != nil {
		return "", err
	}
	v := c.Result()
	return fmt.Sprintf("%s and %s, %s at a time, research %s (%s), in %s", v[0], v[1], v[2], v[3], research.Note, v[4]), nil
}

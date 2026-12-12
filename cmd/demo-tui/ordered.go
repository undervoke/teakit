package main

import (
	"context"
	_ "embed"
	"errors"
	"strings"

	"github.com/undervoke/teakit"
)

//go:embed ordered.go
var orderedSource string

func demoOrdered(ctx context.Context) (string, error) {
	claude := &teakit.Group{Label: "Claude Code"}
	pi := &teakit.Group{Label: "Pi"}
	presets := []teakit.Option{
		{Label: "fast", Note: "claude · sonnet · low", Group: claude},
		{Label: "deep", Note: "claude · opus · high", Group: claude},
		{Label: "cheap", Note: "openrouter · deepseek-v3", Group: pi},
		{Label: "local", Note: "ollama · qwen3", Group: pi},
		{Label: "long", Note: "openrouter · gemini · 1M", Group: pi},
	}
	l := &teakit.Lanes{
		Title: "Model Source",
		Body: func(width int) string {
			return teakit.Wrap("The first source is the primary; the others are tried in order when it fails.", width)
		},
		Hint:       "home/end or tab lanes · space check · shift+↑/↓ reorder · d remove · enter continue · esc back",
		SearchHint: "type to narrow · enter/↓ to the presets · esc clear",
	}
	l.Lanes = []teakit.Lane{
		{Title: "Sources", Kind: teakit.OrderLane, Pool: 1},
		{
			Title: "Presets", Kind: teakit.CheckLane, Options: presets, Search: "Search presets",
			Checked: []bool{true, false, true, true, false},
			Order:   []int{0, 2, 3},
			Accept: func(checked []bool) error {
				for _, c := range checked {
					if c {
						return nil
					}
				}
				return errors.New("Check at least one preset.")
			},
		},
	}
	if err := (&teakit.Step{Screen: l, Back: true}).Run(ctx); err != nil {
		return "", err
	}
	var order []string
	for _, k := range l.Lanes[1].Order {
		order = append(order, presets[k].Label)
	}
	return strings.Join(order, " → "), nil
}

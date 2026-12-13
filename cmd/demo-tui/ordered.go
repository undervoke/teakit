package main

import (
	"context"
	_ "embed"
	"errors"
	"slices"
	"strings"

	"github.com/undervoke/teakit"
)

//go:embed ordered.go
var orderedSource string

func demoOrdered(ctx context.Context) (string, error) {
	claude := &teakit.Group{Label: "Claude Code"}
	pi := &teakit.Group{Label: "Pi"}
	presets := &teakit.CheckField{
		Filter: true,
		Title:  "Presets",
		Options: []teakit.Option{
			{Label: "fast", Note: "claude · sonnet · low", Group: claude},
			{Label: "deep", Note: "claude · opus · high", Group: claude},
			{Label: "cheap", Note: "openrouter · deepseek-v3", Group: pi},
			{Label: "local", Note: "ollama · qwen3", Group: pi},
			{Label: "long", Note: "openrouter · gemini · 1M", Group: pi},
		},
		Checked: []bool{true, false, true, true, false},
		Order:   []int{0, 2, 3},
		Accept: func(checked []bool) error {
			if !slices.Contains(checked, true) {
				return errors.New("Check at least one preset.")
			}
			return nil
		},
	}
	f := &teakit.Fieldset{
		Title: "Model Source",
		Body: func(width int) string {
			return teakit.Wrap("The first source is the primary; the others are tried in order when it fails.", width)
		},
		Fields: []teakit.FieldsetField{{Field: &teakit.OrderField{Title: "Sources", Pool: presets, Heads: []string{"Primary", "Fallback"}}}, {Field: presets}, {Field: &teakit.SubmitField{Label: "Submit"}}},
		Across: true,
		Hint:   "↑/↓ move · space/x check · shift+↑/↓ reorder · d remove · ←/→ field · / filter · enter next · esc back",
	}
	if err := (&teakit.ScreenStack{Screen: form(f), Home: hasHome}).Run(ctx); err != nil {
		return "", err
	}
	var order []string
	for _, k := range presets.Order {
		order = append(order, presets.Options[k].Label)
	}
	return strings.Join(order, " → "), nil
}

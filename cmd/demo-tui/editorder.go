package main

import (
	"context"
	"errors"
	"strings"

	"github.com/undervoke/teakit"
)

func demoEditOrder(ctx context.Context) (string, error) {
	// The check field holds the sources and is no field of the screen.
	pool := &teakit.CheckField{
		Options: []teakit.Option{
			{Label: "Claude Code · claude · opus"},
			{Label: "Pi · openai-codex · gpt-5"},
			{Label: "Cursor SDK · cursor · claude-4-sonnet"},
		},
		Checked: []bool{true, true, true},
	}
	compact := []string{"200k", "400k", "none"}
	limit := &teakit.InputField{Title: "Compact the context at", Input: teakit.Input{Placeholder: "such as 200k"}}
	order := &teakit.OrderField{
		Title:     "Model source",
		Pool:      pool,
		Value:     func(i int) string { return compact[i] },
		ValueHead: "Auto-compact",
		Opens: func(i int) teakit.Screen {
			limit.Value = compact[i]
			return &teakit.Fieldset{Title: pool.Options[i].Label, Fields: []teakit.FieldsetField{{Field: limit}}, Hint: "enter save · esc back"}
		},
		Answered: func(i int) { compact[i] = limit.Value },
		OnChange: func() error {
			if len(pool.Order) == 0 {
				return errors.New("Keep at least one source.")
			}
			return nil
		},
	}
	// The new source goes at the end of the order, above the row that adds it.
	name := &teakit.InputField{Title: "Source", Input: teakit.Input{Placeholder: "such as Codex · openai · gpt-5"}}
	order.Add = &teakit.AddRow{
		Label: "+ Add source",
		Opens: func() teakit.Screen {
			name.Value = ""
			return &teakit.Fieldset{Title: "Add a source", Fields: []teakit.FieldsetField{{Field: name}}, Hint: "enter add · esc back"}
		},
		Answered: func() {
			pool.Options = append(pool.Options, teakit.Option{Label: name.Value})
			pool.Checked = append(pool.Checked, true)
			compact = append(compact, "none")
		},
	}
	f := &teakit.Fieldset{
		Title:  "Preset A",
		Fields: []teakit.FieldsetField{{Field: order}},
		Hint:   "↑/↓ move · enter edit or add · shift+↑/↓ reorder · d remove · esc done",
	}
	// Esc leaves with every change already kept.
	if err := (&teakit.ScreenStack{Screen: f, Home: hasHome}).Run(ctx); err != nil && err != teakit.ErrLeave {
		return "", err
	}
	var kept []string
	for _, i := range pool.Order {
		kept = append(kept, pool.Options[i].Label+" ("+compact[i]+")")
	}
	return strings.Join(kept, " → "), nil
}

package main

import (
	"context"
	_ "embed"
	"strings"
	"time"

	"github.com/undervoke/teakit"
)

//go:embed tabs.go
var tabsSource string

func demoTabs(ctx context.Context) (string, error) {
	general := &teakit.Rows{Rows: []teakit.Row{
		&teakit.ToggleRow{Option: teakit.Option{Label: "Theme", Keywords: "dark mode colors"}, Values: []string{"system", "light", "dark"}, Current: "system"},
		setting("Font size", "14", "16", "12"),
	}}
	editor := &teakit.Rows{Rows: []teakit.Row{setting("Format on save", "off", "on"), setting("Auto-save", "manual", "after delay")}}
	extensions := &teakit.MultiSelect{
		Options: []teakit.Option{
			{Label: "Spell check"}, {Label: "Git blame"}, {Label: "Vim keys"},
			{Label: "Emacs keys"}, {Label: "Bracket colors"}, {Label: "Indent guides"},
		},
		Checked: []bool{true, false, false, false, false, false},
		// A page's own box narrows its rows; / in the page opens it.
		Search:     "Search extensions",
		SearchHint: "type to narrow · enter/↓ rows · ↑ tabs · esc clear",
	}
	pages := []*teakit.Rows{general, editor}
	t := &teakit.Tabs{
		Title: "Workspace settings",
		Tabs: []teakit.Tab{
			{Label: "General", Page: general},
			{Label: "Editor", Page: editor},
			{Label: "Extensions", Page: extensions},
		},
		Submit:     "Apply",
		Actions:    []teakit.SubmitAction{{Label: "Apply"}, {Label: "Apply and reload"}, {Label: "Discard", Cancel: true}},
		Search:     "Search settings…",
		SearchHint: "type to narrow · enter rows · ↓ tabs · esc clear",
		// Review stands for a slow check, such as a dry run, that the submit
		// tab runs in the background.
		Review: func(ctx context.Context) (teakit.Confirmation, error) {
			select {
			case <-time.After(time.Second):
				return teakit.Confirmation{Title: "Save workspace settings?"}, nil
			case <-ctx.Done():
				return teakit.Confirmation{}, ctx.Err()
			}
		},
		Hint: "←/→ tab · ↓ in · ↑ search · / search · esc back",
	}
	for _, page := range pages {
		page.Hint = "↑/↓ move · space next · [/] tab · esc/backspace tabs"
	}
	extensions.Hint = "↑/↓ move · space/x check · / search · [/] tab · esc/backspace tabs"
	if err := (&teakit.Step{Screen: t, Back: true}).Run(ctx); err != nil {
		return "", err
	}
	changes := changed(pages)
	for i, option := range extensions.Options {
		if extensions.Checked[i] {
			changes = append(changes, option.Label)
		}
	}
	if t.Chosen == 1 {
		changes = append(changes, "reload")
	}
	return strings.Join(changes, ", "), nil
}

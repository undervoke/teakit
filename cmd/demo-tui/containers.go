package main

import (
	"context"
	_ "embed"
	"fmt"
	"strings"
	"time"

	"github.com/undervoke/teakit"
)

//go:embed containers.go
var containersSource string

// setting is a value row that starts at its first value.
func setting(label string, values ...string) teakit.ChoiceRow {
	return teakit.ChoiceRow{Option: teakit.Option{Label: label}, Values: values, Current: values[0]}
}

func demoContainers(ctx context.Context) (string, error) {
	sync := &teakit.Choices{Rows: []teakit.ChoiceRow{setting("Sync settings", "manual", "automatic")}}
	general := &teakit.Choices{Rows: []teakit.ChoiceRow{
		{Option: teakit.Option{Label: "Theme", Keywords: "dark mode colors"}, Values: []string{"system", "light", "dark"}, Current: "system"},
		{Option: teakit.Option{Label: "Sync settings", Note: "in Profiles"}, Values: []string{"go to"}, Link: &teakit.ChoiceLink{Page: sync}},
	}}
	files := &teakit.Choices{Rows: []teakit.ChoiceRow{setting("Format on save", "off", "on"), setting("Auto-save", "manual", "after delay")}}
	display := &teakit.Choices{Rows: []teakit.ChoiceRow{setting("Line numbers", "on", "off"), setting("Word wrap", "off", "on")}}
	shell := &teakit.Choices{Rows: []teakit.ChoiceRow{setting("Login shell", "default", "bash", "zsh")}}
	sessions := &teakit.Choices{Rows: []teakit.ChoiceRow{setting("Restore sessions", "on", "off")}}
	extensions := &teakit.MultiSelect{
		Options: []teakit.Option{{Label: "Spell check"}, {Label: "Git blame"}, {Label: "Vim keys"}},
		Checked: []bool{true, false, false},
	}
	pages := []*teakit.Choices{general, files, display, shell, sessions, sync}
	t := &teakit.Tabs{
		Title: "Workspace settings",
		Tabs: []teakit.Tab{
			{Label: "General", Page: general},
			{Label: "Profiles", Page: &teakit.LeftTabs{Favorites: "Favorites", Hint: "↑/↓ tab · → in · f favorite · [ ] page · esc back", Sections: []teakit.Section{
				{Label: "Desktop tools", Tabs: []teakit.Tab{
					{Label: "Editor", Page: &teakit.Tabs{Tabs: []teakit.Tab{{Label: "Files", Page: files}, {Label: "Display", Page: display}}}},
					{Label: "Terminal", Page: &teakit.Tabs{Tabs: []teakit.Tab{{Label: "Shell", Page: shell}, {Label: "Sessions", Page: sessions}}}},
				}},
				{Label: "Services", Tabs: []teakit.Tab{{Label: "Sync", Page: sync, Favorite: true}}},
			}}},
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
		Hint: "←/→ tab · ↓ in · ↑ search · / search · [ ] page · esc back",
	}
	for _, page := range pages {
		page.Hint = "↑/↓ move · space next · ←/→ tab · [ ] page · esc/backspace tabs"
	}
	general.Hint = "↑/↓ move · space next or go to · ←/→ tab · [ ] page · esc/backspace tabs"
	sync.Hint = "↑/↓ move · space next · ←/esc/backspace column · [ ] page"
	extensions.Hint = "↑/↓ move · space check · ←/→ tab · [ ] page · esc/backspace tabs"
	if err := (&teakit.Step{Screen: t, Back: true}).Run(ctx); err != nil {
		return "", err
	}
	var changes []string
	for _, page := range pages {
		for i, value := range page.Result() {
			if row := page.Rows[i]; value != row.Current {
				changes = append(changes, fmt.Sprintf("%s: %s → %s", row.Label, row.Current, value))
			}
		}
	}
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

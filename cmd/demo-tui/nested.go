package main

import (
	"context"
	_ "embed"
	"strings"

	"github.com/undervoke/teakit"
)

//go:embed nested.go
var nestedSource string

func demoNested(ctx context.Context) (string, error) {
	sync := &teakit.Choices{Rows: []teakit.ChoiceRow{setting("Sync settings", "manual", "automatic")}}
	general := &teakit.Choices{Rows: []teakit.ChoiceRow{
		setting("Theme", "system", "light", "dark"),
		{Option: teakit.Option{Label: "Sync settings", Note: "in Profiles"}, Values: []string{"go to"}, Link: &teakit.ChoiceLink{Page: sync}},
	}}
	files := &teakit.Choices{Rows: []teakit.ChoiceRow{setting("Format on save", "off", "on"), setting("Auto-save", "manual", "after delay")}}
	display := &teakit.Choices{Rows: []teakit.ChoiceRow{setting("Line numbers", "on", "off"), setting("Word wrap", "off", "on")}}
	shell := &teakit.Choices{Rows: []teakit.ChoiceRow{setting("Login shell", "default", "bash", "zsh")}}
	sessions := &teakit.Choices{Rows: []teakit.ChoiceRow{setting("Restore sessions", "on", "off")}}
	pages := []*teakit.Choices{general, files, display, shell, sessions, sync}
	// Tabs inside tabs show as sub-tabs; a column of tabs inside tabs holds
	// sub-tabs of its own.
	t := &teakit.Tabs{
		Title: "Workspace settings",
		Tabs: []teakit.Tab{
			{Label: "General", Page: general},
			{Label: "Editor", Page: &teakit.Tabs{Tabs: []teakit.Tab{{Label: "Files", Page: files}, {Label: "Display", Page: display}}}},
			{Label: "Profiles", Page: &teakit.LeftTabs{
				Hint: "↑/↓ tab · space show/hide · →/enter in · esc hide/back",
				Sections: []teakit.Section{
					{Label: "Desktop tools", Tabs: []teakit.Tab{
						{Label: "Terminal", Page: &teakit.Tabs{Tabs: []teakit.Tab{{Label: "Shell", Page: shell}, {Label: "Sessions", Page: sessions}}}},
					}},
					{Label: "Services", Tabs: []teakit.Tab{{Label: "Sync", Page: sync}}},
				}}},
		},
		Submit: "Apply",
		Hint:   "←/→ tab · ↓ in · esc back",
	}
	for _, page := range pages {
		page.Hint = "↑/↓ move · space next · ←/→ tab · esc/backspace tabs"
	}
	general.Hint = "↑/↓ move · space next or go to · ←/→ tab · esc/backspace tabs"
	sync.Hint = "↑/↓ move · space next · ←/esc/backspace column"
	if err := (&teakit.Step{Screen: t, Back: true}).Run(ctx); err != nil {
		return "", err
	}
	return strings.Join(changed(pages), ", "), nil
}

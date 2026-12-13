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
	sync := &teakit.Rows{Rows: []teakit.Row{setting("Sync settings", "manual", "automatic")}}
	general := &teakit.Rows{Rows: []teakit.Row{
		setting("Theme", "system", "light", "dark"),
		&teakit.LinkRow{Option: teakit.Option{Label: "Sync settings", Note: "in Profiles"}, Value: "go to", Link: teakit.RowLink{Page: sync}},
	}}
	files := &teakit.Rows{Rows: []teakit.Row{setting("Format on save", "off", "on"), setting("Auto-save", "manual", "after delay")}}
	display := &teakit.Rows{Rows: []teakit.Row{setting("Line numbers", "on", "off"), setting("Word wrap", "off", "on")}}
	shell := &teakit.Rows{Rows: []teakit.Row{setting("Login shell", "default", "bash", "zsh")}}
	sessions := &teakit.Rows{Rows: []teakit.Row{setting("Restore sessions", "on", "off")}}
	pages := []*teakit.Rows{general, files, display, shell, sessions, sync}
	// Tabs inside tabs show as sub-tabs; a column of tabs inside tabs holds
	// sub-tabs of its own.
	t := &teakit.Tabs{
		Title: "Workspace settings",
		Tabs: []teakit.Tab{
			{Label: "General", Page: general},
			{Label: "Editor", Page: &teakit.Tabs{Tabs: []teakit.Tab{{Label: "Files", Page: files}, {Label: "Display", Page: display}}}},
			{Label: "Profiles", Page: &teakit.LeftTabs{
				Hint: "↑/↓ tab · space show/hide · enter in · esc/backspace tabs",
				Sections: []teakit.Section{
					{Label: "Desktop tools", Tabs: []teakit.Tab{
						{Label: "Terminal", Page: &teakit.Tabs{Tabs: []teakit.Tab{{Label: "Shell", Page: shell}, {Label: "Sessions", Page: sessions}}}},
					}},
					{Label: "Services", Tabs: []teakit.Tab{{Label: "Sync", Page: sync}}},
				}}},
		},
		Hint: "←/→ tab · ↓ in · esc back",
	}
	t.Tabs = append(t.Tabs, teakit.Tab{Label: "Apply",
		Page: review("Apply workspace settings?", t.Changes, &teakit.SubmitRow{Option: teakit.Option{Label: "Apply"}})})
	for _, page := range pages {
		page.Hint = "↑/↓ move · space next · [/] tab · esc/backspace tabs"
	}
	general.Hint = "↑/↓ move · space next or go to · [/] tab · esc/backspace tabs"
	sync.Hint = "↑/↓ move · space next · ← at top or esc/backspace column"
	if err := (&teakit.ScreenStack{Screen: form(t), Home: hasHome}).Run(ctx); err != nil {
		return "", err
	}
	return strings.Join(changed(pages), ", "), nil
}

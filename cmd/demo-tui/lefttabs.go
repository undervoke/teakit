package main

import (
	"context"
	_ "embed"
	"slices"
	"strings"

	"github.com/undervoke/teakit"
)

//go:embed lefttabs.go
var leftTabsSource string

func demoLeftTabs(ctx context.Context) (string, error) {
	editor := &teakit.Choices{Rows: []teakit.ChoiceRow{setting("Format on save", "off", "on"), setting("Word wrap", "off", "on")}}
	terminal := &teakit.Choices{Rows: []teakit.ChoiceRow{setting("Login shell", "default", "bash", "zsh"), setting("Restore sessions", "on", "off")}}
	sync := &teakit.Choices{Rows: []teakit.ChoiceRow{setting("Sync settings", "manual", "automatic")}}
	pages := []*teakit.Choices{editor, terminal, sync}
	profiles := &teakit.LeftTabs{
		Title:      "Profiles",
		Favorites:  "Favorites",
		Submit:     "Save",
		Search:     "Search profiles…",
		SearchHint: "type to narrow · enter rows · ↓ column · esc clear",
		Hint:       "↑/↓ tab · space show/hide · →/enter in · f favorite · / search · esc hide/back",
		Sections: []teakit.Section{
			{Label: "Desktop tools", Tabs: []teakit.Tab{
				{Label: "Editor", Page: editor, Description: "formatting and wrapping in the editor"},
				{Label: "Terminal", Page: terminal, Description: "the shell and sessions to restore"},
			}},
			{Label: "Services", Tabs: []teakit.Tab{{Label: "Sync", Page: sync, Favorite: true, Description: "when settings sync between machines"}}},
		},
		// Confirm lists the rows that change beside the Save item.
		Confirm: func() (teakit.Confirmation, error) {
			return teakit.Confirmation{Title: "Save profiles?"}, nil
		},
	}
	// The last tab of Services opens a search for a service and, once one is
	// picked, adds its tab above itself, where the cursor then is.
	find := teakit.Lane{Title: "Service", Search: "Search services…", Typed: "add as typed", Pick: -1,
		Options: []teakit.Option{{Label: "Backup"}, {Label: "Calendar"}, {Label: "Mail"}}}
	lanes := &teakit.Lanes{Title: "Add a service", Lanes: []teakit.Lane{find},
		Hint: "type to search · ↑/↓ move · enter add · esc back", SearchHint: "type to search · enter or ↓ services · esc clear"}
	services := &profiles.Sections[1]
	services.Tabs = append(services.Tabs, teakit.Tab{Label: "Add a service…", Description: "search for a service to add",
		Opens: func() teakit.Screen {
			lanes.Lanes[0].Pick, lanes.Lanes[0].Text = -1, ""
			return lanes
		},
		Answered: func() {
			name := lanes.Lanes[0].Text
			if pick := lanes.Lanes[0].Pick; pick >= 0 {
				name = lanes.Lanes[0].Options[pick].Label
			}
			page := &teakit.Choices{Rows: []teakit.ChoiceRow{setting(name+" sync", "off", "on")},
				Hint: "↑/↓ move · space next · ←/esc/backspace column"}
			pages = append(pages, page)
			at := len(services.Tabs) - 1
			services.Tabs = slices.Insert(services.Tabs, at, teakit.Tab{Label: name, Page: page, Description: "sync for " + name})
		}})
	for _, page := range pages {
		page.Hint = "↑/↓ move · space next · ←/esc/backspace column"
	}
	if err := (&teakit.Step{Screen: profiles, Back: true}).Run(ctx); err != nil {
		return "", err
	}
	return strings.Join(changed(pages), ", "), nil
}

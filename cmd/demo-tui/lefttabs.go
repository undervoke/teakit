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
	editor := &teakit.Rows{Rows: []teakit.Row{setting("Format on save", "off", "on"), setting("Word wrap", "off", "on")}}
	terminal := &teakit.Rows{Rows: []teakit.Row{setting("Login shell", "default", "bash", "zsh"), setting("Restore sessions", "on", "off")}}
	sync := &teakit.Rows{Rows: []teakit.Row{setting("Sync settings", "manual", "automatic")}}
	pages := []*teakit.Rows{editor, terminal, sync}
	profiles := &teakit.LeftTabs{
		Filter:    true,
		Title:     "Profiles",
		Favorites: "Favorites",
		Hint:      "↑/↓ tab · space show/hide · enter in · f favorite · / filter · esc back",
		Sections: []teakit.Section{
			{Label: "Desktop tools", Tabs: []teakit.Tab{
				{Label: "Editor", Page: editor, Description: "formatting and wrapping in the editor"},
				{Label: "Terminal", Page: terminal, Description: "the shell and sessions to restore"},
			}},
			{Label: "Services", Tabs: []teakit.Tab{{Label: "Sync", Page: sync, Favorite: true, Description: "when settings sync between machines"}}},
		},
	}
	// A section of its own holds the tab that lists what changed above Save.
	profiles.Sections = append(profiles.Sections, teakit.Section{Tabs: []teakit.Tab{{Label: "Save",
		Page: review("Save profiles?", profiles.Changes, &teakit.SubmitRow{Option: teakit.Option{Label: "Save"}})}}})
	// The last tab of Services opens a search for a service and, once one is
	// picked, adds its tab above itself, where the cursor then is.
	service := &teakit.SelectField{Title: "Service", Typed: "add as typed",
		Options: []teakit.Option{{Label: "Backup"}, {Label: "Calendar"}, {Label: "Mail"}}}
	search := &teakit.Fieldset{Title: "Add a service", Fields: []teakit.FieldsetField{{Field: service}},
		Hint: "/ filter · ↑/↓ move · enter add · esc back"}
	services := &profiles.Sections[1]
	services.Tabs = append(services.Tabs, teakit.Tab{Label: "Add a service…", Description: "search for a service to add",
		Opens: func() teakit.Screen {
			service.Pick, service.Text = -1, ""
			return search
		},
		Answered: func() {
			name := service.Text
			if service.Pick >= 0 {
				name = service.Options[service.Pick].Label
			}
			page := &teakit.Rows{Rows: []teakit.Row{setting(name+" sync", "off", "on")},
				Hint: "↑/↓ move · space next · ← at top or esc/backspace column"}
			pages = append(pages, page)
			at := len(services.Tabs) - 1
			services.Tabs = slices.Insert(services.Tabs, at, teakit.Tab{Label: name, Page: page, Description: "sync for " + name})
		}})
	for _, page := range pages {
		page.Hint = "↑/↓ move · space next · ← at top or esc/backspace column"
	}
	if err := (&teakit.ScreenStack{Screen: form(profiles), Home: hasHome}).Run(ctx); err != nil {
		return "", err
	}
	return strings.Join(changed(pages), ", "), nil
}

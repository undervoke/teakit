package main

import (
	"context"
	_ "embed"
	"strings"

	"github.com/undervoke/teakit"
)

//go:embed tabs.go
var tabsSource string

func demoTabs(ctx context.Context) (string, error) {
	general := &teakit.Rows{Rows: []teakit.Row{
		&teakit.ToggleRow{Option: teakit.Option{Label: "Theme", Keywords: "dark mode colors"}, Values: teakit.Texts("system", "light", "dark"), Current: "system"},
		setting("Font size", "14", "16", "12"),
	}}
	editor := &teakit.Rows{Rows: []teakit.Row{setting("Format on save", "off", "on"), setting("Auto-save", "manual", "after delay")}}
	extensions := &teakit.MultiSelect{
		Filter: true,
		Options: []teakit.Option{
			{Label: "Spell check"}, {Label: "Git blame"}, {Label: "Vim keys"},
			{Label: "Emacs keys"}, {Label: "Bracket colors"}, {Label: "Indent guides"},
		},
		Checked: []bool{true, false, false, false, false, false},
	}
	pages := []*teakit.Rows{general, editor}
	t := &teakit.Tabs{
		Filter: true,
		Title:  "Workspace settings",
		Tabs: []teakit.Tab{
			{Label: "General", Page: general},
			{Label: "Editor", Page: editor},
			{Label: "Extensions", Page: extensions},
		},
		Hint: "←/→ tab · ↓ in · / filter · esc back",
	}
	// The last tab lists what changed above the rows that apply it or
	// leave; which row applied it is where the page's cursor stays.
	apply := review("Apply workspace settings?", t.Changes,
		&teakit.SubmitRow{Option: teakit.Option{Label: "Apply"}},
		&teakit.SubmitRow{Option: teakit.Option{Label: "Apply and reload"}},
		&teakit.LeaveRow{Option: teakit.Option{Label: "Discard"}})
	t.Tabs = append(t.Tabs, teakit.Tab{Label: "Apply", Page: apply})
	for _, page := range pages {
		page.Hint = "↑/↓ move · space next · [/] tab · esc/backspace tabs"
	}
	extensions.Hint = "↑/↓ move · space/x check · / filter · [/] tab · esc/backspace tabs"
	if err := (&teakit.ScreenStack{Screen: form(t), Home: hasHome}).Run(ctx); err != nil {
		return "", err
	}
	changes := changed(pages)
	for i, option := range extensions.Options {
		if extensions.Checked[i] {
			changes = append(changes, option.Label)
		}
	}
	if apply.Cursor == 1 {
		changes = append(changes, "reload")
	}
	return strings.Join(changes, ", "), nil
}

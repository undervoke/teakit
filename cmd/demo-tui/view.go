package main

import (
	"context"
	_ "embed"
	"fmt"
	"strings"

	"github.com/undervoke/teakit"
)

//go:embed view.go
var viewSource string

func demoView(ctx context.Context) (string, error) {
	editor := &teakit.Rows{Rows: []teakit.Row{setting("Format on save", "off", "on"), setting("Word wrap", "off", "on")}}
	terminal := &teakit.Rows{Rows: []teakit.Row{setting("Login shell", "default", "bash", "zsh"), setting("Restore sessions", "on", "off")}}
	var applied []string
	last := "Nothing applied yet."
	// Each change applies at once, so the value it applies is the new
	// current one, and nothing stays to submit or to lose.
	apply := func(page *teakit.Rows) func(int) {
		return func(row int) {
			if row < 0 {
				return
			}
			r := page.Rows[row].(*teakit.ToggleRow)
			r.Current = page.Result()[row]
			last = fmt.Sprintf("Applied: %s is %s.", r.Label, r.Current)
			applied = append(applied, r.Label+" "+r.Current)
		}
	}
	for _, page := range []*teakit.Rows{editor, terminal} {
		page.OnChange = apply(page)
		page.Hint = "↑/↓ move · space change, applied at once · esc/backspace column"
	}
	// Without a Form around it, the column is a view: no Submit item, and
	// esc leaves without asking.
	v := &teakit.LeftTabs{
		Title: "Live settings",
		Body:  func(width int) string { return teakit.Wrap(last, width) },
		Hint:  "↑/↓ tab · space show/hide · enter in · esc leave",
		Sections: []teakit.Section{{Label: "Desktop tools", Tabs: []teakit.Tab{
			{Label: "Editor", Page: editor, Description: "formatting and wrapping"},
			{Label: "Terminal", Page: terminal, Description: "the shell and sessions"},
		}}},
	}
	// Esc leaves the view, its changes already applied; ctrl+c still
	// interrupts.
	if err := (&teakit.ScreenStack{Screen: v, Home: hasHome}).Run(ctx); err != nil && err != teakit.ErrLeave {
		return "", err
	}
	if len(applied) == 0 {
		return "nothing applied", nil
	}
	return "applied " + strings.Join(applied, ", "), nil
}

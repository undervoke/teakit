package main

import (
	"context"
	_ "embed"
	"fmt"
	"strings"

	"github.com/undervoke/teakit"
)

//go:embed split.go
var splitSource string

func demoSplit(ctx context.Context, border teakit.Border) (string, error) {
	tools := []string{"Shell", "Web search", "Web fetch", "Edit files"}
	rules := make([]*teakit.ToggleRow, len(tools))
	rows := make([]teakit.Row, len(tools))
	options := make([]teakit.Option, len(tools))
	for i, tool := range tools {
		rules[i] = &teakit.ToggleRow{Option: teakit.Option{Label: tool}, Values: teakit.Texts("ask", "allow", "deny")}
		rows[i] = rules[i]
		options[i] = teakit.Option{Label: tool}
	}
	enabled := &teakit.MultiSelect{Title: "Tools", Options: options, Checked: []bool{true, true, false, true}}
	// The tool draws its own Save row, where the split's form submits.
	save := &teakit.SubmitRow{Option: teakit.Option{Label: "Save", Before: []string{""}}}
	permissions := &teakit.Rows{Title: "Permissions", Rows: append(rows, save)}
	// A tool left unchecked keeps its rule, which cannot change until the
	// tool is checked again.
	disable := func() {
		for i, rule := range rules {
			rule.ReadOnly = ""
			if !enabled.Checked[i] {
				rule.ReadOnly = "tool off"
			}
		}
	}
	disable()
	s := &teakit.Split{
		Title:  "Agent tools",
		Left:   enabled,
		Right:  permissions,
		Border: border,
		OnChange: func(page int) {
			if page == 0 {
				disable()
			}
		},
		Hint: "tab other page · ↑/↓ move · space change · esc back",
	}
	enabled.Hint = "tab permissions · ↑/↓ move · space/x check · esc back"
	permissions.Hint = "tab tools · ↑/↓ move · space next value · enter on Save save · esc back"
	if err := (&teakit.ScreenStack{Screen: form(s), Home: hasHome}).Run(ctx); err != nil {
		return "", err
	}
	var parts []string
	for i, tool := range tools {
		if enabled.Checked[i] {
			parts = append(parts, fmt.Sprintf("%s %s", tool, permissions.Result()[i]))
		}
	}
	return strings.Join(parts, ", "), nil
}

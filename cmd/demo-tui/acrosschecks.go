package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/undervoke/teakit"
)

//go:embed acrosschecks.go
var acrossChecksSource string

func demoAcrossChecks(ctx context.Context) (string, error) {
	engines := []string{"Claude Code", "Codex", "Pi"}
	// Each tool names the engines that offer it; none means every engine.
	type tool struct {
		label   string
		engines []string
	}
	tools := []tool{
		{"Shell", nil},
		{"Web search", nil},
		{"Web fetch", nil},
		{"Plan mode", []string{"Claude Code"}},
		{"Subagents", []string{"Claude Code", "Pi"}},
		{"Sandbox", []string{"Codex"}},
	}
	options := make([]teakit.Option, len(tools))
	for i, t := range tools {
		options[i] = teakit.Option{Label: t.label}
	}
	options[2].Requires = []int{1} // fetching follows a search
	engineOptions := make([]teakit.Option, len(engines))
	for i, e := range engines {
		engineOptions[i] = teakit.Option{Label: e}
	}
	engine := &teakit.SelectField{Title: "Engine", Options: engineOptions, Pick: -1, Filter: true}
	toolField := &teakit.CheckField{
		Filter: true,
		Title:  "Tools", Options: options,
		// The engine narrows the tools, and unchecks those it lacks.
		Offers: func(i int) bool {
			p := engine.Pick
			return p < 0 || tools[i].engines == nil || slices.Contains(tools[i].engines, engines[p])
		},
		Accept: func(checked []bool) error {
			if !slices.Contains(checked, true) {
				return errors.New("Check at least one tool.")
			}
			return nil
		},
	}
	f := &teakit.Fieldset{
		Title:  "Add an agent",
		Fields: []teakit.FieldsetField{{Field: engine}, {Field: toolField}, {Field: &teakit.SubmitField{Label: "Submit"}}},
		Across: true,
		Hint:   "↑/↓ move · 1-9 pick · enter pick → · space/x check · a all · n clear · ←/→ field · / filter · esc back",
	}
	if err := (&teakit.ScreenStack{Screen: form(f), Home: hasHome}).Run(ctx); err != nil {
		return "", err
	}
	var checked []string
	for i, t := range tools {
		if toolField.Checked[i] {
			checked = append(checked, t.label)
		}
	}
	return fmt.Sprintf("%s · %s", engines[engine.Pick], strings.Join(checked, ", ")), nil
}

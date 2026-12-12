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

//go:embed laneschecks.go
var lanesChecksSource string

func demoLanesChecks(ctx context.Context) (string, error) {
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
	l := &teakit.Lanes{
		Title:      "Add an agent",
		Hint:       "home/end or tab lanes · 1-9 pick · enter pick → · space check · a all · n clear · esc back",
		SearchHint: "type to narrow · enter/↓ to the tools · esc clear",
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
	l.Lanes = []teakit.Lane{
		{Title: "Engine", Options: engineOptions, Pick: -1},
		{
			Title: "Tools", Kind: teakit.CheckLane, Options: options, Search: "Search tools",
			// The engine narrows the tools, and unchecks those it lacks.
			Shows: func(i int) bool {
				p := l.Lanes[0].Pick
				return p < 0 || tools[i].engines == nil || slices.Contains(tools[i].engines, engines[p])
			},
			Accept: func(checked []bool) error {
				if !slices.Contains(checked, true) {
					return errors.New("Check at least one tool.")
				}
				return nil
			},
		},
	}
	if err := (&teakit.Step{Screen: l, Back: true}).Run(ctx); err != nil {
		return "", err
	}
	var checked []string
	for i, t := range tools {
		if l.Lanes[1].Checked[i] {
			checked = append(checked, t.label)
		}
	}
	return fmt.Sprintf("%s · %s", engines[l.Lanes[0].Pick], strings.Join(checked, ", ")), nil
}

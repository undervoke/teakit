package main

import (
	"context"
	"fmt"

	"github.com/undervoke/teakit"
)

func demoSequence(ctx context.Context, border teakit.Border) (string, error) {
	var files []teakit.DiffFile
	for _, e := range diffExamples {
		files = append(files, e.files...)
	}
	apply := &teakit.Select{
		Title: "Apply the update?",
		Body:  func(width int) string { return teakit.Wrap(fmt.Sprintf("%d files change.", len(files)), width) },
		Options: []teakit.Option{
			{Label: "Apply", Form: teakit.Submit},
			{Label: "Cancel", Form: teakit.Back},
		},
		Hint: "↑/↓ move · enter choose · esc changes",
	}
	s := &teakit.Sequence{
		First: &teakit.ScrollViewer{
			Title:   "Changes",
			Content: teakit.Diff(files),
			Hint:    "↑/↓ scroll · ←/→ file · enter apply · esc back",
		},
		Next:   apply,
		Border: border,
	}
	if err := (&teakit.ScreenStack{Screen: form(s), Home: hasHome}).Run(ctx); err != nil {
		return "", err
	}
	return fmt.Sprintf("changed files: %d", len(files)), nil
}

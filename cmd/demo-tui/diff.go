package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"slices"

	"github.com/undervoke/teakit"
)

//go:embed diff.go
var diffSource string

func demoDiff(ctx context.Context) (string, error) {
	pick := &teakit.MultiSelect{
		Title: "Update what?",
		Accept: func(checked []bool) error {
			if !slices.Contains(checked, true) {
				return errors.New("Check at least one.")
			}
			return nil
		},
		Hint: "space/x check · enter review · esc back",
	}
	for _, e := range diffExamples {
		pick.Options = append(pick.Options, teakit.Option{Label: e.name})
		pick.Checked = append(pick.Checked, true)
	}
	for {
		if err := (&teakit.ScreenStack{Screen: pick, Home: hasHome}).Run(ctx); err != nil {
			return "", err
		}
		var files []teakit.DiffFile
		for i, e := range diffExamples {
			if pick.Checked[i] {
				files = append(files, e.files...)
			}
		}
		review := &teakit.ScrollViewer{
			Title:   "Review the update",
			Content: teakit.Diff(files),
			Hint:    "↑/↓ scroll · pgup/pgdn page · ←/→ file · enter apply · esc back",
		}
		err := (&teakit.ScreenStack{Screen: review, Back: true, Home: hasHome}).Run(ctx)
		if !errors.Is(err, teakit.ErrBack) {
			return fmt.Sprintf("changed files: %d", len(files)), err
		}
	}
}

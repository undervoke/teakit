package main

import (
	"context"
	_ "embed"
	"errors"
	"strings"

	"github.com/undervoke/teakit"
)

//go:embed selectsearch.go
var selectSearchSource string

func demoSelectSearch(ctx context.Context) (string, error) {
	europe := &teakit.Group{Label: "Europe"}
	asia := &teakit.Group{Label: "Asia"}
	america := &teakit.Group{Label: "America"}
	s := &teakit.Select{
		Filter: true,
		Title:  "Which time zone?",
		Options: []teakit.Option{
			{Label: "London", Group: europe, Keywords: "gmt uk"},
			{Label: "Berlin", Group: europe, Keywords: "cet germany"},
			{Label: "Lisbon", Group: europe, Keywords: "wet portugal"},
			{Label: "Seoul", Group: asia, Keywords: "kst korea"},
			{Label: "Tokyo", Group: asia, Keywords: "jst japan"},
			{Label: "Singapore", Group: asia, Keywords: "sgt"},
			{Label: "New York", Group: america, Keywords: "est usa"},
			{Label: "Los Angeles", Group: america, Keywords: "pst usa"},
			{}, // the input takes the last one's place, and the filter leaves it
		},
		Hint: "↑/↓ move · 1-9 choose · enter choose · / filter · esc back",
		Input: &teakit.Input{
			Placeholder: "another zone, such as Asia/Seoul",
			Accept: func(text string) error {
				if !strings.Contains(text, "/") {
					return errors.New("Enter an area and a city, such as Asia/Seoul.")
				}
				return nil
			},
		},
		InputHint: "type a zone · enter choose · ↑/↓ move · esc back",
	}
	if err := (&teakit.ScreenStack{Screen: s, Home: hasHome}).Run(ctx); err != nil {
		return "", err
	}
	if s.Cursor == len(s.Options)-1 {
		return s.Input.Value, nil
	}
	return s.Options[s.Cursor].Label, nil
}

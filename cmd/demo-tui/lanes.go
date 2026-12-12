package main

import (
	"context"
	_ "embed"
	"fmt"
	"slices"

	"github.com/undervoke/teakit"
)

//go:embed lanes.go
var lanesSource string

// offer is a model that a provider offers, with its variants; none means the
// provider lists no variants.
type offer struct {
	provider, model string
	variants        []string
}

var catalog = []offer{
	{"anthropic", "claude-opus-4-5", []string{"low", "medium", "high"}},
	{"anthropic", "claude-sonnet-4-5", []string{"low", "medium", "high"}},
	{"anthropic", "claude-haiku-4-5", nil},
	{"openai", "gpt-5.1", []string{"minimal", "low", "medium", "high"}},
	{"openai", "gpt-5.1-codex", []string{"low", "medium", "high", "xhigh"}},
	{"openrouter", "claude-opus-4-5", []string{"low", "medium", "high"}},
	{"openrouter", "gpt-5.1", []string{"low", "medium", "high"}},
	{"openrouter", "glm-4.6", nil},
	{"commandcode", "glm-4.6", nil},
	{"commandcode", "kimi-k2", nil},
}

// defaultVariants stand in where a provider lists none, and for a model typed
// as it is.
var defaultVariants = []string{"low", "medium", "high", "xhigh", "max"}

func demoLanes(ctx context.Context, submit string) (string, error) {
	var providers, models []string
	for _, o := range catalog {
		if !slices.Contains(providers, o.provider) {
			providers = append(providers, o.provider)
		}
		if !slices.Contains(models, o.model) {
			models = append(models, o.model)
		}
	}
	variants := []string{"minimal", "low", "medium", "high", "xhigh", "max"}
	options := func(labels []string) []teakit.Option {
		out := make([]teakit.Option, len(labels))
		for i, label := range labels {
			out[i] = teakit.Option{Label: label}
		}
		return out
	}
	l := &teakit.Lanes{
		Title:      "Add a profile",
		Submit:     submit,
		Hint:       "home/end or tab lanes · 1-9 or enter pick → · space pick or undo · / search · esc back",
		SearchHint: "type to narrow · enter/↓ to the models · esc clear",
	}
	picked := func(lane int, labels []string) string {
		if p := l.Lanes[lane].Pick; p >= 0 {
			return labels[p]
		}
		return l.Lanes[lane].Text
	}
	// offers lists what the catalog offers for a provider and a model, either
	// of which may be "" for any; a model it does not list was typed.
	offers := func(provider, model string) []string {
		if model != "" && !slices.Contains(models, model) {
			return defaultVariants
		}
		var out []string
		for _, o := range catalog {
			if (provider == "" || o.provider == provider) && (model == "" || o.model == model) {
				vs := o.variants
				if vs == nil {
					vs = defaultVariants
				}
				out = append(out, vs...)
			}
		}
		return out
	}
	sells := func(provider, model string) bool {
		return slices.ContainsFunc(catalog, func(o offer) bool { return o.provider == provider && o.model == model })
	}
	l.Lanes = []teakit.Lane{
		{
			Title: "Provider", Options: options(providers), Pick: -1,
			// A model narrows the providers to those that offer it.
			Shows: func(i int) bool {
				m := picked(1, models)
				return m == "" || !slices.Contains(models, m) || sells(providers[i], m)
			},
		},
		{
			Title: "Model", Options: options(models), Pick: -1,
			Search: "Search models", Typed: "as typed",
			// A provider narrows the models to its own.
			Shows: func(j int) bool {
				p := picked(0, providers)
				return p == "" || sells(p, models[j])
			},
		},
		{
			Title: "Variant", Options: options(variants), Pick: -1,
			// The provider and the model narrow the variants; a variant
			// narrows neither.
			Shows: func(k int) bool {
				return slices.Contains(offers(picked(0, providers), picked(1, models)), variants[k])
			},
		},
	}
	if err := (&teakit.Step{Screen: l, Back: true}).Run(ctx); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s · %s · %s", picked(0, providers), picked(1, models), picked(2, variants)), nil
}

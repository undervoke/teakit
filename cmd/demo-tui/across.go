package main

import (
	"context"
	_ "embed"
	"fmt"
	"slices"

	"github.com/undervoke/teakit"
)

//go:embed across.go
var acrossSource string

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

func demoAcross(ctx context.Context, border teakit.Border) (string, error) {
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
	provider := &teakit.SelectField{Title: "Provider", Options: options(providers), Pick: -1, Filter: true}
	model := &teakit.SelectField{Title: "Model", Options: options(models), Pick: -1, Typed: "as typed"}
	variant := &teakit.SelectField{Title: "Variant", Options: options(variants), Pick: -1, Filter: true}
	picked := func(f *teakit.SelectField) string {
		if f.Pick >= 0 {
			return f.Options[f.Pick].Label
		}
		return f.Text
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
	// A model narrows the providers to those that offer it.
	provider.Offers = func(i int) bool {
		m := picked(model)
		return m == "" || !slices.Contains(models, m) || sells(providers[i], m)
	}
	// A provider narrows the models to its own.
	model.Offers = func(j int) bool {
		p := picked(provider)
		return p == "" || sells(p, models[j])
	}
	// The provider and the model narrow the variants; a variant narrows
	// neither.
	variant.Offers = func(k int) bool {
		return slices.Contains(offers(picked(provider), picked(model)), variants[k])
	}
	f := &teakit.Fieldset{
		Title:  "Add a profile",
		Fields: []teakit.FieldsetField{{Field: provider}, {Field: model}, {Field: variant}, {Field: &teakit.SubmitField{Label: "Submit"}}},
		Across: true,
		Border: border,
		Hint:   "↑/↓ move · 1-9 pick · enter pick → · space pick or undo · ←/→ field · / filter · esc back",
	}
	if err := (&teakit.ScreenStack{Screen: form(f), Home: hasHome}).Run(ctx); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s · %s · %s", picked(provider), picked(model), picked(variant)), nil
}

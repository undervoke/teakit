package teakit

import (
	"slices"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// TestRowsKeepUntouched catches settling that treats a prerequisite off from
// the start like one being turned off, so that opening and submitting moves a
// row the user never touched to an off value, and the tool removes what they
// did not pick. Delete it with Rows.settle.
func TestRowsKeepUntouched(t *testing.T) {
	c := &Rows{Rows: []Row{
		&ToggleRow{Option: Option{Label: "Editor"}, Values: []string{"installed", "remove"}, Current: "remove", Off: []string{"remove"}},
		&ToggleRow{Option: Option{Label: "Key map", Requires: []int{0}}, Values: []string{"applied", "remove"}, Current: "applied", Off: []string{"remove"}},
	}}
	m := NewStepModel(&Step{Screen: c})
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if got := c.Result(); !m.Done() || !slices.Equal(got, []string{"remove", "applied"}) {
		t.Fatalf("submitted %v", got)
	}
}

// TestOnChangeSettles catches a path that runs OnChange without settling the
// rows again, so that a value OnChange picks for another row, such as the
// primary role it moves away, never reaches Result, and the tool saves what
// the screen did not show. Delete it with OnChange.
func TestOnChangeSettles(t *testing.T) {
	c := &Rows{Rows: []Row{
		&ToggleRow{Option: Option{Label: "Main"}, Values: []string{"primary", "fallback"}},
		&ToggleRow{Option: Option{Label: "Spare"}, Values: []string{"primary", "fallback"}},
	}}
	// One model is primary.
	c.OnChange = func(int) {
		c.Picked[1] = map[string]string{"primary": "fallback", "fallback": "primary"}[c.Result()[0]]
	}
	m := NewStepModel(&Step{Screen: c})
	if got := c.Result(); !slices.Equal(got, []string{"primary", "fallback"}) {
		t.Fatalf("shown first %v", got)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	if got := c.Result(); !slices.Equal(got, []string{"fallback", "primary"}) {
		t.Fatalf("after space %v", got)
	}
}

package teakit

import (
	"slices"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// TestChoicesKeepRowsUntouched catches settling that treats a prerequisite off
// from the start like one being turned off, so that opening and submitting
// moves a row the user never touched to an off value, and the tool removes
// what they did not choose. Delete it with Choices.settle.
func TestChoicesKeepRowsUntouched(t *testing.T) {
	c := &Choices{Rows: []ChoiceRow{
		{Option: Option{Label: "Editor"}, Values: []string{"installed", "remove"}, Current: "remove", Off: []string{"remove"}},
		{Option: Option{Label: "Key map", Requires: []int{0}}, Values: []string{"applied", "remove"}, Current: "applied", Off: []string{"remove"}},
	}}
	m := NewStepModel(&Step{Screen: c})
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if got := c.Result(); !m.Done() || !slices.Equal(got, []string{"remove", "applied"}) {
		t.Fatalf("submitted %v", got)
	}
}

// TestHeldEnterKeepsConfirmation catches a confirmation key path that loses
// IsRepeat, so that holding Enter submits changes the user has not reviewed.
// Delete it with the confirmation.
func TestHeldEnterKeepsConfirmation(t *testing.T) {
	c := &Choices{
		Rows:    []ChoiceRow{{Option: Option{Label: "Editor"}, Values: []string{"installed", "remove"}}},
		Confirm: func([]string) (Confirmation, error) { return Confirmation{Title: "Apply?"}, nil },
	}
	m := NewStepModel(&Step{Screen: c})
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter, IsRepeat: true})
	if m.Done() {
		t.Fatal("went on")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if !m.Done() {
		t.Fatal("stayed")
	}
}

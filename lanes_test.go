package teakit

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

// TestLanesUndoPickNoLongerOffered catches a pick that stays after a pick in
// another lane stops offering it, so that the screen answers with a
// combination the tool never offers, such as a variant the model lacks.
// Delete it with Lane.Shows.
func TestLanesUndoPickNoLongerOffered(t *testing.T) {
	l := &Lanes{}
	l.Lanes = []Lane{
		{Title: "Model", Options: []Option{{Label: "small"}, {Label: "large"}}, Pick: -1},
		{Title: "Variant", Options: []Option{{Label: "max"}, {Label: "low"}}, Pick: -1,
			Shows: func(i int) bool { return l.Lanes[0].Pick != 0 || i == 1 }},
	}
	m := NewStepModel(&Step{Screen: l})
	m.Update(tea.KeyPressMsg{Code: tea.KeyLeft})  // to Variant
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter}) // max, then on to Model
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter}) // small, which lacks max
	if m.Done() || l.Lanes[1].Pick != -1 {
		t.Fatalf("done = %v, variant = %d", m.Done(), l.Lanes[1].Pick)
	}
}

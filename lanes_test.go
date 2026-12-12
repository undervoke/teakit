package teakit

import (
	"slices"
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

// TestLanesEnterAnswersOnlyPastPickableLanes catches an enter that answers
// from a lane while a lane right of it still has something to pick, so that
// the tool takes an answer the user never reviewed in the later lanes, and an
// enter that waits on a lane narrowed to nothing. Delete it with the answer
// rule of Lanes.
func TestLanesEnterAnswersOnlyPastPickableLanes(t *testing.T) {
	l := &Lanes{}
	l.Lanes = []Lane{
		{Title: "Engine", Options: []Option{{Label: "a"}, {Label: "b"}}, Pick: -1},
		{Title: "Tools", Kind: CheckLane, Options: []Option{{Label: "shell"}}, Checked: []bool{true}},
		{Title: "Extra", Options: []Option{{Label: "x"}}, Pick: -1,
			Shows: func(int) bool { return l.Lanes[0].Pick == 1 }},
	}
	m := NewStepModel(&Step{Screen: l})
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter}) // picks a, every lane satisfied
	if m.Done() || l.active != 1 {
		t.Fatalf("done = %v, active = %d after enter in the first lane", m.Done(), l.active)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter}) // Extra offers nothing after a
	if !m.Done() {
		t.Fatal("stayed after enter in the last lane with something to pick")
	}
}

// TestLanesOrderFollowsChecks catches a change of checks that leaves Order as
// it was, so that the tool keeps, in its order, an option the user unchecked
// with its prerequisite. Delete it with Lane.Order.
func TestLanesOrderFollowsChecks(t *testing.T) {
	l := &Lanes{Lanes: []Lane{
		{Title: "Order", Kind: OrderLane, Pool: 1},
		{Title: "Pool", Kind: CheckLane, Options: []Option{{Label: "base"}, {Label: "plugin", Requires: []int{0}}}},
	}}
	m := NewStepModel(&Step{Screen: l})
	m.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	m.Update(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}) // plugin, with base
	if got := l.Lanes[1].Order; !slices.Equal(got, []int{0, 1}) {
		t.Fatalf("order after checking plugin = %v", got)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	m.Update(tea.KeyPressMsg{Code: 'd', Text: "d"}) // base, and plugin with it
	if got := l.Lanes[1].Order; len(got) != 0 || slices.Contains(l.Lanes[1].Checked, true) {
		t.Fatalf("order = %v, checked = %v after removing base", got, l.Lanes[1].Checked)
	}
}

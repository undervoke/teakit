package teakit

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// TestSearchKeepsHiddenChangesInConfirmation catches a confirmation that
// lists rows through the tree a search narrowed, so that a change the search
// hides is submitted without being listed. Delete it with the search box.
func TestSearchKeepsHiddenChangesInConfirmation(t *testing.T) {
	c := &Choices{Rows: []ChoiceRow{
		{Option: Option{Label: "Theme"}, Values: []string{"light", "dark"}},
		{Option: Option{Label: "Font"}, Values: []string{"mono", "sans"}},
	}}
	tabs := &Tabs{
		Tabs:    []Tab{{Label: "General", Page: c}},
		Search:  "Search",
		Confirm: func() (Confirmation, error) { return Confirmation{Title: "Apply?"}, nil },
	}
	m := NewStepModel(&Step{Screen: tabs})
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	m.Update(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	m.Update(tea.KeyPressMsg{Code: '/', Text: "/"})
	for _, r := range "theme" {
		m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if tabs.review == nil {
		t.Fatal("no confirmation")
	}
	if lines := strings.Join(tabs.review.lines(80), "\n"); !strings.Contains(lines, "Font") {
		t.Fatalf("confirmation lists:\n%s", lines)
	}
}

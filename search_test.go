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
	c := &Rows{Rows: []Row{
		&ToggleRow{Option: Option{Label: "Theme"}, Values: []string{"light", "dark"}},
		&ToggleRow{Option: Option{Label: "Font"}, Values: []string{"mono", "sans"}},
	}}
	tabs := &Tabs{
		Tabs:    []Tab{{Label: "General", Page: c}},
		Search:  "Search",
		Submit:  "Submit",
		Confirm: func() Confirmation { return Confirmation{Title: "Apply?"} },
	}
	m := NewStepModel(&Step{Screen: tabs})
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	m.Update(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	m.Update(tea.KeyPressMsg{Code: '/', Text: "/"})
	for _, r := range "theme" {
		m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m.Update(tea.KeyPressMsg{Code: ']', Text: "]"})
	if tabs.shelf().page() != nil {
		t.Fatal("not at the submit tab")
	}
	if lines := strings.Join(tabs.shelf().previewLines(80), "\n"); !strings.Contains(lines, "Font") {
		t.Fatalf("confirmation lists:\n%s", lines)
	}
}

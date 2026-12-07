package teakit

import (
	"slices"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// TestActionTabStartsAddedPages catches a container that shows a tab added
// by an action tab's Answered without starting its page, so that a form
// there reads answers it never took and leaving panics. Delete it with
// Tab.Answered.
func TestActionTabStartsAddedPages(t *testing.T) {
	added := &Form{Fields: []FormField{{Field: &InputField{Title: "Name"}}, {Field: &InputField{Title: "Note"}}}}
	pick := &Select{Options: []Option{{Label: "one"}}}
	tabs := &LeftTabs{Sections: []Section{{Tabs: []Tab{{Label: "Add…", Opens: func() Screen { return pick }}}}}}
	tabs.Sections[0].Tabs[0].Answered = func() {
		tabs.Sections[0].Tabs = slices.Insert(tabs.Sections[0].Tabs, 0, Tab{Label: "one", Page: added})
	}
	m := NewStepModel(&Step{Screen: tabs})
	m.Init()
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if tabs.Active != 0 || len(tabs.Sections[0].Tabs) != 2 {
		t.Fatalf("Active = %d with %d tabs, want the added tab", tabs.Active, len(tabs.Sections[0].Tabs))
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if !m.Done() {
		t.Fatal("stayed after esc")
	}
}

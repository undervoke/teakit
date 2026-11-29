package teakit

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

// TestSharedKeyRefusesSubmission catches a submission path that skips the
// check for rows that hold the same key, on one page or across the pages of a
// container, so that the tool binds one key to two actions. Delete it with
// key rows.
func TestSharedKeyRefusesSubmission(t *testing.T) {
	row := func(label string) ChoiceRow {
		return ChoiceRow{Option: Option{Label: label}, Key: true, Current: "ctrl+option+t"}
	}
	for name, screen := range map[string]Screen{
		"page":      &Choices{Rows: []ChoiceRow{row("Terminal"), row("Browser")}},
		"container": &Tabs{Tabs: []Tab{{Label: "A", Page: &Choices{Rows: []ChoiceRow{row("Terminal")}}}, {Label: "B", Page: &Choices{Rows: []ChoiceRow{row("Browser")}}}}},
	} {
		m := NewStepModel(&Step{Screen: screen})
		m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		if m.Done() {
			t.Errorf("%s: submitted one key for two rows", name)
		}
	}
}

// TestTypedKeyNeedsModifier catches entry that takes a key without asking
// whether it types a character, so that the tool binds a plain letter and
// the user can no longer type it. SSH_TTY keeps the window from opening.
// Delete it with key rows.
func TestTypedKeyNeedsModifier(t *testing.T) {
	t.Setenv("SSH_TTY", "/dev/ttys000")
	c := &Choices{Rows: []ChoiceRow{{Option: Option{Label: "Terminal"}, Key: true}}}
	m := NewStepModel(&Step{Screen: c})
	for _, msg := range []tea.KeyPressMsg{{Code: tea.KeySpace, Text: " "}, {Code: 'x', Text: "x"}, {Code: tea.KeyEnter}} {
		m.Update(msg)
	}
	if got := c.Result()[0]; got != "" {
		t.Fatalf("took %q", got)
	}
}

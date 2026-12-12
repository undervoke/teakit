package teakit

import (
	"context"
	"errors"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// TestSubmitTabWaitsForReview catches a submit tab whose Submit answers
// while its background review still runs, so that values go out unreviewed,
// such as past a dry run that would refuse them. Delete it with Review.
func TestSubmitTabWaitsForReview(t *testing.T) {
	release := make(chan struct{})
	tabs := &Tabs{
		Tabs:   []Tab{{Label: "General", Page: &Rows{Rows: []Row{&ToggleRow{Option: Option{Label: "Theme"}, Values: []string{"light", "dark"}}}}}},
		Submit: "Apply",
		Active: 1,
		Review: func(context.Context) (Confirmation, error) {
			<-release
			return Confirmation{}, nil
		},
	}
	m := NewStepModel(&Step{Screen: tabs})
	cmd := m.Init()
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.Done() {
		t.Fatal("submitted before the review finished")
	}
	close(release)
	for _, msg := range run(cmd) {
		m.Update(msg)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if !m.Done() {
		t.Fatal("stayed after the review finished")
	}
}

// run runs cmd and the commands of its batches, and returns their messages.
func run(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	msg := cmd()
	if batch, ok := msg.(tea.BatchMsg); ok {
		var msgs []tea.Msg
		for _, c := range batch {
			msgs = append(msgs, run(c)...)
		}
		return msgs
	}
	return []tea.Msg{msg}
}

// TestSubmitItemChecksForms catches a container submission that skips the
// checks of a Form page whose field was left without locking, so that a
// refused answer goes out, such as text a tool then reads as 0. Delete it
// with Form.
func TestSubmitItemChecksForms(t *testing.T) {
	field := &InputField{Input: Input{Value: "x", Accept: func(text string) error {
		if text == "x" {
			return errors.New("refused")
		}
		return nil
	}}}
	form := &Form{Fields: []FormField{{Field: field}, {Field: &InputField{}}}}
	tabs := &LeftTabs{Sections: []Section{{Tabs: []Tab{{Label: "General", Page: form}}}}, Submit: "Save", Active: 1}
	m := NewStepModel(&Step{Screen: tabs})
	m.Init()
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.Done() {
		t.Fatal("submitted a refused answer")
	}
	if tabs.Active != 0 {
		t.Fatalf("Active = %d, want the form's tab", tabs.Active)
	}
}

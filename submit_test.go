package teakit

import (
	"context"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// TestSubmitTabWaitsForReview catches a submit tab whose Submit answers
// while its background review still runs, so that values go out unreviewed,
// such as past a dry run that would refuse them. Delete it with Review.
func TestSubmitTabWaitsForReview(t *testing.T) {
	release := make(chan struct{})
	tabs := &Tabs{
		Tabs:   []Tab{{Label: "General", Page: &Choices{Rows: []ChoiceRow{{Option: Option{Label: "Theme"}, Values: []string{"light", "dark"}}}}}},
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

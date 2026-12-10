package teakit

import (
	"context"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
)

// preview is the confirmation that the submit tab shows in place.
type preview struct {
	conf   Confirmation
	err    error
	ready  bool
	values string             // what the pages held when it began
	cancel context.CancelFunc // ends a review while it runs
	spin   spinner.Model
	top    int // the first line shown, when they do not all fit
}

// previewDone ends the review of p.
type previewDone struct {
	p    *preview
	conf Confirmation
	err  error
}

// held returns what page p holds, to tell when a preview is out of date.
func held(p Page) string {
	var parts []string
	switch p := p.(type) {
	case *Choices:
		parts = p.value
	case *MultiSelect:
		parts = []string{fmt.Sprint(p.Checked)}
	case *Form:
		for _, f := range p.Fields {
			parts = append(parts, f.Field.held())
		}
	case container:
		for _, tab := range p.shelf().tabs {
			parts = append(parts, held(tab.Page))
		}
	}
	return strings.Join(parts, "\x1f")
}

// refresh keeps the preview of each submit entry below current: while the
// entry is shown it confirms again once the values differ from what the last
// preview saw, in the background with Review, and away from the entry it
// stops a running review.
func (s shelf) refresh() tea.Cmd {
	shown := map[*deck]bool{}
	for _, level := range s.path() {
		shown[level.deck] = true
	}
	var cmds []tea.Cmd
	for _, c := range s.containers() {
		cmds = append(cmds, c.refreshEntry(shown[c.deck]))
	}
	return tea.Batch(cmds...)
}

func (s shelf) refreshEntry(shown bool) tea.Cmd {
	if s.submit == "" || s.confirm == nil && s.examine == nil {
		return nil
	}
	p := s.preview
	if s.page() != nil || !shown {
		if p != nil && !p.ready {
			p.cancel()
			s.preview = nil
		}
		return nil
	}
	var parts []string
	for _, tab := range s.tabs {
		parts = append(parts, held(tab.Page))
	}
	values := strings.Join(parts, "\x1e")
	if p != nil && p.values == values {
		return nil
	}
	if p != nil && p.cancel != nil {
		p.cancel()
	}
	p = &preview{values: values}
	s.preview = p
	if s.examine == nil {
		p.conf, p.err = s.confirm()
		p.ready = true
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	p.cancel = cancel
	p.spin = spinner.New(spinner.WithSpinner(spinner.MiniDot))
	examine := s.examine
	return tea.Batch(func() tea.Msg {
		conf, err := examine(ctx)
		return previewDone{p, conf, err}
	}, p.spin.Tick)
}

// settlePreview takes a review's result or a spinner tick for the submit
// entry of any container below, and reports whether msg was one.
func (s shelf) settlePreview(msg tea.Msg) (tea.Cmd, bool) {
	if done, ok := msg.(previewDone); ok {
		for _, c := range s.containers() {
			if p := c.preview; p == done.p {
				p.conf, p.err, p.ready = done.conf, done.err, true
				p.cancel()
			}
		}
		return nil, true
	}
	tick, ok := msg.(spinner.TickMsg)
	if !ok {
		return nil, false
	}
	for _, c := range s.containers() {
		if p := c.preview; p != nil && !p.ready && tick.ID == p.spin.ID() {
			var cmd tea.Cmd
			p.spin, cmd = p.spin.Update(tick)
			return cmd, true
		}
	}
	return nil, false
}

// stopPreview ends the running reviews below, as the screen goes.
func (s shelf) stopPreview() {
	for _, c := range s.containers() {
		if p := c.preview; p != nil && !p.ready {
			p.cancel()
		}
	}
}

// submitted reports whether the submit tab's Submit may answer, and why not
// when it may not.
func (s shelf) submitted() bool {
	p := s.preview
	switch {
	case p == nil || !p.ready:
		s.message = message{Warning, "Wait for the review to finish."}
		return false
	case p.err != nil:
		s.message = message{Error, p.err.Error()}
		return false
	}
	return true
}

// previewLines draws the preview cells wide: its title over the changes,
// the review while it runs, or why it failed.
func (s shelf) previewLines(width int) []string {
	p := s.preview
	if p == nil {
		return nil
	}
	var lines []string
	switch {
	case !p.ready:
		return []string{p.spin.View() + " " + Muted.Render("Reviewing changes…")}
	case p.err != nil:
		return strings.Split(Error.Render(Wrap(p.err.Error(), width)), "\n")
	case p.conf.Title != "":
		lines = append(strings.Split(Header.Render(Wrap(p.conf.Title, width)), "\n"), "")
	}
	v := review{Confirmation: p.conf, pages: s.reviewPages(nil)}
	return append(lines, v.lines(width)...)
}

// submitBlock lays out the submit entry in room rows: the preview over the
// action rows of a submit tab, or alone beside a column. When the
// preview does not fit, its lines scroll and the last one shown counts
// those below.
func (s shelf) submitBlock(width, room int, focus bool) frame {
	var buttons []string
	if !s.left {
		for k, a := range s.actions {
			label := a.Label
			if !a.Cancel && s.preview != nil && !s.preview.ready {
				label = Muted.Render(label)
			}
			if focus && s.pick == k {
				buttons = append(buttons, Focus.Render("❯ ")+label)
			} else {
				buttons = append(buttons, "  "+label)
			}
		}
	}
	lines := s.previewLines(width)
	if len(lines) > 0 && len(buttons) > 0 {
		lines = append(lines, "")
	}
	if room < 0 || len(lines)+len(buttons) <= room {
		rows := append(lines, buttons...)
		return frame{items: paneRows{all: rows}, room: len(rows)}
	}
	if room < len(buttons)+1 {
		from := min(s.pick, len(buttons)-room)
		rows := buttons[max(from, 0) : max(from, 0)+min(room, len(buttons))]
		return frame{items: paneRows{all: rows}, room: len(rows)}
	}
	list := room - len(buttons)
	top := 0
	if p := s.preview; p != nil {
		p.top = max(min(p.top, len(lines)-list), 0)
		top = p.top
	}
	shown := append([]string(nil), lines[top:top+list]...)
	if rest := len(lines) - top - list; rest > 0 && list >= 2 {
		shown[list-1] = Muted.Render(fmt.Sprintf("  ↓ %d more lines", rest+1))
	}
	rows := append(shown, buttons...)
	return frame{items: paneRows{all: rows}, room: len(rows)}
}

package teakit

import (
	"context"
	"errors"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
)

// WaitStep shows a spinner beside its title while Work runs, and completes
// once Work returns nil. An error from Work replaces the spinner with the
// error, and the step stays until Esc. Esc cancels Work's context and goes
// back. In a Form, the step runs Work each time it shows, and going back
// from the step after it passes over it. Use it as a Form's step or a
// ScreenStack's Screen.
type WaitStep struct {
	Title string
	// Body is the explanation under the title; nil for none.
	Body func(width int) string
	Hint string
	// Work is what the step waits for. It runs in the background and should
	// stop once its context ends.
	Work func(ctx context.Context) error

	blankScreen
	spin   spinner.Model
	state  waitState
	err    error
	run    int // counts the runs, so that a run stopped earlier is ignored
	cancel context.CancelFunc
}

type waitState int

const (
	waitIdle waitState = iota
	waitRunning
	waitFailed
	waitDone
)

// waitStepDone ends run of the wait step from.
type waitStepDone struct {
	from *WaitStep
	run  int
	err  error
}

func (w *WaitStep) start() {
	w.stop()
	w.spin, w.state, w.err = spinner.New(spinner.WithSpinner(spinner.MiniDot)), waitIdle, nil
}

// begin runs Work again.
func (w *WaitStep) begin() tea.Cmd {
	w.stop()
	ctx, cancel := context.WithCancel(context.Background())
	w.cancel, w.state, w.err = cancel, waitRunning, nil
	run, work := w.run, w.Work
	return tea.Batch(func() tea.Msg { return waitStepDone{w, run, work(ctx)} }, w.spin.Tick)
}

// stop cancels the run, whose result is then ignored.
func (w *WaitStep) stop() {
	w.release()
	if w.state == waitRunning {
		w.state = waitIdle
	}
	w.run++
}

// release ends the context of the run.
func (w *WaitStep) release() {
	if w.cancel != nil {
		w.cancel()
		w.cancel = nil
	}
}

// passing reports that the step runs each time it shows, so that going back
// passes over it.
func (w *WaitStep) passing() bool { return true }

func (w *WaitStep) deliver(msg tea.Msg) (outcome, tea.Cmd, bool) {
	switch msg := msg.(type) {
	case spinner.TickMsg:
		if msg.ID != w.spin.ID() {
			return kept, nil, false
		}
		if w.state != waitRunning {
			return kept, nil, true
		}
		var cmd tea.Cmd
		w.spin, cmd = w.spin.Update(msg)
		return kept, cmd, true
	case waitStepDone:
		if msg.from != w {
			return kept, nil, false
		}
		if msg.run != w.run {
			return kept, nil, true
		}
		w.release()
		if w.err = msg.err; w.err != nil {
			w.state = waitFailed
			return kept, nil, true
		}
		w.state = waitDone
		return completed, nil, true
	}
	return kept, nil, false
}

// returned picks the step up again once a leave question the user stayed
// on closes over it: it completes if Work ended while covered, and runs Work
// again if Esc, which asked the question, stopped it.
func (w *WaitStep) returned() tea.Cmd {
	switch w.state {
	case waitDone:
		done := waitStepDone{from: w, run: w.run}
		return func() tea.Msg { return done }
	case waitIdle:
		return w.begin()
	}
	return nil
}

func (w *WaitStep) press(msg tea.KeyPressMsg, e edges, _ func() int) (outcome, tea.Cmd) {
	out := paneEdge(msg.String(), e)
	if out == outEsc {
		w.stop()
	}
	return out, nil
}

func (w *WaitStep) items(int, bool) paneRows     { return paneRows{} }
func (w *WaitStep) edit(tea.Msg) tea.Cmd         { return nil }
func (w *WaitStep) entering() bool               { return false }
func (w *WaitStep) loses() bool                  { return false }
func (w *WaitStep) accepted() bool               { return true }
func (w *WaitStep) reviewed(*Group) []reviewPage { return nil }
func (w *WaitStep) resize(int)                   {}

func (w *WaitStep) chrome() chrome {
	c := chrome{title: w.Title, body: w.Body, hint: w.Hint}
	switch w.state {
	case waitRunning:
		c.prefix = w.spin.View() + " "
	case waitFailed:
		c.message = message{Error, w.err.Error()}
	}
	return c
}

// WaitConfig is what Wait shows beside its spinner.
type WaitConfig struct {
	Title string
	// Body is the explanation under the title; nil for none.
	Body func(width int) string
	Hint string
}

// Wait shows a spinner while work runs, and returns what work returns. Esc or
// q cancels work's context and returns context.Canceled; ctrl+c, or the
// program ending before work does, as on a termination signal, returns
// ErrInterrupt at once. When ctx ends first, Wait returns its error without
// waiting for work, which should stop on its context. A panic in work ends
// the program as any Bubble Tea command's would, and Wait returns its error.
func Wait[T any](ctx context.Context, cfg WaitConfig, work func(context.Context) (T, error), opts ...tea.ProgramOption) (T, error) {
	var v, zero T
	var failed error
	err := (&ScreenStack{Screen: &WaitStep{Title: cfg.Title, Body: cfg.Body, Hint: cfg.Hint, Work: func(step context.Context) error {
		ctx, cancel := context.WithCancel(ctx)
		defer cancel()
		defer context.AfterFunc(step, cancel)()
		v, failed = work(ctx)
		return nil
	}}}).Run(ctx, opts...)
	switch {
	case err == nil && (failed == nil || !interrupted(ctx)):
		return v, failed
	case err == nil || errors.Is(err, ErrInterrupt):
		return zero, ErrInterrupt
	case errors.Is(err, ErrLeave):
		return zero, context.Canceled
	case ctx.Err() != nil && errors.Is(err, ctx.Err()):
		return zero, ctx.Err()
	}
	return zero, err
}

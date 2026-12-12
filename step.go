package teakit

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
)

var (
	// ErrBack reports that the user asked to return to the previous screen.
	ErrBack = errors.New("back")
	// ErrLeave reports that the user left the flow.
	ErrLeave = errors.New("leave")
	// ErrInterrupt reports that the user left the flow with ctrl+c, or the
	// program ended without an answer, as on a termination signal. It wraps
	// ErrLeave, so a caller that tells them apart checks it first.
	ErrInterrupt = fmt.Errorf("interrupt: %w", ErrLeave)
)

// Step is one screen of a flow. Run shows it as its own program, which
// leaving it by any key erases, or under AltScreen as the flow's current
// screen.
type Step struct {
	// Screen is what the step shows; nil for the leave question alone.
	Screen Screen
	// Back is set when a previous screen exists, which esc returns to.
	Back bool
	// Unsaved is set when leaving the flow loses something, so esc asks first
	// where there is no previous screen.
	Unsaved bool
	// Leave words the leave question, which is shown like a select.
	Leave LeaveConfig
	// Head is shown above the screen; nil for nothing.
	Head func(width int) string
	// Width is the most columns the step draws on a wider terminal; 0 for 100.
	Width int
}

// leave returns the leave question's wording. A screen that loses its own
// changes has a title even when the tool gives none.
func (s *Step) leave() LeaveConfig {
	cfg := s.Leave
	if cfg.Title == "" && s.Screen != nil && s.Screen.loses() {
		cfg.Title = "Leave without submitting?"
	}
	return cfg
}

// Run shows s until the user leaves it. It returns nil when the question was
// answered, the form submitted, or the user went on from a diff or stayed at a
// lone leave question; ErrBack when the user went back, discarding what the
// screen changed; ErrInterrupt on ctrl+c or when the program ended without
// an answer, as on a termination signal; and ErrLeave when they otherwise
// left the flow.
func (s *Step) Run(ctx context.Context, opts ...tea.ProgramOption) error {
	m := NewStepModel(s)
	if err := show(ctx, m, opts); err != nil {
		if interrupted(ctx) {
			return ErrInterrupt
		}
		return err
	}
	if !m.done {
		return ErrInterrupt
	}
	return m.result
}

// StepModel is a Step to embed in a host's model. It never quits the program;
// once it is Done, the owner reads Result and decides what follows. The host
// passes it every message and runs the commands it returns.
type StepModel struct {
	s             *Step
	quit          *LeaveModel // the leave question while it is up
	back          bool        // leaving at the question goes back
	width, height int
	sized         bool // the host set the size
	result        error
	done          bool
	away          Screen // the screen a row of the screen opened, in its place
	reply         func() // runs on away's answer
}

// NewStepModel returns s for a new showing.
func NewStepModel(s *Step) *StepModel {
	m := &StepModel{s: s}
	if s.Screen != nil {
		s.Screen.start()
	} else {
		m.ask(false)
	}
	m.resize(0, 0)
	return m
}

// SetSize sets the host's allotted box, taking precedence over subsequent
// tea.WindowSizeMsg values. View is at most height rows.
func (m *StepModel) SetSize(width, height int) {
	m.sized = true
	m.resize(width, height)
}

func (m *StepModel) resize(width, height int) {
	m.width, m.height = screenWidth(width, m.s.Width), height
	if m.s.Screen != nil {
		m.s.Screen.resize(m.width)
	}
	if m.away != nil {
		m.away.resize(m.width)
	}
}

// shown is the screen shown: the one opened in the step's place, or else
// its own.
func (m *StepModel) shown() Screen {
	if m.away != nil {
		return m.away
	}
	return m.s.Screen
}

// Init starts what the screen begins with: the window of a KeyBinding with
// no key yet.
func (m *StepModel) Init() tea.Cmd {
	if b, ok := m.s.Screen.(interface{ begin() tea.Cmd }); ok {
		return b.begin()
	}
	return nil
}

// Done reports that the user left the step.
func (m *StepModel) Done() bool { return m.done }

// Result returns what Run would, once the model is Done.
func (m *StepModel) Result() error { return m.result }

// ask puts up the leave question; leaving there goes back when back is set.
func (m *StepModel) ask(back bool) {
	q := NewLeave(m.s.leave())
	m.quit, m.back = &q, back
}

func (m *StepModel) end(result error) tea.Cmd {
	m.result, m.done = result, true
	if m.away != nil {
		stopScreen(m.away)
	}
	stopScreen(m.s.Screen)
	return nil
}

// Update handles a message.
func (m *StepModel) Update(msg tea.Msg) tea.Cmd {
	if m.done {
		return nil
	}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if !m.sized {
			m.resize(msg.Width, msg.Height)
		}
		return nil
	case tea.KeyPressMsg:
		return m.press(msg)
	case tea.PasteMsg:
		if m.quit != nil {
			return nil
		}
	}
	// What is left is for the text being typed, such as what ctrl+v reads
	// from the clipboard.
	if p := m.shown(); p != nil {
		return p.edit(msg)
	}
	return nil
}

// head returns the rows above the screen.
func (m *StepModel) head() []string {
	if m.s.Head == nil {
		return nil
	}
	return append(strings.Split(m.s.Head(m.width), "\n"), "")
}

func (m *StepModel) press(msg tea.KeyPressMsg) tea.Cmd {
	if msg.String() == "ctrl+c" {
		return m.end(ErrInterrupt)
	}
	s, p := m.s, m.s.Screen
	if m.quit != nil {
		if _, shown := leaveView(s.leave(), m.quit.Cursor(), m.width, m.height); !shown {
			return nil
		}
		next, _ := m.quit.Update(msg)
		*m.quit = next
		switch next.Decision() {
		case Stay:
			m.quit = nil
			if p == nil {
				return m.end(nil)
			}
		case Leave:
			if m.back {
				return m.end(ErrBack)
			}
			return m.end(ErrLeave)
		case Interrupt:
			return m.end(ErrInterrupt)
		}
		return nil
	}
	if key := msg.String(); (key == "q" || key == "Q") && !m.shown().entering() {
		msg = tea.KeyPressMsg{Code: tea.KeyEscape}
	}
	room := func() int { return m.frame().room }
	if m.away != nil {
		out, cmd := m.away.press(msg, edges{}, room)
		switch out {
		case answered, outEsc, outCancel:
			stopScreen(m.away)
			if out == answered && m.reply != nil {
				m.reply()
			}
			m.away, m.reply = nil, nil
		}
		return cmd
	}
	out, cmd := p.press(msg, edges{}, room)
	switch out {
	case answered:
		return m.end(nil)
	case outOpen:
		if o, ok := p.(interface{ opened() (Screen, func()) }); ok {
			if screen, reply := o.opened(); screen != nil {
				m.away, m.reply = screen, reply
				screen.start()
				screen.resize(m.width)
				if b, ok := screen.(interface{ begin() tea.Cmd }); ok {
					return tea.Batch(cmd, b.begin())
				}
			}
		}
	case outEsc, outCancel:
		switch {
		case p.loses() || !s.Back && s.Unsaved:
			m.ask(s.Back)
			return nil
		case s.Back:
			return m.end(ErrBack)
		default:
			return m.end(ErrLeave)
		}
	}
	return cmd
}

func (m *StepModel) frame() frame {
	p := m.shown()
	f := p.chrome().draw(m.width, func(width int) paneRows { return p.items(width, true) })
	return f.fit(m.head(), m.height)
}

// View draws the step.
func (m *StepModel) View() string {
	if m.quit != nil {
		view, _ := leaveView(m.s.leave(), m.quit.Cursor(), m.width, m.height)
		return view
	}
	return m.frame().view()
}

// screenWidth keeps the text column readable on a wide terminal, at most
// widest columns or 100 when widest is 0; before the terminal reports its
// size, it assumes 80 columns.
func screenWidth(terminal, widest int) int {
	if terminal <= 0 {
		terminal = 80
	}
	if widest <= 0 {
		widest = 100
	}
	return min(terminal, widest)
}

// WaitConfig is what Wait shows beside its spinner.
type WaitConfig struct {
	Title string
	// Body is the explanation under the title; nil for none.
	Body func(width int) string
	Hint string
}

// Wait shows a spinner while work runs, and returns what work returns. Esc
// cancels work's context and returns context.Canceled; ctrl+c, or the
// program ending before work does, as on a termination signal, returns
// ErrInterrupt at once. When ctx ends first, Wait returns its error without
// waiting for work, which should stop on its context. A panic in work ends
// the program as any Bubble Tea command's would, and Wait returns its error.
func Wait[T any](ctx context.Context, cfg WaitConfig, work func(context.Context) (T, error), opts ...tea.ProgramOption) (T, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	m := &waitModel[T]{cfg: cfg, spin: spinner.New(spinner.WithSpinner(spinner.MiniDot))}
	m.work = func() tea.Msg {
		v, err := work(ctx)
		return waitResult[T]{m, v, err}
	}
	m.stop = func() tea.Msg {
		<-ctx.Done()
		return waitResult[T]{from: m, err: ctx.Err()}
	}
	var zero T
	if err := show(ctx, m, opts); err != nil {
		switch {
		case interrupted(ctx):
			return zero, ErrInterrupt
		case ctx.Err() != nil && errors.Is(err, ctx.Err()):
			return zero, ctx.Err()
		}
		return zero, err
	}
	if !m.done {
		return zero, ErrInterrupt
	}
	if m.result.err != nil && interrupted(ctx) {
		return zero, ErrInterrupt
	}
	return m.result.v, m.result.err
}

// waitResult ends the wait that from shows; under AltScreen a later screen
// can receive one from an earlier wait.
type waitResult[T any] struct {
	from *waitModel[T]
	v    T
	err  error
}

type waitModel[T any] struct {
	cfg  WaitConfig
	spin spinner.Model
	// work runs work, and stop ends the wait when its context does.
	work, stop tea.Cmd
	width      int
	result     waitResult[T]
	done       bool
}

func (m *waitModel[T]) Init() tea.Cmd { return tea.Batch(m.work, m.stop, m.spin.Tick) }

func (m *waitModel[T]) Done() bool { return m.done }

func (m *waitModel[T]) end(r waitResult[T]) tea.Cmd {
	m.result, m.done = r, true
	return nil
}

func (m *waitModel[T]) Update(msg tea.Msg) tea.Cmd {
	if m.done {
		return nil
	}
	switch msg := msg.(type) {
	case waitResult[T]:
		if msg.from == m {
			return m.end(msg)
		}
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		return cmd
	case tea.WindowSizeMsg:
		m.width = msg.Width
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			return m.end(waitResult[T]{err: ErrInterrupt})
		case "esc":
			return m.end(waitResult[T]{err: context.Canceled})
		}
	}
	return nil
}

func (m *waitModel[T]) View() string {
	c := chrome{title: m.cfg.Title, prefix: m.spin.View() + " ", body: m.cfg.Body, hint: m.cfg.Hint}
	return c.draw(screenWidth(m.width, 0), nil).view()
}

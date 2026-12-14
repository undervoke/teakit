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
	// ErrHome reports that the user left the flow for the home screen with
	// ctrl+c. It wraps ErrLeave, so a caller that tells them apart checks it
	// first.
	ErrHome = fmt.Errorf("home: %w", ErrLeave)
)

// ScreenStack shows one screen of a flow, and the screens it opens over it,
// such as an OpenRow's: only the top one is drawn and takes keys, and the
// ones below keep what they hold. A screen that completes, as a Select
// picked, closes and returns to the one below, which runs what follows its
// answer; esc at its outer edge closes it without that. Once the bottom
// screen closes, the stack is done. Ctrl+C leaves the nearest Form from the
// top, as that form's leave; with no Form, it leaves the flow at once. Run
// shows the stack as its own program, which leaving it by any key erases, or
// under AltScreen as the flow's current screen.
type ScreenStack struct {
	// Screen is the screen at the bottom.
	Screen Screen
	// Back is set when the flow has a page before this one, which esc on the
	// bottom screen returns to.
	Back bool
	// Home is set when a home screen exists above this one, which ctrl+c
	// returns to.
	Home bool
	// Head is shown above the screen; nil for nothing.
	Head func(width int) string
	// Width is the most columns the stack draws on a wider terminal; 0 for 100.
	Width int
}

// Run shows s until its bottom screen closes. It returns nil when that
// screen completed, as a question answered, a Form submitted, or a diff gone
// on from; ErrBack when the user went back with esc and Back is set, the
// screen keeping what they entered; ErrHome on ctrl+c when Home is set;
// ErrInterrupt on ctrl+c otherwise, or when the program ended without an
// answer, as on a termination signal; and ErrLeave when they otherwise left.
func (s *ScreenStack) Run(ctx context.Context, opts ...tea.ProgramOption) error {
	m := NewScreenStackModel(s)
	err := show(ctx, m, opts)
	if !m.done {
		// The program ended without an answer: stop what the screens run.
		m.end(ErrInterrupt)
	}
	if err != nil {
		if interrupted(ctx) {
			return ErrInterrupt
		}
		return err
	}
	return m.result
}

// ScreenStackModel is a ScreenStack to embed in a host's model. It never
// quits the program; once it is Done, the owner reads Result and decides
// what follows. The host passes it every message and runs the commands it
// returns.
type ScreenStackModel struct {
	s             *ScreenStack
	entries       []entry // the bottom screen first
	width, height int
	sized         bool // the host set the size
	result        error
	done          bool
}

// leaver is a screen that owns leaving, which the stack only carries out:
// ctrl+c from any screen above goes to the nearest one, and the leave
// question it asks opens over it. A Form is one.
type leaver interface {
	interrupt() outcome
	// asked returns the leave question, and what its closing gives the
	// leaver; escaped reports that esc, not ctrl+c, asked it.
	asked() (Screen, func(done bool) outcome)
	escaped() bool
}

// entry is a screen on the stack: what runs once it closes, and the entry
// below that opened it, which takes the outcome the reply returns.
type entry struct {
	screen Screen
	reply  func(done bool) outcome
	owner  int
}

// NewScreenStackModel returns s for a new showing.
func NewScreenStackModel(s *ScreenStack) *ScreenStackModel {
	m := &ScreenStackModel{s: s, entries: []entry{{screen: s.Screen}}}
	s.Screen.start()
	m.resize(0, 0)
	return m
}

// SetSize sets the host's allotted box, taking precedence over subsequent
// tea.WindowSizeMsg values. View is at most height rows.
func (m *ScreenStackModel) SetSize(width, height int) {
	m.sized = true
	m.resize(width, height)
}

func (m *ScreenStackModel) resize(width, height int) {
	m.width, m.height = screenWidth(width, m.s.Width), height
	for _, e := range m.entries {
		e.screen.resize(m.width)
	}
}

// top is the screen shown.
func (m *ScreenStackModel) top() Screen { return m.entries[len(m.entries)-1].screen }

// Init starts what the bottom screen begins with, such as the window of a
// KeyBinding with no key yet.
func (m *ScreenStackModel) Init() tea.Cmd { return begin(m.s.Screen) }

// deliverTo passes msg to the first of screens that takes it, as the end of
// what it runs in the background, and reports whether one did, with the
// outcome that end has, such as a wait step's completion.
func deliverTo(msg tea.Msg, screens ...Screen) (outcome, tea.Cmd, bool) {
	for _, p := range screens {
		if d, ok := p.(interface {
			deliver(tea.Msg) (outcome, tea.Cmd, bool)
		}); ok {
			if out, cmd, ok := d.deliver(msg); ok {
				return out, cmd, true
			}
		}
	}
	return kept, nil, false
}

// begin starts what screen p runs in the background, if anything.
func begin(p Screen) tea.Cmd {
	if b, ok := p.(interface{ begin() tea.Cmd }); ok {
		return b.begin()
	}
	return nil
}

// returnedTo tells p, if it listens, that a screen over it closed.
func returnedTo(p Screen) tea.Cmd {
	if r, ok := p.(interface{ returned() tea.Cmd }); ok {
		return r.returned()
	}
	return nil
}

// Done reports that the bottom screen closed.
func (m *ScreenStackModel) Done() bool { return m.done }

// Result returns what Run would, once the model is Done.
func (m *ScreenStackModel) Result() error { return m.result }

// interrupted is what ctrl+c ends the stack with: going home where there is
// a home screen, or else leaving the flow.
func (m *ScreenStackModel) interrupted() error {
	if m.s.Home {
		return ErrHome
	}
	return ErrInterrupt
}

// Update handles a message.
func (m *ScreenStackModel) Update(msg tea.Msg) tea.Cmd {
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
	}
	// What a screen runs in the background reaches it even while another
	// covers it.
	screens := make([]Screen, len(m.entries))
	for i, e := range m.entries {
		screens[i] = e.screen
		if out, cmd, ok := deliverTo(msg, e.screen); ok {
			return tea.Batch(cmd, m.apply(i, out))
		}
	}
	// A key window names the row that opened it, which a leave question may
	// cover.
	if _, ok := msg.(windowLine); ok {
		cmds := make([]tea.Cmd, len(screens))
		for i, p := range screens {
			cmds[i] = p.edit(msg)
		}
		return tea.Batch(cmds...)
	}
	// What is left is for the text being typed, such as what ctrl+v reads
	// from the clipboard.
	return m.top().edit(msg)
}

// head returns the rows above the screen.
func (m *ScreenStackModel) head() []string {
	if m.s.Head == nil {
		return nil
	}
	return append(strings.Split(m.s.Head(m.width), "\n"), "")
}

func (m *ScreenStackModel) press(msg tea.KeyPressMsg) tea.Cmd {
	if msg.String() == "ctrl+c" {
		for i := len(m.entries) - 1; i >= 0; i-- {
			if f, ok := m.entries[i].screen.(leaver); ok {
				return m.apply(i, f.interrupt())
			}
		}
		return m.end(m.interrupted())
	}
	p := m.top()
	if key := msg.String(); (key == "q" || key == "Q") && !p.entering() {
		msg = tea.KeyPressMsg{Code: tea.KeyEscape}
	}
	out, cmd := p.press(msg, edges{}, func() int { return m.frame().room })
	return tea.Batch(cmd, m.apply(len(m.entries)-1, out))
}

// apply carries out outcome out of entry i.
func (m *ScreenStackModel) apply(i int, out outcome) tea.Cmd {
	p := m.entries[i].screen
	switch out {
	case completed:
		if !accepted(p) {
			return nil
		}
		return m.close(i, true, nil)
	case outEsc:
		if m.s.Back {
			return m.close(i, false, ErrBack)
		}
		return m.close(i, false, ErrLeave)
	case outInterrupt:
		return m.close(i, false, m.interrupted())
	case outOpen:
		if o, ok := p.(interface{ opened() (Screen, func()) }); ok {
			screen, reply := o.opened()
			return m.push(screen, func(done bool) outcome {
				if done && reply != nil {
					reply()
				}
				return kept
			}, i)
		}
	case outAsk:
		l, ok := p.(leaver)
		if !ok {
			return nil
		}
		// Going back to the page before loses nothing, so esc there asks
		// nothing.
		if i == 0 && m.s.Back && l.escaped() {
			return m.close(0, false, ErrBack)
		}
		screen, reply := l.asked()
		if screen == nil {
			// Without a question to show, leaving goes on as the
			// question's esc would.
			return m.apply(i, reply(false))
		}
		return m.push(screen, reply, i)
	}
	return nil
}

// push opens screen over the stack, for entry owner below.
func (m *ScreenStackModel) push(screen Screen, reply func(done bool) outcome, owner int) tea.Cmd {
	if screen == nil {
		return nil
	}
	m.entries = append(m.entries, entry{screen, reply, owner})
	screen.start()
	screen.resize(m.width)
	return begin(screen)
}

// close closes entry i and every screen above it. Entry i's reply learns
// whether it completed, and its owner, told that it returned, takes the
// outcome the reply returns; the bottom entry closing ends the stack with
// result.
func (m *ScreenStackModel) close(i int, done bool, result error) tea.Cmd {
	e := m.entries[i]
	for _, above := range m.entries[i:] {
		stopScreen(above.screen)
	}
	m.entries = m.entries[:i]
	if i == 0 {
		m.result, m.done = result, true
		return nil
	}
	out := kept
	if e.reply != nil {
		out = e.reply(done)
	}
	cmd := returnedTo(m.entries[e.owner].screen)
	if out == kept {
		return cmd
	}
	return tea.Batch(cmd, m.apply(e.owner, out))
}

// end ends the stack with result, closing every screen.
func (m *ScreenStackModel) end(result error) tea.Cmd { return m.close(0, false, result) }

func (m *ScreenStackModel) frame() frame {
	p := m.top()
	f := p.chrome().draw(m.width, func(width int) paneRows { return p.items(width, true) })
	return f.fit(m.head(), m.height)
}

// View draws the top screen.
func (m *ScreenStackModel) View() string {
	if m.done {
		return ""
	}
	return m.frame().view()
}

// stopScreen stops what a screen runs in the background, if anything.
func stopScreen(p Screen) {
	if st, ok := p.(interface{ stop() }); ok {
		st.stop()
	}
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
	m := &waitModel[T]{cfg: cfg, spin: newSpinner()}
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

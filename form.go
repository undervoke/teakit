package teakit

import tea "charm.land/bubbletea/v2"

// Form owns the submission of what it holds, the progression through its
// steps, and leaving it. It draws nothing of its own: each step shows as it
// would alone, one at a time. A step that completes, as a Select picked or
// a Fieldset whose last field takes its answer, goes on to the next once it
// passes its checks, and the last submits. Enter on an Option declared
// Submit does the same from anywhere in the step. Submission checks every
// step, those not shown yet too, then Accept; the first refused shows, with
// the focus on what it refused. Esc at the outer edge of a step, or Enter
// on an Option declared Back, goes to the previous step, which keeps what
// it holds; at the first step it leaves the form. A WaitStep goes on once
// its work is done, runs it again each time it shows, and going back passes
// over it.
// Ctrl+C leaves it from any step, and from a screen a step opened. Leaving
// while a step holds unsubmitted changes, or with Unsaved set, asks first
// through Leave. A step may open a Form of its own, as an OpenRow's screen:
// that form is submitted or left on its own, and the step goes on only once
// it is done. Use a form as a ScreenStack's Screen.
type Form struct {
	// Steps holds at least one screen; a single container is a form of
	// one step. A step is not a Form: a step's own form opens over it, so
	// that the stack carries out that form's leaving.
	Steps []Screen
	// Accept, when set, runs on submission, after every step passes its
	// checks. Its error refuses the values, shown until the next key.
	Accept func() error
	// Leave asks before leaving loses unsubmitted changes: it returns the
	// screen that asks, drawn as the tool chooses, and what reports, once
	// that screen completes, whether the user chose to leave. Esc on that
	// screen leaves too, and ctrl+c there leaves at once as an interrupt.
	// Nil, or a nil screen, leaves without asking.
	Leave func() (ask Screen, leave func() bool)
	// Unsaved is set when leaving loses something besides what the steps
	// hold, so leaving asks first.
	Unsaved bool

	at      int
	started []bool // the steps started, shown or checked on submission
	shown   []bool // the steps shown, whose background work runs
	width   int
	message message // why the submission was refused
	asking  bool    // the leave question is open
	leaving outcome // what leaving at the question ends with
}

// FormRole declares what Enter on an item does in the Form that holds it.
type FormRole int

const (
	// Submit checks the step and goes on, or submits from the last step.
	Submit FormRole = iota + 1
	// Back goes to the previous step, or leaves from the first.
	Back
)

func (e edges) formEnter(key string, role FormRole) outcome {
	if e.form && key == "enter" {
		switch role {
		case Submit:
			return submitted
		case Back:
			return outBack
		}
	}
	return kept
}

func (f *Form) step() Screen { return f.Steps[f.at] }

// start starts the first step, whose begin runs with the form's.
func (f *Form) start() {
	f.at, f.message, f.asking = 0, message{}, false
	f.started = make([]bool, len(f.Steps))
	f.shown = make([]bool, len(f.Steps))
	f.ready(0)
	f.shown[0] = true
}

// ready starts step i once, so that it holds its values to show or check.
func (f *Form) ready(i int) {
	if f.started[i] {
		return
	}
	f.started[i] = true
	f.Steps[i].start()
	f.Steps[i].resize(f.width)
}

// show goes to step i, and returns what it begins the first time it shows,
// or each time for a step that runs as it shows.
func (f *Form) show(i int) tea.Cmd {
	f.ready(i)
	f.at = i
	if f.shown[i] && !passing(f.Steps[i]) {
		return nil
	}
	f.shown[i] = true
	return begin(f.Steps[i])
}

func (f *Form) begin() tea.Cmd { return begin(f.step()) }

func (f *Form) stop() {
	for i, p := range f.Steps {
		if f.shown[i] {
			stopScreen(p)
		}
	}
}

func (f *Form) resize(width int) {
	f.width = width
	for i, p := range f.Steps {
		if f.started[i] {
			p.resize(width)
		}
	}
}

func (f *Form) entering() bool { return f.step().entering() }

// loses reports whether a step holds unsubmitted changes.
func (f *Form) loses() bool {
	for i, p := range f.Steps {
		if f.started[i] && p.loses() {
			return true
		}
	}
	return f.Unsaved
}

// Changes lists changed rows in the steps started so far, in display order.
func (f *Form) Changes() []Change {
	var pages []reviewPage
	for i, started := range f.started {
		if p, ok := f.Steps[i].(interface{ reviewed(*Group) []reviewPage }); started && ok {
			pages = append(pages, p.reviewed(nil)...)
		}
	}
	return changes(pages)
}

func (f *Form) chrome() chrome {
	c := f.step().chrome()
	if f.message.text != "" {
		c.message = f.message
	}
	return c
}

func (f *Form) items(width int, focus bool) paneRows { return f.step().items(width, focus) }
func (f *Form) edit(msg tea.Msg) tea.Cmd             { return f.step().edit(msg) }

// deliver passes what a step runs in the background to it, even while
// another screen covers the form. Its end moves the form only from the step
// shown, and not while the leave question covers it: the step ends again
// once the question closes.
func (f *Form) deliver(msg tea.Msg) (outcome, tea.Cmd, bool) {
	for i, p := range f.Steps {
		if !f.shown[i] {
			continue
		}
		out, cmd, ok := deliverTo(msg, p)
		if !ok {
			continue
		}
		if i != f.at || f.asking {
			return kept, cmd, true
		}
		out, moved := f.move(out)
		return out, tea.Batch(cmd, moved), true
	}
	return kept, nil, false
}

func (f *Form) press(msg tea.KeyPressMsg, _ edges, room func() int) (outcome, tea.Cmd) {
	f.message = message{}
	out, cmd := f.step().press(msg, edges{form: true}, room)
	out, moved := f.move(out)
	return out, tea.Batch(cmd, moved)
}

// move carries out what the step shown ended with.
func (f *Form) move(out outcome) (outcome, tea.Cmd) {
	switch out {
	case completed, submitted:
		// The last step's checks run with the submission's.
		if f.at+1 == len(f.Steps) {
			return f.submit()
		}
		if !accepted(f.step()) {
			return kept, nil
		}
		return kept, f.show(f.at + 1)
	case outEsc, outBack:
		for i := f.at - 1; i >= 0; i-- {
			if !passing(f.Steps[i]) {
				return kept, f.show(i)
			}
		}
		return f.leave(outEsc), nil
	case outOpen:
		return outOpen, nil
	}
	return kept, nil
}

// passing reports that step p runs each time it shows, as a WaitStep, so
// that going back passes over it.
func passing(p Screen) bool {
	r, ok := p.(interface{ passing() bool })
	return ok && r.passing()
}

// submit checks every step, those not shown yet too, and shows the first
// that does not pass, with the focus on what it refused; then runs Accept.
func (f *Form) submit() (outcome, tea.Cmd) {
	for i, p := range f.Steps {
		f.ready(i)
		if !accepted(p) {
			return kept, f.show(i)
		}
	}
	if f.Accept != nil {
		if err := f.Accept(); err != nil {
			f.message = message{Error, err.Error()}
			return kept, nil
		}
	}
	return completed, nil
}

// accepted runs the checks of p, if it has any.
func accepted(p Screen) bool {
	c, ok := p.(interface{ accepted() bool })
	return !ok || c.accepted()
}

// leave leaves the form with how, asking first where that loses changes.
func (f *Form) leave(how outcome) outcome {
	if f.Leave == nil || !f.loses() {
		return how
	}
	f.asking, f.leaving = true, how
	return outAsk
}

// interrupt is ctrl+c on the form or a screen over it: at the leave
// question it leaves at once.
func (f *Form) interrupt() outcome {
	if f.asking {
		return outInterrupt
	}
	return f.leave(outInterrupt)
}

// escaped reports that the leave question is open for esc, not ctrl+c.
func (f *Form) escaped() bool { return f.asking && f.leaving == outEsc }

// asked returns the leave question, and what decides once it closes: its
// completion leaves as the tool's leave says, and esc on it leaves at once.
func (f *Form) asked() (Screen, func(done bool) outcome) {
	ask, leave := f.Leave()
	return ask, func(done bool) outcome {
		if !done || leave != nil && leave() {
			return f.leaving
		}
		return kept
	}
}

// opened returns the screen the step asks to open.
func (f *Form) opened() (Screen, func()) {
	if o, ok := f.step().(interface{ opened() (Screen, func()) }); ok {
		return o.opened()
	}
	return nil, nil
}

// returned readies the form once a screen over it closes.
func (f *Form) returned() tea.Cmd {
	f.asking = false
	return returnedTo(f.step())
}

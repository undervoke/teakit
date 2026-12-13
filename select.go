package teakit

import (
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Select is a question with numbered options, one per line, that takes one of
// them. With Filter, / calls a search filter above the options, which
// narrows them to those that hold every typed term in their label, note,
// Keywords, or groups; esc releases it. Cursor is the index in Options,
// even when groups change their display order.
type Select struct {
	Title string
	// Body is the explanation under the title; nil for none.
	Body    func(width int) string
	Options []Option
	// After draws separators after the last option.
	After []string
	// JumpDepth is the depth left and right jump between, counting unnamed groups;
	// 0 means root groups.
	JumpDepth int
	Cursor    int
	Hint      string
	// Input, when set, takes the last option's place for a value the other
	// options do not offer. It stays at the root after all groups, and the
	// search filter does not narrow it. InputHint replaces Hint while the
	// cursor is on it.
	Input     *Input
	InputHint string
	// Filter lets / call the search filter.
	Filter bool

	listState
	hidden []bool // the options a container's filter hides; nil for none
	from   string // the input's text at the start of the showing
}

// Move returns the index delta steps from cursor among n options, wrapping
// around at both ends. n must be positive.
func Move(cursor, delta, n int) int {
	return ((cursor+delta)%n + n) % n
}

func (s *Select) list() list {
	return list{listState: &s.listState, options: s.Options, after: s.After, cursor: &s.Cursor,
		depth: s.JumpDepth, input: s.Input, one: true, hidden: s.hidden, filters: s.Filter}
}

func (s *Select) start() {
	s.list().start()
	s.from = s.typed()
}

// typed is the text of the input; empty without one.
func (s *Select) typed() string {
	if s.Input == nil {
		return ""
	}
	return s.Input.Value
}

// accepted checks the input's text again where it is the answer, since its
// check can read what other screens hold.
func (s *Select) accepted() bool { return !s.list().typing() || s.Input.check() }

func (s *Select) resize(int)     {}
func (s *Select) loses() bool    { return s.typed() != s.from }
func (s *Select) entering() bool { return s.list().entering() }

func (s *Select) edit(msg tea.Msg) tea.Cmd { return s.list().edit(msg) }

func (s *Select) land(last bool)               { s.list().land(last) }
func (s *Select) filterAt() *searchFilter      { return s.list().filterAt() }
func (s *Select) reviewed(*Group) []reviewPage { return nil }
func (s *Select) linked() Page                 { return nil }
func (s *Select) opened() (Screen, func())     { return nil, nil }
func (s *Select) tally(bool) tally             { return tally{} }
func (s *Select) held() string                 { return s.typed() }

func (s *Select) narrow(qs []query) (int, bool) {
	s.hidden = hide(s.Options, qs)
	return reach(s.Options, qs)
}

// press completes with the option at the cursor on enter or a complete
// number, or with the input's text, which its holder then checks. Either
// releases the filter. A number onto the input moves there for typing.
func (s *Select) press(msg tea.KeyPressMsg, e edges, room func() int) (outcome, tea.Cmd) {
	l := s.list()
	typing := l.typing()
	r := l.press(msg, e, room)
	if r.entered {
		l.release()
	}
	switch {
	case !r.entered:
	case typing, l.pickAt():
		return completed, nil
	}
	return r.out, r.cmd
}

// moveKey moves cursor among n options for an arrow key or a number, and
// reports whether the number is complete. When more than nine options make a
// digit ambiguous, it moves the cursor and keeps the digit in typed until the
// next key.
func moveKey(key string, cursor *int, typed *string, n int) bool {
	first := *typed
	*typed = ""
	if n == 0 {
		return false
	}
	switch key {
	case "up", "k":
		*cursor = Move(*cursor, -1, n)
	case "down", "j":
		*cursor = Move(*cursor, 1, n)
	default:
		if len(key) != 1 || key[0] < '0' || key[0] > '9' {
			return false
		}
		number, _ := strconv.Atoi(first + key)
		if number < 1 || number > n {
			return false
		}
		*cursor = number - 1
		if number*10 <= n {
			*typed = strconv.Itoa(number)
			return false
		}
		return true
	}
	return false
}

func (s *Select) chrome() chrome {
	hint := s.Hint
	switch l := s.list(); {
	case l.filter.caret:
		hint = filterHint
	case l.typing() && s.InputHint != "":
		hint = s.InputHint
	}
	return chrome{title: s.Title, body: s.Body, hint: hint, message: s.message, keepEmpty: true}
}

func (s *Select) items(width int, focus bool) paneRows { return s.list().items(width, focus) }

// Wrap folds text to width at spaces, continuing each folded line at its own
// indent. Paths such as ~/Library/Application Support/self-hosted-gha stay
// whole, which lipgloss's wrapping would break at the hyphen; only a word
// wider than the column is split, since the screen would cut it off. A style
// that spans a fold continues on the next line.
func Wrap(text string, width int) string {
	var out []string
	for _, line := range strings.Split(text, "\n") {
		indent := line[:len(line)-len(strings.TrimLeft(line, " "))]
		row := indent
		for _, word := range strings.Fields(line) {
			if row != indent && lipgloss.Width(row+" "+word) > width {
				out, row = append(out, row), indent
			}
			if room := width - len(indent); room > 0 && lipgloss.Width(word) > room {
				// Hardwrap only inserts line breaks, by cells, past escapes.
				pieces := strings.Split(ansi.Hardwrap(word, room, true), "\n")
				for _, piece := range pieces[:len(pieces)-1] {
					out = append(out, indent+piece)
				}
				word = pieces[len(pieces)-1]
			}
			if row != indent {
				row += " "
			}
			row += word
		}
		out = append(out, row)
	}
	var b strings.Builder
	w := lipgloss.NewWrapWriter(&b)
	w.Write([]byte(strings.Join(out, "\n")))
	w.Close()
	return b.String()
}

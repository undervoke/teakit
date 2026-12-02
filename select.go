package teakit

import (
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Select is a question with numbered options, one per line, that takes one of
// them. Use it as a Step's Screen; Cursor is the index in Options, even when
// groups change their display order. PgUp and PgDn jump between groups, or
// move a page without them, unless the cursor is on the input. Read-only
// options can be focused but not picked. Options that do not fit the terminal
// scroll with the cursor.
type Select struct {
	Title string
	// Body is the explanation under the title; nil for none.
	Body    func(width int) string
	Options []Option
	// After draws separators after the last option.
	After []string
	// JumpDepth is the depth PgUp/PgDn jump between; 0 means root groups.
	JumpDepth int
	Cursor    int
	Hint      string
	// Input, when set, takes the last option's place for a value the other
	// options do not offer. It stays at the root after all groups. InputHint
	// replaces Hint while the cursor is on it.
	Input     *Input
	InputHint string

	typed   string // the first digit of a two-digit option number
	refusal string
}

// Move returns the index delta steps from cursor among n options, wrapping
// around at both ends. n must be positive.
func Move(cursor, delta, n int) int {
	return ((cursor+delta)%n + n) % n
}

// typing reports whether the cursor is on the input.
func (s *Select) typing() bool {
	n := len(s.Options)
	return s.Input != nil && n > 0 && s.Cursor == n-1 && !s.Options[n-1].Excluded && s.Options[n-1].ReadOnly == ""
}

func (s *Select) start() {
	s.refusal = ""
	s.Cursor = optionsTree(s.Options, s.Input != nil).visibleFocus(s.Cursor)
	if s.Input != nil {
		s.Input.start()
	}
	s.focusInput()
}

func (s *Select) resize(int) {}

func (s *Select) loses() bool    { return false }
func (s *Select) entering() bool { return s.typing() }

// focusInput gives the input the keys while the cursor is on it.
func (s *Select) focusInput() {
	switch {
	case s.Input == nil:
	case s.typing():
		s.Input.text.Focus()
	default:
		s.Input.text.Blur()
		s.Input.text.invalid = ""
	}
}

// typeKey handles a key while the cursor is on the input, and reports
// whether its text was accepted.
func (s *Select) typeKey(m tea.KeyPressMsg) (bool, tea.Cmd) {
	switch m.String() {
	case "up", "down":
		s.choose(m.String(), 0)
		return false, nil
	case "enter":
		return s.Input.check(), nil
	}
	return false, s.Input.edit(m)
}

func (s *Select) edit(msg tea.Msg) tea.Cmd {
	if s.typing() {
		return s.Input.edit(msg)
	}
	return nil
}

func (s *Select) press(msg tea.KeyPressMsg, e edges, room func() int) (outcome, tea.Cmd) {
	key := msg.String()
	if out := paneEdge(key, e); out != kept {
		return out, nil
	}
	s.refusal = ""
	if s.typing() {
		accepted, cmd := s.typeKey(msg)
		if accepted {
			return answered, nil
		}
		return kept, cmd
	}
	page := 0
	if groupDirection(key) != 0 {
		page = pageSize(room())
	}
	if s.choose(key, page) {
		return answered, nil
	}
	return kept, nil
}

// choose moves the cursor or picks an option, and reports whether one was
// picked. A number picks its option at once, unless moveKey waits for its
// second digit or it is the input's, which moves there for typing. page is
// how many options PgUp and PgDn move past without groups.
func (s *Select) choose(key string, page int) bool {
	tree := optionsTree(s.Options, s.Input != nil)
	s.Cursor = tree.visibleFocus(s.Cursor)
	numbered := tree.navigate(key, &s.Cursor, &s.typed, s.JumpDepth, page)
	s.focusInput()
	if len(tree.stops) == 0 || key != "enter" && (!numbered || s.typing()) {
		return false
	}
	if i := s.Cursor; i >= 0 && i < len(s.Options) {
		s.refusal = s.Options[i].ReadOnly
	}
	return s.refusal == ""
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
	if s.typing() && s.InputHint != "" {
		hint = s.InputHint
	}
	return chrome{title: s.Title, body: s.Body, hint: hint, message: message{Error, s.refusal}, keepEmpty: true}
}

func (s *Select) items(width int, focus bool) paneRows {
	l := optionList{options: s.Options, after: s.After, cursor: s.Cursor, input: s.Input, blurred: !focus}
	return l.items(width)
}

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

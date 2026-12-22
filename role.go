package teakit

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// Role is what a text is for, which fixes its look in every tool. The screens
// give their own parts a role; a tool gives one to its own text with Render.
type Role int

const (
	Header  Role = iota // a screen's title, or that of the field at the cursor
	Subhead             // a heading among options, or a field's title
	Focus               // the option at the cursor; in a select field ❯ alone, as bold there means picked
	Chosen              // the answer a field holds
	Muted               // hints and help
	Success             // what worked
	Warning             // what to check first
	Error               // what failed

	button // a submit item at the cursor, by drawButton
)

// The ANSI colors leave the shades to the terminal's theme.
var roleStyles = [...]lipgloss.Style{
	Header:  lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Cyan),
	Subhead: lipgloss.NewStyle().Foreground(lipgloss.Cyan),
	Focus:   lipgloss.NewStyle().Bold(true),
	Chosen:  lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Green),
	Muted:   lipgloss.NewStyle().Faint(true),
	Success: lipgloss.NewStyle().Foreground(lipgloss.Green),
	Warning: lipgloss.NewStyle().Foreground(lipgloss.Yellow),
	Error:   lipgloss.NewStyle().Foreground(lipgloss.Red),
	button:  lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Cyan).Reverse(true),
}

// roleCodes holds what each role writes around a text: the codes that turn
// it on and off, and resume, which turns it on again where a part of the
// text with a style of its own resets every style, the role's too. Lip Gloss
// downsamples only as it writes to the terminal, so the codes are the same
// in every terminal.
var roleCodes = func() (codes [len(roleStyles)]struct {
	on, off string
	resume  *strings.Replacer
}) {
	for r, style := range roleStyles {
		c := &codes[r]
		c.on, c.off, _ = strings.Cut(style.Render("x"), "x")
		c.resume = strings.NewReplacer("\x1b[m", "\x1b[m"+c.on, "\x1b[0m", "\x1b[0m"+c.on)
	}
	return codes
}()

// Render draws text in the role. A part of text that has a style already
// keeps it over the role's, so a Warning in a title is yellow and bold.
func (r Role) Render(text string) string {
	c := roleCodes[r]
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		// Wrap reads the indent, so it stays plain.
		if words := strings.TrimLeft(line, " "); words != "" {
			lines[i] = line[:len(line)-len(words)] + c.on + c.resume.Replace(words) + c.off
		}
	}
	return strings.Join(lines, "\n")
}

// drawButton fills the background behind text, one line, spaces included. It
// is the label of a submit item at the cursor that holds no value, so that it
// stands out over the answers picked above it.
func drawButton(text string) string {
	c := roleCodes[button]
	return c.on + c.resume.Replace(text) + c.off
}

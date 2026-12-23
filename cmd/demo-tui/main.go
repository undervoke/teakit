// Command demo-tui shows teakit's components and the code behind each:
//
//	demo-tui [target] [altscreen]
//
// Without a target it lists them, to try one after another. With altscreen
// it runs on the terminal's alternate screen.
package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"

	"github.com/charmbracelet/x/term"
	"github.com/undervoke/teakit"
)

//go:embed *.go
var sources embed.FS

// target is what a demo shows, the demo, the file the demo is in, and the
// kind of demo it is, under which the list shows it.
type target struct {
	kind   *teakit.Group
	name   string
	about  string
	demo   func(context.Context) (string, error)
	source string
}

// Each demo shows an input element, an item set that holds controls, a
// layout that holds pages, or what a tool shows besides.
var (
	inputs  = &teakit.Group{Label: "Input elements"}
	sets    = &teakit.Group{Label: "Item sets"}
	layouts = &teakit.Group{Label: "Layouts and containers"}
	display = &teakit.Group{Label: "Display and feedback"}
	kinds   = []*teakit.Group{inputs, sets, layouts, display}
)

var targets = []target{
	{inputs, "Select", "pick one", demoSelect, "select.go"},
	{inputs, "SelectSearch", "pick one from a long list, narrowed by the search filter", demoSelectSearch, "selectsearch.go"},
	{inputs, "MultiSelect", "pick any number, narrowed by the search filter", demoMultiSelect, "multiselect.go"},
	{inputs, "Dependencies", "check prerequisites and try cascade or lock", demoDependencies, "dependencies.go"},
	{inputs, "KeyBinding", "enter one key combination", demoKeyBinding, "keys.go"},
	{inputs, "Leave", "ask before leaving a form that holds changes", demoLeave, "leave.go"},
	{sets, "Rows", "set a value per row, and enter on a row to go on", demoRows, "rows.go"},
	{sets, "RowTypes", "change settings that hold text, toggle, and open rows", demoRowTypes, "rowtypes.go"},
	{sets, "Keys", "enter key combinations, in a window on macOS", demoKeys, "keys.go"},
	{sets, "Form", "fill in several fields", demoForm, "form.go"},
	{sets, "FormSets", "a form of toggle and check sets, answered set by set", demoFormSets, "formsets.go"},
	{sets, "Steps", "fill in a form over two pages, going on with enter and back with esc", demoSteps, "steps.go"},
	{sets, "Across", "pick related options in fields side by side, narrowing one another", across(teakit.BorderDivider), "across.go"},
	{sets, "AcrossFrame", "the same fields in one frame", across(teakit.BorderFrame), "across.go"},
	{sets, "AcrossGrid", "the same fields in one frame joined by the lines between them", across(teakit.BorderGrid), "across.go"},
	{sets, "AcrossBoxes", "the same fields, each in a box of its own", across(teakit.BorderBoxes), "across.go"},
	{sets, "AcrossChecks", "a select field beside a check field it narrows", demoAcrossChecks, "acrosschecks.go"},
	{sets, "Ordered", "check presets and set the order they are tried in", demoOrdered, "ordered.go"},
	{sets, "EditOrder", "add, reorder, edit, and remove sources, each change kept at once", demoEditOrder, "editorder.go"},
	{layouts, "Groups", "jump through nested options", demoGroups, "groups.go"},
	{layouts, "Tabs", "move between pages in a row of tabs, filter them, and apply them all", demoTabs, "tabs.go"},
	{layouts, "LeftTabs", "show pages beside a column of tabs, in sections and favorites", demoLeftTabs, "lefttabs.go"},
	{layouts, "Nested", "put sub-tabs and a column of tabs inside tabs", demoNested, "nested.go"},
	{layouts, "View", "change settings that apply at once, with nothing to submit", demoView, "view.go"},
	{layouts, "Split", "two pages side by side, one acting on the other", split(teakit.BorderDivider), "split.go"},
	{layouts, "SplitGrid", "the same pages in one frame joined by the line between them", split(teakit.BorderGrid), "split.go"},
	{layouts, "SplitBoxes", "the same pages, each in a box of its own", split(teakit.BorderBoxes), "split.go"},
	{layouts, "Sequence", "read a diff, then choose below it what to do with it", sequence(teakit.BorderDivider), "sequence.go"},
	{layouts, "SequenceFrame", "the same pages in one frame", sequence(teakit.BorderFrame), "sequence.go"},
	{layouts, "SequenceGrid", "the same pages in one frame joined by the line between them", sequence(teakit.BorderGrid), "sequence.go"},
	{layouts, "SequenceBoxes", "the same pages, each in a box of its own", sequence(teakit.BorderBoxes), "sequence.go"},
	{display, "Wait", "show work in progress", demoWait, "wait.go"},
	{display, "WaitStep", "wait for work as a form's step, with its error shown in place", demoWaitStep, "waitstep.go"},
	{display, "Diff", "review changes", demoDiff, "diff.go"},
	{display, "Styles", "see what each role looks like", demoStyles, "styles.go"},
}

// across runs the Across demo with border.
func across(border teakit.Border) func(context.Context) (string, error) {
	return func(ctx context.Context) (string, error) { return demoAcross(ctx, border) }
}

// split runs the Split demo with border.
func split(border teakit.Border) func(context.Context) (string, error) {
	return func(ctx context.Context) (string, error) { return demoSplit(ctx, border) }
}

// sequence runs the Sequence demo with border.
func sequence(border teakit.Border) func(context.Context) (string, error) {
	return func(ctx context.Context) (string, error) { return demoSequence(ctx, border) }
}

// altScreen names the alternate screen in the list and as an argument.
const altScreen = "AltScreen"

// hasHome is set while a list runs a demo, so that ctrl+c in the demo
// returns to the list.
var hasHome bool

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	err := run(ctx, os.Args[1:])
	if err != nil && !errors.Is(err, teakit.ErrLeave) && ctx.Err() == nil {
		fmt.Fprintln(os.Stderr, "demo-tui:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	last := len(args) - 1
	alt := last >= 0 && strings.EqualFold(args[last], altScreen)
	if alt {
		args = args[:last]
	}
	if len(args) > 0 {
		i := slices.IndexFunc(targets, func(t target) bool { return strings.EqualFold(t.name, args[0]) })
		if i < 0 {
			usage(os.Stderr)
			return fmt.Errorf("no target named %s", args[0])
		}
		return targets[i].try(ctx, alt)
	}
	if !term.IsTerminal(os.Stdin.Fd()) || !term.IsTerminal(os.Stdout.Fd()) {
		usage(os.Stdout)
		return nil
	}
	if alt {
		return teakit.AltScreen(ctx, os.Stdout, browseAlt)
	}
	return browse(ctx)
}

// browse runs the demos the user picks until they leave the list.
func browse(ctx context.Context) error {
	list := newList("esc quit")
	list.Options = append(list.Options, teakit.Option{Label: row(altScreen, "try these on the alternate screen")})
	return pick(ctx, list, func() error {
		if list.Cursor == len(targets) {
			return teakit.AltScreen(ctx, os.Stdout, browseAlt)
		}
		defer fmt.Println()
		hasHome = true
		defer func() { hasHome = false }()
		return targets[list.Cursor].try(ctx, false)
	})
}

// browseAlt is browse on the alternate screen, where the list shows what the
// last demo gave.
func browseAlt(ctx context.Context) error {
	list := newList("esc leave")
	return pick(ctx, list, func() error {
		t := targets[list.Cursor]
		hasHome = true
		answer, _, err := t.ask(ctx)
		hasHome = false
		list.Body = func(width int) string { return teakit.Wrap(t.name+" → "+answer, width) }
		return err
	})
}

func newList(leave string) *teakit.Select {
	list := &teakit.Select{Title: "teakit components", Hint: "↑/↓ move · enter try · " + leave}
	for _, t := range targets {
		list.Options = append(list.Options, teakit.Option{Label: row(t.name, t.about), Group: t.kind})
	}
	return list
}

// pick calls picked for each option the user picks until they leave the list.
// Ctrl+C on the list ends the program; in a demo it returns to the list.
func pick(ctx context.Context, list *teakit.Select, picked func() error) error {
	for {
		err := (&teakit.ScreenStack{Screen: list}).Run(ctx)
		if errors.Is(err, teakit.ErrInterrupt) {
			return err
		}
		if errors.Is(err, teakit.ErrLeave) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := picked(); err != nil {
			return err
		}
	}
}

// try runs the demo, then prints what it gave and, when it was answered, the
// code it ran.
func (t target) try(ctx context.Context, alt bool) error {
	var answer string
	var answered bool
	ask := func(ctx context.Context) (err error) {
		answer, answered, err = t.ask(ctx)
		return err
	}
	var err error
	if alt {
		err = teakit.AltScreen(ctx, os.Stdout, ask)
	} else {
		err = ask(ctx)
	}
	if err != nil {
		return err
	}
	fmt.Printf("%s → %s\n", t.name, answer)
	if answered {
		fmt.Printf("\n%s", t.code())
	}
	return nil
}

// ask runs the demo and returns what it gave, and whether it was answered.
func (t target) ask(ctx context.Context) (answer string, answered bool, err error) {
	answer, err = t.demo(ctx)
	switch {
	case ctx.Err() != nil:
		return "", false, context.Cause(ctx)
	case err == nil:
		return answer, true, nil
	case errors.Is(err, teakit.ErrInterrupt):
		return "", false, err
	case errors.Is(err, teakit.ErrHome):
		return "went home", false, nil
	case errors.Is(err, teakit.ErrLeave):
		return "left", false, nil
	case errors.Is(err, context.Canceled):
		return "cancelled", false, nil
	}
	return "", false, err
}

// code returns the body of the demo, the one function in its file.
func (t target) code() string {
	source, _ := sources.ReadFile(t.source)
	_, fn, _ := strings.Cut(string(source), "\nfunc ")
	_, body, _ := strings.Cut(fn, "\n")
	body = strings.TrimSuffix(body, "}\n")
	var b strings.Builder
	for line := range strings.Lines(body) {
		// The body's own tab becomes the indent.
		if line, ok := strings.CutPrefix(line, "\t"); ok {
			b.WriteString("  " + strings.ReplaceAll(line, "\t", "    "))
			continue
		}
		b.WriteString(line)
	}
	return b.String()
}

func usage(w io.Writer) {
	fmt.Fprintln(w, "usage: demo-tui [target] [altscreen]")
	for _, kind := range kinds {
		fmt.Fprintf(w, "\n%s\n", kind.Label)
		for _, t := range targets {
			if t.kind == kind {
				fmt.Fprintln(w, "  "+row(strings.ToLower(t.name), t.about))
			}
		}
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, row(strings.ToLower(altScreen), "run on the alternate screen"))
}

func row(name, about string) string {
	width := 0
	for _, t := range targets {
		width = max(width, len(t.name))
	}
	return fmt.Sprintf("%-*s  %s", width, name, about)
}

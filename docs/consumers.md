# Using and updating teakit

Add teakit to the Go module that builds your terminal UI. Its module path is `github.com/undervoke/teakit`; its `go.mod` sets the Go and Bubble Tea minimums.

## Adopt the leave question

| Application | Integration |
|---|---|
| Between wizard steps | Call `teakit.AskLeave(ctx, cfg)` when the preceding program has returned. It runs its own inline program and clears its frame on answer. Handle the returned error, then resume on `teakit.Stay`, leave on `teakit.Leave`, or end the wizard on `teakit.Interrupt`. |
| Inside a running step or full-screen UI | Create a fresh question with `teakit.NewLeave(cfg)` and route input to it until answered. The parent program owns the terminal. Use `question.View()` for the default list and hint, or draw the question in the parent layout. |

Each tool decides **when** to open the question: every time the user asks to leave, or only if the draft has changed. The title, explanatory text, and labels belong to the tool. Start by replacing one existing prompt; the rest of the screen flow can keep using its current components. See the [runnable example](../cmd/demo-tui/leave.go).

For a native list, pass `question.Cursor()` to the same renderer as the surrounding screens: index 0 is the stay row and index 1 is the leave row. In a compact footer, use that index to show which action Enter takes in the existing hint line. With either layout, the tool can keep its wording in the renderer and supply only extra answer keys in `LeaveConfig`.

For example, inside a parent model's `Update`, store the value returned by the question so cursor moves carry through to the next key:

```go
if m.asking {
    var cmd tea.Cmd
    m.question, cmd = m.question.Update(msg)
    switch m.question.Decision() {
    case teakit.Stay:
        m.asking = false
    case teakit.Leave:
        return m.leaveScreen() // the application's normal exit from this screen
    case teakit.Interrupt:
        return m, tea.Quit
    }
    return m, cmd
}
```

## Adopt the step runner

For a wizard that runs each screen as its own program, call `(&teakit.Step{Screen: component}).Run(ctx)` and branch on what it returns, as `Run`'s doc comment lists; check `teakit.ErrInterrupt` before `teakit.ErrLeave`, which it wraps.

| Screen | Integration |
|---|---|
| A question that takes one option | Use a `*teakit.Select`. After `nil`, its `Cursor` is the option picked. For a value the options do not offer, set its `Input` to a `*teakit.Input` with the unit, placeholder, and check, and read `Input.Value`, which never includes the unit. |
| A question that takes any number of options | Use a `*teakit.MultiSelect`. Its `Checked` slice, one entry per option, changes in place, so it also keeps the choices of a user who goes back. |
| Rows that each hold one value | Use a `*teakit.Choices` with `ChoiceRow` entries. Its `Picked` slice, one entry per row, changes in place, so it also keeps the picks of a user who goes back. After `nil`, act on `Result()`, the values in effect. |
| Picks in several lists that narrow one another | Use a `*teakit.Lanes`. Each `Lane`'s `Pick` changes in place; after `nil`, it is the option picked, or -1 with the typed value in `Text`. |
| A key combination | Set `Key` on a `ChoiceRow`, or use a `*teakit.KeyBinding` for one key alone, whose `Value` is set when the step answers. |
| Several of these screens at once | Use a `*teakit.Tabs` or `*teakit.LeftTabs` whose tabs hold them as pages, which may be containers themselves. Each page keeps its answers in place; one submission covers them all. |
| A form | Use a `*teakit.Form` with `FormField` entries holding `*InputField`s or `*SelectField`s; each `Value` or `Choice` changes in place. Set `Choice` to -1 for a question with no answer yet, which the form does not submit. An `Accept` that reads other fields is sound, since submitting runs every one again. |
| Changes to review | Use a `*teakit.Diff` after the screens that choose what changes, with the lines of every file, which the tool computes, in `Files`. After `nil`, apply them; after `teakit.ErrBack`, ask again. For a short diff beside a question or a form, return `teakit.RenderDiff(files, width)` from its `Body`; print the same to keep it in the scrollback. |
| The leave question alone | Leave `Screen` nil, e.g. for an Exit row; `nil` means the user stayed. |
| A wait | `teakit.Wait(ctx, cfg, work)` shows a spinner beside the title and returns what `work` returns, `context.Canceled` on Esc, or `teakit.ErrInterrupt` on Ctrl+C. |

To hide the shell's earlier text while the wizard runs, wrap the flow in `teakit.AltScreen(ctx, os.Stderr, func(ctx context.Context) error { ... })` and run every screen inside with the flow's `ctx`. Program options, progress, and Ctrl+C between screens are covered in its doc comment.

A full-screen model embeds a step as `teakit.NewStepModel(step)`: call `SetSize` with its box, pass every message to `Update` and run every command it returns, and draw `View`. Once it is `Done`, read `Result`. Ask the terminal for key event types, as `tea.View.KeyboardEnhancements.ReportEventTypes`, so that a held Enter does not go on from a diff. The model can move its own cursor with `teakit.Move`, so its options wrap like a teakit select's.

### Where the details are

Each type's doc comment (`go doc github.com/undervoke/teakit.Choices`) states what its fields take and hold. The demos show each in use: [groups](../cmd/demo-tui/groups.go), [dependencies](../cmd/demo-tui/dependencies.go), [choices](../cmd/demo-tui/choices.go), [keys](../cmd/demo-tui/keys.go), [tabs](../cmd/demo-tui/tabs.go), [column of tabs](../cmd/demo-tui/lefttabs.go), [nested containers](../cmd/demo-tui/nested.go), [lanes](../cmd/demo-tui/lanes.go).

## Style text by its role

teakit styles the parts it draws, so a screen's title, headings, and hints need no style of their own. Give your own text a role instead of a color, so it looks the same in every tool: `teakit.Muted.Render("not installed")`. `go run github.com/undervoke/teakit/cmd/demo-tui@latest styles` shows them all.

A role also works inside text teakit styles, over all of it or a part. `Title: teakit.Warning.Render("Delete the VM?")` makes the title yellow and keeps it bold, and the leave question's title is a warning already.

## Install or update a version

1. Choose an exact tag from [Releases](https://github.com/undervoke/teakit/releases). Read the notes between your current version and the target; a v0 minor release can change the API or key behavior. `go list -m -versions github.com/undervoke/teakit` lists published Go versions.
2. Add the import or make the migration described in the notes, then run the following from the directory containing the consuming `go.mod`. Here `v0.2.0` is an example target:

   ```sh
   go get github.com/undervoke/teakit@v0.2.0
   go mod tidy
   ```

3. In one PR, review the calling code, `go.mod` and `go.sum`, including any change to the Go minimum or transitive versions. Exercise the screens that use teakit.

For automated update PRs, allow `github.com/undervoke/teakit` in a Dependabot `gomod` entry of the consuming repository.

The release archive is for browsing or taking a source snapshot. To verify a download, put the archive and its `SHA256SUMS` in the same directory and run `shasum -a 256 -c SHA256SUMS`. Go installations resolve the tag through the module system and record their own checksums in `go.sum`.

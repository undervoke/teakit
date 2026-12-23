# Using and updating teakit

Add teakit to the Go module that builds your terminal UI. Its module path is `github.com/undervoke/teakit`; its `go.mod` sets the Go and Bubble Tea minimums.

## Adopt the leave question

| Application | Integration |
|---|---|
| A form on a screen stack | Give the `Form` a `Leave` that returns the question's screen, drawn by the tool, such as a `*teakit.Select`, and a function that reports, once it completes, whether the user chose to leave. The form asks it on Ctrl+C, and on Esc with nowhere further back, only while leaving loses changes; Esc on the question leaves, and Ctrl+C on it leaves at once. See the [runnable example](../cmd/demo-tui/leave.go). |
| Inside a full-screen UI | Create a fresh question with `teakit.NewLeave(cfg)` and route input to it until answered. The parent program owns the terminal. Use `question.View()` for the default list and hint, or draw the question in the parent layout. |

The title, explanatory text, and labels belong to the tool.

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

## Adopt the screen stack

For a flow that runs each screen as its own program, call `(&teakit.ScreenStack{Screen: component}).Run(ctx)` and branch on what it returns, as `Run`'s doc comment lists; check `teakit.ErrInterrupt` and `teakit.ErrHome` before `teakit.ErrLeave`, which they wrap. A screen a row or a tab opens goes on the stack over it, and the screen below is drawn again once it closes.

A screen that takes a submission goes in a `teakit.Form`, as one step or several in `Steps`; its doc comment states how it goes on, submits, and leaves, and `Leave` asks as [above](#adopt-the-leave-question). A screen outside a form has nothing to submit: it ends when it completes, and Esc and Ctrl+C leave it without asking.

Two fields tell the stack where its screen stands in the flow:

| Field | Set it when | What it changes |
|---|---|---|
| `Back` | The flow has a page before this one | Esc returns to it at once with `teakit.ErrBack` and asks nothing. Keep the screen's value and show it again when the user comes back to it: it holds what they entered, and a form starts where its cursor was. Where a menu or the home screen is behind, leave it unset, so that Esc ends with `teakit.ErrLeave`, after a form's leave question where it asks one |
| `Home` | A home screen is above this one | Ctrl+C ends with `teakit.ErrHome`, for the tool to show the home screen; without it, with `teakit.ErrInterrupt` |

| Screen | Integration |
|---|---|
| A question that takes one option | Use a `*teakit.Select`. After `nil`, its `Cursor` is the option picked. For a value the options do not offer, set its `Input` to a `*teakit.Input` with the unit, placeholder, and check, and read `Input.Value`, which never includes the unit. |
| A question that takes any number of options | Use a `*teakit.MultiSelect`. Its `Checked` slice, one entry per option, changes in place, so it also keeps the checks of a user who goes back. |
| Values that already exist, one on each row | Use a `*teakit.Rows` whose `Rows` holds a row of each kind: `*ToggleRow`, `*TextRow`, `*OpenRow`, or `*LinkRow`. Its `Picked` slice, one entry per row, changes in place, so it also keeps the picks of a user who goes back. After `nil`, act on `Result()`, the values in effect. Reach a row's own fields, such as `Note`, through the pointer you built it with. |
| Picks and checks in several lists that narrow one another | Use a `*teakit.Fieldset` with `Across` set. A `SelectField` or `CheckField` narrows its options with `Offers`, which reads the other fields; a select field's `Pick` is the option picked, or -1 with a typed value in `Text`; a check field's `Order` lists the checked options in the order the user gave them, which an `OrderField` beside it rearranges. |
| A list the user reorders, edits, and removes from, each change saved at once | Use an `*teakit.OrderField` in a `*teakit.Fieldset`, with every option checked in its `Pool`, a `*CheckField` left out of the fieldset. `Add` ends the list with a row that opens a screen; once it answers, append the new option to the pool's `Options` and `Checked`, and to `Order` where it does not go last. `Opens` and `Answered` edit an option, `Value` and `ValueHead` show a column beside them, and `OnChange` saves the order; its error undoes the change. `Empty` is the text of a list with no option. |
| A key combination | Use a `ToggleRow` with a `*teakit.KeyValue` in a `Rows`, or a `*teakit.KeyBinding` for one key alone, whose `Value` is set once it completes. |
| Two of these screens side by side, where one acts on the other | Use a `*teakit.Split` with the pages in `Left` and `Right`. `OnChange` runs with 0 or 1 after a key changes what that page holds; change the other page there. For a button that submits both, set `Below` to a `*teakit.Select` whose option has `Form: teakit.Submit`. |
| A screen to read or answer before what another asks, both in view | Use a `*teakit.Sequence`, such as a `*teakit.ScrollViewer` with a diff in `First` and a `*teakit.Select` with the submit options in `Next`. |
| Several of these screens at once | Use a `*teakit.Tabs` or `*teakit.LeftTabs` whose tabs hold them as pages, which may be containers themselves. Each page keeps its answers in place. |
| Values the user gives, one question after another | Use a `*teakit.Fieldset` with `FieldsetField` entries holding `*InputField`s, `*SelectField`s, `*CheckField`s, or `*ToggleField`s; each `Value`, `Pick`, `Checked`, or `Picked` changes in place. Set `Pick` to -1 for a question with no answer yet, which the fieldset does not accept. An `Accept` that reads other fields is sound, since submitting runs every one again. |
| File changes to review | Put `teakit.Diff(files)` in a `ScrollViewer` as its `Content`; the tool computes the file differences. For a short diff in a `Body` or to print, use `teakit.RenderScroll(teakit.Diff(files), width)`. |
| Form values to review | To show changes above submit options, return `teakit.RenderScroll(teakit.ValueDiff(form.Changes()), width)` from the review `Select`'s `Body`. Declare the form before the closure so it reads changes when drawn. |
| A wait | `teakit.Wait(ctx, cfg, work)` shows a spinner beside the title and returns what `work` returns, `context.Canceled` on Esc or q, or `teakit.ErrInterrupt` on Ctrl+C. |
| A wait between a form's steps | Put a `*teakit.WaitStep` among the form's `Steps`. Its `Work` runs each time the form reaches it, and the form goes on once `Work` returns nil; an error stays on the step until Esc. Keep what `Work` finds in the tool's own variables, for the steps after to read. |

### A row list or a fieldset

A row list (`Rows`) shows values that already exist, such as settings, each on one line beside its label. Each row is a control of its own kind:

```
❯ Main agent        claude-main
  Review agent      codex-review
  Parallel agents   3
  Research          on
  Terminal          Ghostty ›
```

Declare what Enter does in the enclosing form on the items the tool already draws: `teakit.Option{Label: "Create", Form: teakit.Submit}` or `teakit.Option{Label: "Back · edit", Form: teakit.Back}`. For a review tab with several submit options, read `Select.Cursor` to tell which was used. The [form's key policy](../README.md#keys) applies through nested pages; other keys and items outside a form keep their usual behavior.

A fieldset (`Fieldset`), the questions of a form, takes values, one set after another, each under its title. Up and Down move through the items of every set as through one list, Left and Right go from set to set, Enter does what the set does with it, and once a set takes its answer, by Enter or a number, the fieldset goes on to the next set. In a form's step, Esc comes back the same way; in any other fieldset, it goes out from any set:

```
  Name
  > claude-main

  Parallel agents
  > 3

  Terminal
    1. iTerm
  ❯ 2. Ghostty
    3. Other
```

- A screen that takes one text is a fieldset of one field, which completes on Enter.
- A fieldset shown again starts where its cursor was when it was last shown, so a page the user comes back to stands where it was left. Build a new fieldset for a new entry.
- Put a value the user can predict on one row that Space moves through: a `*ToggleRow`, in a row list or among the rows of a fieldset's `*ToggleField`. List every option where the user has to see them to answer: a `*SelectField` or a `*CheckField` in a fieldset, a `*Select` or a `*MultiSelect` alone.
- For a row whose value has more options than Space can move through comfortably, use an `*OpenRow` that shows a `*Select`.
- The tool decides which of the two a screen is.

To hide the shell's earlier text while the flow runs, wrap the flow in `teakit.AltScreen(ctx, os.Stderr, func(ctx context.Context) error { ... })` and run every screen inside with the flow's `ctx`. Program options, progress, and Ctrl+C between screens are covered in its doc comment.

A full-screen model embeds a screen stack as `teakit.NewScreenStackModel(stack)`: call `SetSize` with its box, pass every message to `Update` and run every command it returns, and draw `View`. Once it is `Done`, read `Result`. Ask the terminal for key event types, as `tea.View.KeyboardEnhancements.ReportEventTypes`, so that a held Enter does not skip a scroll viewer. The model can move its own cursor with `teakit.Move`, so its options wrap like a teakit select's.

### Where the details are

Each type's doc comment (`go doc github.com/undervoke/teakit.Rows`) states what its fields take and hold. The demos show each in use: [groups](../cmd/demo-tui/groups.go), [dependencies](../cmd/demo-tui/dependencies.go), [rows](../cmd/demo-tui/rows.go), [row kinds](../cmd/demo-tui/rowtypes.go), [keys](../cmd/demo-tui/keys.go), [fieldset](../cmd/demo-tui/form.go), [fieldset of toggle and check sets](../cmd/demo-tui/formsets.go), [form over two steps](../cmd/demo-tui/steps.go), [view with nothing to submit](../cmd/demo-tui/view.go), [tabs](../cmd/demo-tui/tabs.go), [column of tabs](../cmd/demo-tui/lefttabs.go), [nested containers](../cmd/demo-tui/nested.go), [fields side by side](../cmd/demo-tui/across.go), [checks side by side](../cmd/demo-tui/acrosschecks.go), [ordered checks](../cmd/demo-tui/ordered.go), [a list edited in place](../cmd/demo-tui/editorder.go), [pages side by side](../cmd/demo-tui/split.go).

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

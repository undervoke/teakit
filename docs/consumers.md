# Using and updating teakit

Add teakit to the Go module that builds your terminal UI. Its module path is `github.com/undervoke/teakit`; it requires Go 1.26.0 and Bubble Tea v2.1.2. Go keeps a higher Bubble Tea version if another dependency in your build requires one.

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

For a wizard that runs each screen as its own program, call `(&teakit.Step{Screen: component}).Run(ctx)`. `Run` erases the screen when the user leaves it and returns `nil` when an option was picked, the form ended, or the user went on from a diff, `teakit.ErrBack` when the user went back, `teakit.ErrInterrupt` on Ctrl+C, and `teakit.ErrLeave` when they otherwise left the flow. `ErrInterrupt` wraps `ErrLeave`, so check it first to end the whole flow on Ctrl+C while Esc goes up a level.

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

Each tool sets `Back` when a previous screen exists, which Esc then returns to, so only the first screen of a flow leaves it. `Unsaved` is set when leaving the flow from such a screen loses something, such as a changed draft; a changed form or value list asks on its own. `Leave` holds the question's wording and hint. Hints such as "esc to go back" are the tool's wording too.

To hide the shell's earlier text while the wizard runs, wrap the flow in `teakit.AltScreen(ctx, os.Stderr, func(ctx context.Context) error { ... })` and run every screen inside with the flow's `ctx`. The flow then runs as one Bubble Tea program on the alternate screen: each runner shows its screen in that program and ignores its own program options, so pass options such as `tea.WithInput` to `AltScreen`. Leave out `tea.WithFilter` there: the program switches screens with its own messages, which the filter would see instead of what the screens receive. The program owns the terminal until the flow returns, so show work in progress with `teakit.Wait` rather than printing. Between screens the last one stays drawn but takes no keys: clearing it would make terminals such as iTerm2 keep it in the scrollback.

Ctrl+C pressed between screens, while the flow works, cancels the flow's context with `teakit.ErrInterrupt` as its `context.Cause`, so that work should stop on it. The next screen then answers as if Ctrl+C was pressed on it: `ErrInterrupt` from `Step.Run` and `Wait`, and `teakit.Interrupt` from `AskLeave`. A termination signal gives the same answers, with or without `AltScreen`.

A full-screen model embeds a step as `teakit.NewStepModel(step)`: call `SetSize` with its box, pass every message to `Update` and run every command it returns, and draw `View`. Once it is `Done`, read `Result`. Ask the terminal for key event types, as `tea.View.KeyboardEnhancements.ReportEventTypes`, so that a held Enter does not go on from a diff. The model can move its own cursor with `teakit.Move`, so its options wrap like a teakit select's.

### Group a list

Set `Options` to `[]teakit.Option{{Label: "…"}}` in a select, multi-select, or select field. An `Option` or `FormField` can point to a `*teakit.Group`; use `parent.Child(label)` for a nested group. A nil group places the item at the root. An unnamed group still separates its run from its neighbors and is a jump target, but adds no header or indent.

Groups and direct items appear in first-appearance order among siblings, with `Tail` groups last. Navigation and numbers follow that order. Read `Cursor`, `Checked`, and `Choice` in input order. `JumpDepth` counts structural levels, including unnamed groups; omit it to jump between root groups. An item above that depth jumps to the nearest group in the requested direction.

Set an item's `Before` or the list's `After` to separator labels. An empty label draws a line. `Before` follows the item when it moves and comes before any headers it introduces, taking the place of the automatic gap. The select input stays last after all groups and before `After`; a form's Submit also follows all groups, before `After`.

### Annotate options and check prerequisites

`Note` follows an option's label. `ReadOnly` gives a reason: the row can be focused but not picked anew in a select or select field, and a checkbox keeps its supplied state. `Excluded` hides the row and its separators without shifting indices. Tools that use exclusion skip those slots when reading the answer; an excluded row cannot satisfy a prerequisite. `Unfocusable` shows the row while the cursor passes over it, without a number: it is never picked or changed, and `a` in a multi-select leaves it as it is.

In a multi-select, put earlier input indices in `Requires`, regardless of display order. Opening or submitting does not repair the supplied `Checked` baseline. Checking an option adds its prerequisite chain. Unchecking a prerequisite normally unchecks its dependents; set `LockDependencies` to refuse while a selected row directly requires it. Automatic checks are retained until explicitly unchecked or removed by a cascade. `Origins` records which checks are direct or automatic; an initially checked row with neither flag starts as direct.

`a` checks every option that is not read-only if the closure succeeds, and `n` clears direct choices, keeping automatic choices and their prerequisites. Clear is refused if it would remove a prerequisite from a read-only checked row. To compute the full closure without opening a screen, call `teakit.CloseChecks(options, checked, origins)` with one flag and origin per option in input order. Set `Direct` for the intended choices, including any checked read-only rows, and `Auto` for retained automatic choices. A failure changes neither slice. See the [dependencies demo](../cmd/demo-tui/dependencies.go).

### Hold one value per row

A `ChoiceRow` embeds an `Option`, so it is grouped, noted, made read-only, and excluded like one. `Values` are what Space moves through, and `Current` is the value the row starts from, its first value when empty. `Picked` holds what the user picked; `Result()` returns the values in effect, which prerequisites may hold back. Pass `Picked` back to reopen the screen where the user left it. Esc asks the leave question while a value differs from its `Current`, before going back or leaving.

`Requires` names earlier rows that must be on, that is, not at one of their `Off` values. While one is off, a row can only stay at its `Current` value or turn off, and it names what it requires. Turning a prerequisite off moves the rows that need it to their `Current` value if that is off, or else to their first `Off` value; a prerequisite that was off from the start leaves them at `Current`. `WhileOff` offers one more value while a prerequisite is being turned off; list the ordinary value first in `Values`. A read-only row keeps its value, and an excluded prerequisite is ignored.

`Edit` takes a new value on `e` without using the terminal; Space then moves through `Values`, the texts the row started from, and those taken. `Format` shows a value and may read other rows. To style a label, render it with a role, such as `teakit.Warning.Render(label)`. `Cells` fill the columns between the label and the value, under the `Columns` headers where a row shown has cells or `Edit`; on a narrow terminal labels are shortened first, then cells give way from the last one. `Align` places each cell column and the value column, with its header, left, centered, or right; the label column stays at the left. A row with `Link` leads to another row: Space and `e` move the focus there instead of changing it, opening the tabs that hold that row's page when a container holds both pages. `OnChange` runs after each change, and once before the first draw, and may set other rows' `Picked` or labels.

Set `Confirm` to ask before answering. It returns a `Confirmation` with the title, a function for the note below a row, and the hint, or an error that refuses the values. A row with a note is listed even when it keeps its value. See the [choices demo](../cmd/demo-tui/choices.go).

### Enter key combinations

A row with `Key` holds a key as `ParseKey` writes it, such as `ctrl+option+f5`, and `e` enters another. On macOS the key is pressed in a window, which also receives Globe and Command combinations and the hotkeys macOS itself uses; Delete there takes the row's first `Off` value, a button takes its default, and Tab types the key instead. Over SSH, on another system, or once a window failed to open, the key is typed below the list. Typing one of `Values`, such as `off`, takes it as it is. A key needs Control, Option, Command, or Globe so that it types no character; `f1` to `f20` stand alone.

`Values` that are `Off` stand for no key, and the others for `DefaultKey`. Every key row, and every row with a `DefaultKey`, competes for its key with the rows of the same `KeyScope`, on every page of a container: two rows that hold one key are marked at once and refused on submission, so two rows can swap keys, and rows that both stand at their default may share one. `CheckKey` runs on each key entered, on the screen's goroutine, so it may read other rows; its error refuses the key and entry goes on, and its warning shows until the next key. `Format` replaces the symbols a key row shows; set `KeyHint` for the hint while a key is typed.

A `KeyBinding` asks for one key. Its `Value` starts the entry at once when it holds no key that can be entered, and Enter is refused until one is. `ParseKey` reads a key in any modifier order and case, with aliases such as `command+enter`, and returns its macOS virtual key code, modifier flags, and the character it types; `DecodeKey` reads one from a code and flags, and `FormatKey` shows one with the symbols of macOS, such as `⌃⌥F5`. See the [keys demo](../cmd/demo-tui/keys.go).

### Put screens in tabs

A container's `Tabs` hold pages: a `*MultiSelect`, `*Choices`, `*Form`, `*Diff`, or another `*Tabs` or `*LeftTabs`. A `*Tabs` inside another shows as sub-tabs; a `*LeftTabs` lists its tabs under the labels of its `Sections`. A `Select` is no page, because it answers on Enter; use a select field or a value row instead. Every page starts when the container does and keeps its answers, its cursor, and its scroll position while the screen is up.

A page that answers, such as a multi-select on Enter or a form from its Submit row, submits every page. Set `Submit` for a last tab, or the last item of a column, that submits them or, as Cancel, leaves. `Confirm` on the container runs on each submission, and its `Confirmation` lists the rows of every `Choices` page that change, under the labels of their tabs and sections; `Confirmation.Note` receives the page and the row. The submit tab, and the panel beside a column's submit item, show that list in place, so their Submit submits at once. Set `Review` instead for a check that takes time, such as a dry run: it runs in the background while the submit entry is shown, with a context that ends when the user leaves it or the screen, and Submit waits for its result, which stays until a value changes. A page that answers without `Confirm` then opens the submit entry. Put `Title`, `Body`, `Submit`, and `Confirm` on the container the `Step` shows. A page's title and body show inside its frame, and its message and hint below the screen while it has the focus; a page without a hint shows its nearest container's. Read `Active` to learn which tab was shown last. Prerequisites stay within a page. See the [containers demo](../cmd/demo-tui/containers.go).

Set `Search` on a container to a placeholder for a search box above its tabs or column. Each typed term must occur in a row's label, note, `Keywords`, or group labels, or in the labels of the tabs and sections between the box and the row's page; case is ignored. The box narrows the rows of `Choices` and `MultiSelect` pages, and hides tabs and sections left with none; other pages stay. Nested boxes apply all their queries, and a box stays reachable while the boxes around it let any row below it through. Hidden rows keep their values and still count for prerequisites, key clashes, the confirmation, and submission. `SearchHint` replaces the hint while the box has the focus.

### Pick across lanes

A `Lanes` shows one `Lane` per list side by side, each taking one pick. Set each `Pick` to -1, or to the option to start from; picks change in place, so they stay for a user who goes back.

`Shows` decides which options a lane offers, reading the other lanes' `Pick` and `Text` from the `Lanes`. It runs again after every pick, and a pick it no longer offers is undone, so the answer never holds a combination the tool does not offer. Lanes that read each other's picks narrow each other; a lane that reads another, which does not read it back, narrows by it alone, as a variant lane narrows by the model while every variant leaves the models as they are. Space undoes a pick, which two lanes narrowing each other need to change both. A lane that offers no option it can pick needs no pick.

`Search` puts a search box above a lane's options, which matches as a container's does. `Typed` adds a last row with the search text, noted with `Typed`, for a value the options do not offer; picking it sets `Text`. Without `Submit`, the Enter that leaves every lane picked answers; with it, a row below the lanes does. Lanes take the width their options need, the widest narrowed first, and give way to one lane at a time where one would be narrower than 20 columns. See the [lanes demo](../cmd/demo-tui/lanes.go).

## Style text by its role

teakit styles the parts it draws, so a screen's title, headings, and hints need no style of their own. Give your own text a role instead of a color, so it looks the same in every tool: `teakit.Muted.Render("not installed")`. `go run github.com/undervoke/teakit/cmd/demo-tui@latest styles` shows them all.

A role also works inside text teakit styles, over all of it or a part. `Title: teakit.Warning.Render("Delete the VM?")` makes the title yellow and keeps it bold, and the leave question's title is a warning already.

## Install or update a version

1. Choose an exact tag from [Releases](https://github.com/undervoke/teakit/releases). Read the notes between your current version and the target; a v0 minor release can change the API or key behavior. `go list -m -versions github.com/undervoke/teakit` lists published Go versions.
2. Add the import or make the migration described in the notes, then run the following from the directory containing the consuming `go.mod`. Here `v0.2.0` is an example target:

   ```sh
   go get github.com/undervoke/teakit@v0.2.0
   go mod tidy
   go list -m github.com/undervoke/teakit
   go test ./...
   ```

3. In one PR, review the calling code, `go.mod` and `go.sum`, including any change to the Go minimum or transitive versions. Exercise the affected screen in the app: open its question, press Enter to stay, reopen it, and press Esc to leave. Each app ships the update on its own release cycle. Revert the whole update PR to roll back the code and dependency versions together.

For automated update PRs, enable Dependabot's `gomod` ecosystem **in the consuming repository**. For a root module, add this entry under `updates` in `.github/dependabot.yml` (or use the whole file for a new configuration):

```yaml
version: 2
updates:
  - package-ecosystem: gomod
    directory: /
    schedule:
      interval: weekly
    allow:
      - dependency-name: github.com/undervoke/teakit
```

Set `directory` to the directory of the consuming `go.mod` for a nested module. If a Go update entry already covers that directory, use that entry and include teakit in its allow list if it has one.

The release archive is for browsing or taking a source snapshot. To verify a download, put the archive and its `SHA256SUMS` in the same directory and run `shasum -a 256 -c SHA256SUMS`. Go installations resolve the tag through the module system and record their own checksums in `go.sum`.

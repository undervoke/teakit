# teakit

Bubble Tea components with one set of key conventions, shared by my terminal tools. It is built for my own projects: the API may change at any time, and versions stay at v0.

Run a question, fieldset, or scroll viewer with `ScreenStack{Screen: component}`, and put a screen that takes a submission in a `Form`, which goes through its steps and asks the tool's **leave question** before leaving loses changes. Show a cancellable wait with `Wait`, or as a form's step with `WaitStep`. The **screen stack** can use the alternate screen so the shell's earlier text stays hidden. See [using and updating teakit](docs/consumers.md) for integration, version selection, and update PRs.

Try every component and see the code behind it. Name a component, such as `select`, to go straight to it, or `styles` to see each role's look. A last argument of `altscreen` runs it on the alternate screen.

```sh
go run github.com/undervoke/teakit/cmd/demo-tui@latest   # the latest release
go tool demo-tui                                         # this checkout
```

Tagged versions, migration notes, and CI-built source archives are on [GitHub Releases](https://github.com/undervoke/teakit/releases). Maintainers: [cutting a release](docs/releasing.md).

## Scope

teakit fixes what must behave the same in every tool, and each tool supplies what differs.

| teakit fixes | Each tool supplies |
|---|---|
| The key meanings below | Keys of its own |
| When a form asks before leaving: on Ctrl+C, or when going back from the first step, only while leaving loses changes; and an embeddable leave question's answers, highlighted option, and default view (`LeaveModel`) | The question's screen, its wording, and what leaving loses besides the steps' own changes |
| `ScrollViewer` reads long content by row or page, pinning its current anchor if there is one | Content and its anchors, and what going on from the viewer does |
| File diffs (`Diff`) and value diffs (`ValueDiff`) for a viewer, a `Body`, or printing; `Form.Changes()` gathers changed rows from started steps | File differences, and whether and where to show a form's changes |
| Questions with numbered options that take one option (`Select`) or any number of them (`MultiSelect`), fieldsets (`Fieldset`) of text, select, check, and toggle fields, all of which scroll on a short terminal; cancellable waits; and text wrapping | What its screens show, and which answers it accepts |
| Nested group order, pinned headers, and separators for options, rows, and fieldset fields | Group labels and membership, item input order, jump depth, and separator wording |
| Option notes, read-only rows, rows the cursor passes over, and checkbox prerequisite closure | Notes, reasons, which rows the cursor passes over, prerequisites, and whether removal cascades or is locked |
| Two pages side by side (`Split`) within one of four borders (`Border`), each showing only itself where the terminal is too narrow, and a third that stays under both (`Split.Below`) | The pages, the border, and what a change in one does to the others |
| Two pages one above the other, taken in order (`Sequence`), within one of four borders (`Border`), the one without the focus drawn faint, and only the one with it where the terminal is too short for both | The pages and the border |
| Containers that show those screens one at a time: tabs (`Tabs`) and columns of tabs (`LeftTabs`) nested in any order, with favorites and tabs that open another screen | The pages and how they nest, and their labels and descriptions |
| Fieldset fields side by side (`Fieldset.Across`), each column scrolling on its own within one of four borders (`Border`), stacked where the terminal is too narrow; options a field offers narrowed by what the others hold; a typed value in a select field; and the order of a check field's checks (`OrderField`), with a value beside each in a column and a screen each opens; and a last row of an order or check field that opens a screen to add an option (`AddRow`) | The fields, the border, how one narrows the others, whether a typed value is offered, what an order field's option and an add row open, and which changes to the order are refused |
| A search filter in a box above what it narrows, hidden until the user calls it with /, that narrows a list of options or rows, or on tabs the rows of every page below | Which lists and tabs offer one (`Filter`), which of those keep its box shown while it is off (`FilterShown`), and the keywords an option or a row matches besides its label, note, and groups |
| Rows that are each a control of their own kind (`Rows`): rows that move through their values (`ToggleRow`), each a value that stands for itself (`Text`), opens a screen on enter (`OpenValue`), or holds a key entered on enter (`KeyValue`), links to other rows (`LinkRow`), text edited in place (`TextRow`), and rows that open a screen (`OpenRow`); rows turned off with their prerequisites, changed values in color, and aligned columns | The rows and their kinds, the values and which of them leave a row off, how a value is edited and shown, the screen a row opens, and which values submission refuses |
| Key combinations as macOS knows them (`Key`, `ParseKey`, `DecodeKey`, `FormatKey`), entered for a row's key value (`KeyValue`) or alone (`KeyBinding`): pressed in a window on macOS and typed elsewhere; rows that hold the same key are marked and refused on submission | Each row's default key and scope, how many keys it may hold, and the check that refuses a key or warns about it |
| An input, in a select or a fieldset: sized to its text, with its placeholder only until there is text, the unit as a fixed suffix, and without a unit the user types after the number | The unit, the placeholder, validation, and the form in which it stores the value |
| The roles a text can have (`Header`, `Subhead`, `Focus`, `Chosen`, `Muted`, `Success`, `Warning`, `Error`), each one's look, the role of each part of its screens, and the background behind the label of a `Submit` item at the cursor that shows no value | Which of its own words have a role |
| When a form checks what it holds: every step shown on submit, and a text field also on Enter; a field hidden by what the others hold is skipped | The check, which may read the other fields, when a field shows, and what the submission itself refuses (`Form.Accept`) |
| A wait as a form's step (`WaitStep`): a spinner while the work runs, the work's error in its place, the work run again each time the form reaches the step, and going back passing over it | The work, the wording of its error, and what its result changes in the steps after |
| A screen stack (`ScreenStack`) that runs a screen as its own program, opens screens over it and draws it again when they close, and erases it when the user leaves it; a form (`Form`) that goes through its steps, submits them, and leaves them without drawing controls of its own; a form opened over another closes alone and returns to it | The flow between screens, the items drawn and declared as `Submit` or `Back` with `Option.Form`, whether to use the stack or a full-screen model, whether the flow runs on the alternate screen, validation of its own values, and the wording of its screens and key hints |

## Keys

A letter (k/j, h/l, g/G, q/Q, a/n, d) acts only where it is not typed as text. Moving wraps around at both ends unless a row says it stops.

| While | Key | Meaning |
|---|---|---|
| Anywhere | Esc, or q/Q | Go back the way Enter went on. Where Enter has not gone on, return at once to the form's step before, or the page before in the flow, which keep what was entered; where there is none, leave, in a form asking first when leaving loses changes |
| Anywhere | Esc with something open | First put back a text row being edited, release a search filter that is on, or cancel a wait; on a screen a row opened, come back to the rows as they were |
| Anywhere | Enter | Do what the place does with it. Once the screen's selection is complete, a form goes on to its next step and submits from its last, and a screen outside a form ends with what it holds |
| In a form, on an item declared `Option.Form: Submit` | Enter | Check the form's step and go on to the next, or from the last check every step and submit |
| In a form, on an item declared `Option.Form: Back` | Enter | Go back a form step, or from the first leave, using the same leave question as Esc |
| On a wait step | Esc, or q/Q | Cancel the work if it runs, and go back as anywhere. A failed wait keeps its error on the step until then |
| In a form, on the step after a wait step | Esc, or q/Q | Go back past the wait step, which runs its work again when the form next reaches it |
| Anywhere | Ctrl+C | Leave the form, asking first when leaving loses changes; a form opened over another closes alone and returns to it. Outside a form, leave the flow at once, for the home screen where the tool has one. It leaves at once on the leave question, during a wait and, on the alternate screen, between screens |
| Anywhere outside text | / | Call the search filter of the place that holds the focus, where the tool offers one, in its box above what it narrows: a select, a multi-select, a fieldset's set of options or rows, or a row list. On tabs or a column, and in a page without a filter of its own, call the filter of the nearest tabs around that offer one, which narrows the rows of every page below and hides the tabs left with none. With that filter already on, go on typing in its query |
| In a list of options or rows | Up/Down, k/j | Move between the options or rows |
| In a list of options or rows | Left/Right, h/l | Move up to 10 items, stopping sooner at the first item of a group at the chosen depth, and at the ends |
| In a list of options | A number | Choose that option in display order; with more than nine options, a digit waits for a second digit or Enter. It only moves there in a multi-select, a check field, an order field, and onto a select's input; in a fieldset's select field it picks that option |
| In a multi-select or a check field | Space, x | Check or uncheck the option at the cursor |
| In a multi-select or a check field | a / n | Check every option that is not read-only / clear direct checks, keeping automatic ones |
| In a fieldset's select field | Space | Pick the option at the cursor or undo its pick, staying in the field |
| In a row list or a toggle field | Space | Take the row's next value, or do what e does on a row that has no values to move through |
| In a row list or a toggle field | e | Act on the value the row stands at: enter a key at a key value, or show the screen of a value that opens one; edit a text row in place, or show the screen of a row that opens one; on another row, the same as Space |
| In a row list or a toggle field | Enter | On a row that e edits or opens, do what e does, and the answer waits. On another row, a row list completes and a toggle field takes its answer |
| In a fieldset | Up/Down, k/j | Move through the items of every set as through one list; fields laid across are each a list of their own |
| In a fieldset | Left/Right, h/l | Move as in a list inside the set, then to the set before or after as Tab does, stopping at the ends; fields laid across stay in their column |
| In a fieldset | Tab / Shift+Tab | Go to the set after or before, stopping at the ends, from text too: onto a select field's pick, and elsewhere onto the first item |
| In a fieldset | Enter | Do what the set does with it. Once a set takes its answer, by Enter or a number, go on to the next set as Tab does, and from the last set complete the fieldset |
| In a fieldset that is a form's step | Esc, or q/Q | Go to the set before, on the item its cursor was on; from the first set, as anywhere. In any other fieldset, one in tabs or a `Split` included, go out from any set |
| In a fieldset's text field | Typing | Goes into the text, letters and / included; elsewhere in a fieldset they act as keys |
| In an order field | Shift+Up/Down | Move the option at the cursor up or down, stopping at the ends |
| In an order field | d or Delete | Remove the option at the cursor, which unchecks it in its check field |
| In an order field whose options open a screen, and on the add row of an order or check field | Enter, Space, or e | Show the screen of the option or row at the cursor; the answer waits |
| While a text row is edited | Any key | Goes into the text, letters and Left/Right included. Enter takes the text once it passes its check, and Esc puts back what the row had |
| While typing in a search filter | Any key | Goes into the query, which narrows as it is typed. Enter and Down apply it and go to the first match, Up to the last, and on tabs to the tabs; they do nothing while nothing is shown to go to, and with an empty query they do what Esc does |
| With a search filter on | Esc | Release it first, typed in or applied: its query is cleared and its box hidden, unless the tool keeps it shown. While typing, the focus goes back where / found it; with the query applied, it stays where it is. With the filters of a page and of the tabs around it both on, the page's goes first |
| With a search filter applied | Enter | In a select, a multi-select, or a fieldset's set, the Enter that takes the selection, or the number that picks as Enter does, also releases the filter, whether or not the selection is accepted. In a row list and on tabs, only Esc releases it |
| On tabs | Left/Right, h/l | Move to the tab before or after |
| On tabs | Down, Space, or Enter | Go into the active tab's page or sub-tabs, or show the screen it opens |
| On tabs, or past the first item of a page below tabs or the first tab of a nested column | Up | Go to what is above: the tabs, or the container around. On the outermost tabs, wrap around to the last row |
| Past the last item of a page below tabs, or the last tab of a nested column | Down | Wrap around to the outermost tabs |
| In tabs or their pages, outside text | Home/End, \[ / \] | Switch the tabs (`Tabs`) nearest the focus to the tab before or after, a column of tabs there included. From a page, the focus goes onto those tabs, so that the next press switches them again and not the tabs inside the new page |
| In a column of tabs | Up/Down, k/j | Move between the tabs |
| In a column of tabs | Left/Right, h/l | Go to the first tab of the section before or after, stopping at the ends |
| In a column of tabs | Enter | Go into the active tab's page, or show the screen it opens |
| In a column of tabs | Space | Show or hide the panel with the active tab's page, which starts hidden |
| In a column with favorites | f | Move the tab at the cursor under the favorites, or back to its section |
| On the top item of a page beside a column | Left, h | Go to the column |
| In a column of tabs or its pages, outside text | PgUp/PgDn, { / } | Switch the column of tabs (`LeftTabs`) nearest the focus to the tab before or after, tabs there included. From a page, the focus goes onto that column, which keeps the new tab's page shown beside it |
| In a container | Esc or Backspace | Go out one level: from a page to its tabs, from tabs to the container around. On the outermost tabs, Esc does what it does anywhere and Backspace nothing |
| In two pages side by side (`Split`), outside text | Tab / Shift+Tab | Move to the next page or the one before: left, right, and the one below them if there is one |
| In the first page of a `Sequence` | Enter | Where it completes the page, move to the next page, which a held Enter does not answer |
| In the next page of a `Sequence` | Esc, or q/Q, or Backspace in a container | Go back to the first page, as it was left |
| In a scroll viewer | Up/Down, k/j | Scroll a row |
| In a scroll viewer | Left/Right, h/l | Jump between anchors, such as file heads in a diff |
| In a scroll viewer | Home/End, g/G, PgUp/PgDn | Go to the top or bottom, or scroll a page; the focused viewer takes these keys before its tabs do |
| In a scroll viewer | Enter | Complete the viewer; a held Enter does not |
| In text | Left/Right | Move within the text |
| On the leave question | Esc, or q/Q unless the tool gives them an answer | Confirm leaving immediately |
| While the key window is up | Any key in the terminal | Does nothing but Esc, which gives up on it |

The leave question starts on the option to stay, so Enter keeps the user where they were.

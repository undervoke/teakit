# teakit

Bubble Tea components with one set of key conventions, shared by my terminal tools. It is built for my own projects: the API may change at any time, and versions stay at v0.

Start with the **leave question**: embed it in a full-screen model or run it as an inline wizard step. Run a question, form, or diff with `Step{Screen: component}`, or show a cancellable wait with `Wait`. The **step runner** can use the alternate screen so the shell's earlier text stays hidden. See [using and updating teakit](docs/consumers.md) for integration, version selection, and update PRs.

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
| The leave question's answers, highlighted option, and default view | When to ask (always, or only with unsaved changes), the question's wording, and its layout, styles, and key hints in the tool |
| A diff's layout, file after file, as a screen to read (`Diff`) and as text to print | The diff's content, how the user chooses what goes into it, and what going on from it does |
| Questions with numbered options that take one option (`Select`) or any number of them (`MultiSelect`), forms (`Form`) of text, select, check, and toggle fields, all of which scroll on a short terminal; cancellable waits; and text wrapping | What its screens show, and which answers it accepts |
| Nested group order, pinned headers, and separators for options, rows, and form fields | Group labels and membership, item input order, jump depth, and separator wording |
| Option notes, read-only rows, rows the cursor passes over, and checkbox prerequisite closure | Notes, reasons, which rows the cursor passes over, prerequisites, and whether removal cascades or is locked |
| Containers that show those screens one at a time: tabs (`Tabs`) and columns of tabs (`LeftTabs`) nested in any order, with favorites, tabs that open another screen, and one submission over every page, with the changes listed at the submit item | The pages and how they nest, their labels and descriptions, and what submission lists, reviews, and refuses |
| Lists side by side (`Lanes`) that each take one pick, any number of checks, or the order of another lane's checks, where what one lane holds narrows the others, with a typed value in a pick lane | The lanes, their kinds and options, how one narrows the others, and whether a typed value or a Submit row is offered |
| A search filter, hidden until the user calls it with /, that narrows a list of options or rows, or on tabs the rows of every page below | The keywords an option or a row matches besides its label, note, and groups |
| Rows that are each a control of their own kind (`Rows`): rows that move through their values (`ToggleRow`, `EditRow`, `KeyRow`), links to other rows (`LinkRow`), text edited in place (`TextRow`), and rows that open a screen (`OpenRow`); rows turned off with their prerequisites, changed values in color, aligned columns, and a Submit row of its own where a row takes Enter and no container submits the list | The rows and their kinds, the values and which of them leave a row off, how a value is edited and shown, the screen a row opens, and which values submission refuses |
| Key combinations as macOS knows them (`Key`, `ParseKey`, `DecodeKey`, `FormatKey`), entered for a key row (`KeyRow`) or alone (`KeyBinding`): pressed in a window on macOS and typed elsewhere; rows that hold the same key are marked and refused on submission | Each row's default key and scope, how many keys it may hold, and the check that refuses a key or warns about it |
| An input, in a select or a form: sized to its text, with its placeholder only until there is text, the unit as a fixed suffix, and without a unit the user types after the number | The unit, the placeholder, validation, and the form in which it stores the value |
| The roles a text can have (`Header`, `Subhead`, `Focus`, `Chosen`, `Muted`, `Success`, `Warning`, `Error`), each one's look, and the role of each part of its screens | Which of its own words have a role |
| When a form checks its fields: all of them on submit, and a text field also on Enter; a field hidden by what the others hold is skipped | The check, which may read the other fields, and when a field shows |
| An optional runner that runs each screen as its own program and erases the screen when the user leaves it | The flow between screens, when leaving loses something, whether to use the runner or a full-screen model, whether the flow runs on the alternate screen, validation of its own values, and the wording of its screens and key hints |

A behavior becomes a tool-supplied setting only when two tools actually need it to differ; until then it stays fixed here.

## Keys

A letter (k/j, h/l, g/G, q/Q, a/n, d) acts only where it is not typed as text. Moving wraps around at both ends unless a row says it stops.

| Key | Meaning |
|---|---|
| Up/Down, k/j | Move between options, rows, or a column's tabs; in a form, through the items of every set as through one list, then the Submit row. A diff scrolls a row |
| Left/Right, h/l | Jump to the first item of the previous or next group at the chosen depth; without groups, move a page, stopping at the ends. In a form, each set is such a group, around the groups its items are in; in a column of tabs, go to the first tab of the section before or after, stopping at the ends. On tabs, move to the tab before or after. In a diff, Left/Right go to the file before or after; in text, they move within it |
| Home/End, and \[ / \] outside text | Switch the tabs (`Tabs`) nearest the focus to the tab before or after, with the focus on them or anywhere in their pages, a column of tabs there included. From a page, the focus goes onto those tabs, so that the next press switches them again and not the tabs inside the new page |
| PgUp/PgDn, and { / } outside text | Switch the column of tabs (`LeftTabs`) nearest the focus to the tab before or after, with the focus on the column or anywhere in its pages, tabs there included. From a page, the focus goes onto that column, which keeps the new tab's page shown beside it |
| Home/End, g/G, PgUp/PgDn in a diff | Go to its top or bottom, and scroll a page: with the focus in a diff, it takes these keys before the tabs around it. PgUp/PgDn also scroll the changes with the focus on a submit tab's rows |
<!-- dinyd-lock -->
<!-- /dinyd-lock -->

| Enter | In a form, take the item at the cursor where the set takes one, picking a select field's option or checking a text field's text, then go on to the first item of the next set, and from the last set to the Submit row. In a row list or a multi-select with a Submit row or a submit item in view, change the item as e does in a row list and Space in a multi-select. On the Submit row or item, submit. Without one, answer with what the screen holds; in a diff, go on to what the tool does next |
| A held Enter | Does not go on from a diff |
| Space | Check or uncheck the option at the cursor of a multi-select, a check lane, or a check field. In a row list or a toggle field, take the row's next value, or do what e does on a row that has no values to move through |
| x in a multi-select or a check field | The same as Space |
| e in a row list or a toggle field | Edit a row that has an edit function, enter a key for a key row, edit a text row in place, or show the screen of a row that opens one; on another row, the same as Space |
| While a text row is edited | Every key goes into the text, letters and Left/Right included. Enter takes the text once it passes its check, and Esc puts back what the row had |
| a / n in a multi-select, a check lane, or a check field | Check every option that is not read-only / clear direct checks, keeping automatic ones |
| A number | Choose that option in display order; with more than nine options, a digit waits for a second digit or Enter. It only moves there in a multi-select, a check lane, an order lane, a check field, and onto a select's input; in a form's select field it picks that option |
| Typing on a form's text field | Goes into the text, letters and / included; elsewhere in a form they act as keys |
| Tab / Shift+Tab | In a form, move to the next or previous field; on tabs, to the tab before or after |
| While the key window is up | Keys in the terminal do nothing but Esc, which gives up on it |
| Esc, or q/Q | Go back the way Enter went on: in a form, to the set before, on the item its cursor was on, and from the Submit row to the last set. From a form's first set, and on any other screen, return at once to the page before in the flow, which keeps what was entered; where there is none, leave, asking first when the screen's own changes would be lost or the tool says leaving loses something |
| Esc with something open | First put back a text row being edited, release a search filter that is on, or cancel a wait; on a screen a row opened, come back to the rows as they were |
| Esc, or q/Q unless the tool gives them an answer, on the leave question | Confirm leaving immediately |
| Esc or Backspace in a container | Go out one level: from a page to its tabs, from tabs to the container around. On the outermost tabs, Esc does what it does on any screen and Backspace nothing |
| Down, Space, or Enter on tabs; Enter in a column | Go into the active tab's page or sub-tabs, or show the screen it opens |
| Space or Enter on a submit tab's row; Enter on a column's submit item | Submit every page; Cancel leaves as Esc does on the outermost tabs |
| Space in a column of tabs | Show or hide the panel with the active tab's page, which starts hidden |
| Up on tabs, past the first item of a page below tabs, or past the first tab of a nested column | Go to what is above: the tabs, or the container around. On the outermost tabs, wrap around to the last row |
| Down past the last item of a page below tabs, or the last tab of a nested column | Wrap around to the outermost tabs |
| Left, h on the top item of a page beside a column | Go to the column |
| f in a column with favorites | Move the tab at the cursor under the favorites, or back to its section |
| / outside text | Call the search filter of the place that holds the focus, on a line above what it narrows: a select, a multi-select, a lane that picks or checks, a form's set of options or rows, or a row list. On tabs or a column, and in a page without a filter of its own, call the filter of the tabs around, which narrows the rows of every page below and hides the tabs left with none. With that filter already on, go on typing in its query |
| While typing in a search filter | Keys go into the query, which narrows as it is typed. Enter and Down apply it and go to the first match, Up to the last, and on tabs to the tabs; they do nothing while nothing is shown to go to, and with an empty query they do what Esc does. In a lane, Tab/Shift+Tab still move between the lanes, keeping the query, and Home/End move within it |
| Esc with a search filter on | Release it first, typed in or applied: its query is cleared and its line hidden. While typing, the focus goes back where / found it; with the query applied, it stays where it is. With the filters of a page and of the tabs around it both on, the page's goes first |
| Enter with a search filter applied | In a select, a multi-select, a form's set, or a lane, the Enter that takes the selection, or the number that picks as Enter does, also releases the filter, whether or not the selection is accepted. In a row list and on tabs, only Esc releases it |
| Home/End, Tab/Shift+Tab in lanes | Move between the lanes, around the ends and through a Submit row |
| Enter in a lane | In a pick lane, pick the option at the cursor first. Go to the lane on the right while a lane right of this one has something to pick; otherwise answer once every lane is satisfied, or go to the Submit row. The first lane that is not satisfied gets the focus, with why |
| Space in a lane | In a pick lane, pick the option at the cursor or undo its pick; in a check lane, check or uncheck it. Either stays in the lane |
| Shift+Up/Down in an order lane | Move the option at the cursor up or down, stopping at the ends |
| d or Delete in an order lane | Remove the option at the cursor, which unchecks it in its check lane |
| Esc or Backspace in a lane | Go to the lane on the left, or from the Submit row to the last lane. On the first lane, Esc does what it does on any screen and Backspace nothing |
| Ctrl+C | Leave the flow from any screen, for the home screen where the tool has one. It asks first when the changes of the screen, or of a screen it opened, would be lost, or the tool says leaving loses something; it leaves at once on the leave question, during a wait and, on the alternate screen, between screens |

The leave question starts on the option to stay, so Enter keeps the user where they were.

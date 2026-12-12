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
| Questions with numbered options that take one option (`Select`) or any number of them (`MultiSelect`), each with an optional search box, forms (`Form`) of text, select, check, and toggle fields, all of which scroll on a short terminal; cancellable waits; and text wrapping | What its screens show, and which answers it accepts |
| Nested group order, pinned headers, and separators for options, rows, and form fields | Group labels and membership, item input order, jump depth, and separator wording |
| Option notes, read-only rows, rows the cursor passes over, and checkbox prerequisite closure | Notes, reasons, which rows the cursor passes over, prerequisites, and whether removal cascades or is locked |
| Containers that show those screens one at a time: tabs (`Tabs`) and columns of tabs (`LeftTabs`) nested in any order, with search, favorites, tabs that open another screen, and one submission over every page, with the changes listed at the submit item | The pages and how they nest, their labels and descriptions, and what submission lists, reviews, and refuses |
| Lists side by side (`Lanes`) that each take one pick, any number of checks, or the order of another lane's checks, where what one lane holds narrows the others, with a search box per lane and a typed value in a pick lane | The lanes, their kinds and options, how one narrows the others, and whether a typed value or a Submit row is offered |
| Rows that are each a control of their own kind (`Rows`): rows that move through their values (`ToggleRow`, `EditRow`, `KeyRow`), links to other rows (`LinkRow`), text edited in place (`TextRow`), and rows that open a screen (`OpenRow`); rows turned off with their prerequisites, changed values in color, aligned columns, and a Submit row of its own where a row takes Enter and no container submits the list | The rows and their kinds, the values and which of them leave a row off, how a value is edited and shown, the screen a row opens, and which values submission refuses |
| Key combinations as macOS knows them (`Key`, `ParseKey`, `DecodeKey`, `FormatKey`), entered for a key row (`KeyRow`) or alone (`KeyBinding`): pressed in a window on macOS and typed elsewhere; rows that hold the same key are marked and refused on submission | Each row's default key and scope, how many keys it may hold, and the check that refuses a key or warns about it |
| An input, in a select or a form: sized to its text, with its placeholder only until there is text, the unit as a fixed suffix, and without a unit the user types after the number | The unit, the placeholder, validation, and the form in which it stores the value |
| The roles a text can have (`Header`, `Subhead`, `Focus`, `Chosen`, `Muted`, `Success`, `Warning`, `Error`), each one's look, and the role of each part of its screens | Which of its own words have a role |
| When a form checks its fields: each when the user locks it, and all of them on submit; a field hidden by what the others hold is skipped | The check, which may read the other fields, and when a field shows |
| An optional runner that runs each screen as its own program and erases the screen when the user leaves it | The flow between screens, when leaving loses something, whether to use the runner or a full-screen model, whether the flow runs on the alternate screen, validation of its own values, and the wording of its screens and key hints |

A behavior becomes a tool-supplied setting only when two tools actually need it to differ; until then it stays fixed here.

## Keys

A letter (k/j, h/l, g/G, q/Q, a/n, d) acts only where it is not typed as text. Moving wraps around at both ends unless a row says it stops.

| Key | Meaning |
|---|---|
| Up/Down, k/j | Move between options, rows, or a column's tabs. A form stops at its first field and at its Submit row or last field, and wraps inside an open field; a diff scrolls a row |
| PgUp/PgDn | Jump to the first item of the previous or next group at the chosen depth; without groups, move a page, stopping at the ends. In a form, go to the field before or after, at its first item or at a select field's answer, stopping at the first field and at the Submit row or last field. Scroll a page in a diff and on a submit tab |
| Home/End, g/G in a diff | Go to its top or bottom |
| Left/Right, h/l | Switch to the tab before or after, also from a page, where the focus stays in the pages. In a diff outside tabs, go to the file before or after; in text, move within it |
<!-- dinyd-lock -->
<!-- /dinyd-lock -->

| Enter | With a Submit row or a submit item in view, act on the item at the cursor: open a field, lock an open field's answer and open the next, or change the item as e does in a row list and Space in a multi-select; on the Submit row or item, submit. Without one, answer with what the screen holds; in a diff, go on to what the tool does next |
| A held Enter | Does not go on from a diff |
| Space | Check or uncheck the option at the cursor of a multi-select, a check lane, or a check field. In a row list or a toggle field, take the row's next value, or do what e does on a row that has no values to move through. On a shut check or toggle field, open it at its first item |
| x in a multi-select | The same as Space |
| e in a row list or a toggle field | Edit a row that has an edit function, enter a key for a key row, edit a text row in place, or show the screen of a row that opens one; on another row, the same as Space |
| While a text row is edited | Every key goes into the text, letters and Left/Right included. Enter takes the text once it passes its check, and Esc puts back what the row had |
| a / n in a multi-select, a check lane, or a check field | Check every option that is not read-only / clear direct checks, keeping automatic ones |
| A number | Choose that option in display order; with more than nine options, a digit waits for a second digit or Enter. It only moves there in a multi-select, a check lane, an order lane, a check field, and onto a select's input; in a form it opens the select or check field at the cursor, and a select field locks that option |
| Typing on a form's text field | Open it with what is typed. A text field takes letters and / shut or open; elsewhere in a form they act as keys |
| Tab / Shift+Tab in a form | Move to the next or previous field; from an open field, Tab is Enter |
| While the key window is up | Keys in the terminal do nothing but Esc, which gives up on it |
| Esc, or q/Q | Return to the previous screen, or leave where there is none. Either asks first when the screen's own changes would be lost; leaving also asks when the tool says it loses something |
| Esc with something open | First undo and close an open form field, put back a text row being edited, clear a search box's query, or cancel a wait; on a screen a row opened, come back to the rows as they were |
| Esc, or q/Q unless the tool gives them an answer, on the leave question | Confirm leaving immediately |
| Esc or Backspace in a container | Go out one level: from a page to its tabs, from tabs to the container around. In a column whose panel shows, Esc hides the panel first. On the outermost tabs, Esc does what it does on any screen and Backspace nothing |
| Down, Space, or Enter on tabs; Right or Enter in a column | Go into the active tab's page or sub-tabs, or show the screen it opens |
| Space or Enter on a submit tab's row; Right or Enter on a column's submit item | Submit every page; Cancel leaves as Esc does on the outermost tabs |
| Space in a column of tabs | Show or hide the panel with the active tab's page, which starts hidden |
| Up on tabs, past the first item of a page below tabs, or past the first tab of a nested column | Go to what is above: the search box, the tabs, or the container around. On the outermost tabs without a box, wrap around to the last row |
| Down past the last item of a page below tabs, or the last tab of a nested column | Wrap around to the outermost tabs |
| Left, h in a page beside a column; in a column inside a container | Go to the column; go out to the container around |
| f in a column with favorites | Move the tab at the cursor under the favorites, or back to its section |
| / outside text | Open the nearest search box above the focus |
| In a search box | Typing narrows the rows below. Enter goes to the rows, Down to the tabs below the box, and Up to the container around, all keeping the query; Esc returns to where the box opened from. In a select, a multi-select, or a lane, Down and Enter go to the options, and Up to the container around a page or else to the options; Esc without a query does what it does on any screen |
| Left/Right, Tab/Shift+Tab in lanes | Move between the lanes, around the ends and through a Submit row |
| Enter in a lane | In a pick lane, pick the option at the cursor first. Go to the lane on the right while a lane right of this one has something to pick; otherwise answer once every lane is satisfied, or go to the Submit row. The first lane that is not satisfied gets the focus, with why |
| Space in a lane | In a pick lane, pick the option at the cursor or undo its pick; in a check lane, check or uncheck it. Either stays in the lane |
| Shift+Up/Down in an order lane | Move the option at the cursor up or down, stopping at the ends |
| d or Delete in an order lane | Remove the option at the cursor, which unchecks it in its check lane |
| Backspace in a lane | Go to the lane on the left |
| Ctrl+C | Leave at once from any screen, including during a wait and, on the alternate screen, between screens |

The leave question starts on the option to stay, so Enter keeps the user where they were.

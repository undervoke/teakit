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
| Questions with numbered options that take one option (`Select`) or any number of them (`MultiSelect`), forms (`Form`) of text and single-choice fields, all of which scroll on a short terminal; cancellable waits; and text wrapping | What its screens show, and which answers it accepts |
| Nested group order, pinned headers, and separators for choices and form fields | Group labels and membership, item input order, jump depth, and separator wording |
| Option notes, read-only rows, rows the cursor passes over, and checkbox prerequisite closure | Notes, reasons, which rows the cursor passes over, prerequisites, and whether removal cascades or is locked |
| Containers that show those screens one at a time: tabs (`Tabs`), sub-tabs, and columns of tabs (`LeftTabs`) nested in any order, frames that give way to rows of tabs on a small terminal, counts in tab labels, search boxes that narrow the rows and tabs below, favorites atop a column of tabs, tabs that open another screen and come back with the pages as they were, a submit tab that shows the changes in place while a review runs in the background, and one submission and confirmation over every page | The pages, their labels and sections, which container holds which, which containers search and their placeholders, keywords, which columns have favorites and which tabs are, the screen a tab opens and what its answer adds, the submit label and its actions, the confirmation, and the review |
| Lists side by side that each take one pick (`Lanes`): a search box in a lane, picks that narrow the other lanes and are undone once no longer offered, a value typed as it is, and one lane at a time on a narrow terminal | The lanes and their options, which lanes search and their placeholders, how a pick narrows the other lanes, whether a typed value is taken, and whether a Submit row answers |
| Rows that each hold one of their values (`Choices`): rows turned off with their prerequisites, changed values in color, aligned columns, rows that lead to another row, lines below the focused row with marks under the parts of its value, parts of a value in the Error role, and a confirmation that lists each change before and after | The values, which of them leave a row off, edit and format functions, cells, column headers and alignment, where each link leads, those lines and marks, which parts are errors, what a change sets in other rows, and the confirmation's wording, notes, and refusal |
| Key combinations as macOS knows them (`Key`, `ParseKey`, `DecodeKey`, `FormatKey`), entered for a value row (`ChoiceRow.Key`) or alone (`KeyBinding`): pressed in a window on macOS, which receives Globe, Command, and system hotkeys, or typed below the list elsewhere, over SSH, or on Tab there; modifiers that keep a key from typing a character; rows that hold more than one key, with a choice to change, add, or remove one in a box below the row; and rows that hold the same key, marked and refused on submission | Each row's default key and scope, how many keys it may hold, the check that refuses a key or warns about it, and the wording around it |
| An input, in a select or a form: sized to its text, with its placeholder only until there is text, the unit as a fixed suffix, and without a unit the user types after the number | The unit, the placeholder, validation, and the form in which it stores the value |
| The roles a text can have (`Header`, `Subhead`, `Focus`, `Chosen`, `Muted`, `Success`, `Warning`, `Error`), each one's look, and the role of each part of its screens | Which of its own words have a role |
| When a form checks its fields: each when the user locks it, and all of them on submit; a field hidden by what the others hold is skipped | The check, which may read the other fields, and when a field shows |
| An optional runner that runs each screen as its own program and erases the screen when the user leaves it | The flow between screens, when leaving loses something, whether to use the runner or a full-screen model, whether the flow runs on the alternate screen, validation of its own values, and the wording of its screens and key hints |

A behavior becomes a tool-supplied setting only when two tools actually need it to differ; until then it stays fixed here.

## Keys

| Key | Meaning |
|---|---|
| Up/Down, k/j | Move between options or rows, wrapping around at both ends. Only Up/Down in a select's input and in lanes |
| Up/Down in a form | Move between the fields and the Submit row, stopping at both ends; inside an open select field, move between its options |
| Up/Down, k/j in a diff | Scroll it one row |
| PgUp/PgDn, Home/End, g/G in a diff | Scroll it a page; to its top or bottom |
| Left/Right in a diff | Go to the file before or after; in a page in tabs, switch tabs instead |
| PgUp/PgDn in a select, multi-select, value list, or form | Jump to the first item in the previous or next group at the chosen depth; without one there, move a page, stopping at the ends. An open select field jumps between its own root groups |
| Left/Right in a select's input or an open text field | Move within the text |
| Enter | Choose the highlighted option, or answer a multi-select with the checked ones and a value list with its values, unless two rows hold the same key, after its confirmation if the tool asks for one |
| Enter in a form | Open the field at the cursor; lock an open field's answer and open the next field; submit from the Submit row. A form of one field stays open, and Enter locks and submits it |
| Enter in a diff | Go on to what the tool does next, such as applying it. A held key does not |
| Typing, or a number, in a form | Open the text field, or the select field, at the cursor; the number also locks its option |
| Space | Check or uncheck the option at the cursor of a multi-select. Checking adds prerequisites; unchecking a required option cascades or is refused in lock mode |
| Space in a value list | Take the next value the row allows, on an edit or key row too |
| e in a value list | Edit a row with an edit function, or enter a key for a key row; on another row, the same as Space |
| On the choices of e below a row that may hold more keys | Left/Right move between changing the keys, adding one, and removing one, Enter takes the highlighted one, a number takes its own, and Esc gives up |
| While a key is typed | Enter takes it, Esc stops typing, and Backspace deletes; letters and [ ] are text. While the window is up, keys in the terminal do nothing but Esc, which gives up on it |
| a / n in a multi-select | Check every option that is not read-only / clear direct choices, keeping automatic ones |
| A number | Choose that option in display order; with more than nine options, a digit waits for a second digit or Enter. The number of a select's input, and any number in a multi-select, moves there instead |
| Esc, or q/Q where a letter is not typed | Return to the previous screen, or leave where there is none. Either asks first when the screen's own changes would be lost, as in a changed value list or form; leaving also asks when the tool says it loses something |
| On a submit confirmation | Up/Down scroll the list, Left/Right choose Submit or Back, and Enter or Space runs the chosen one; a held key does not. Esc and Backspace return to the rows as they were |
| Esc in a form | Undo the open field's change and close it; with none open, or in a form of one field, the same as on any screen |
| Esc, or q/Q unless the tool gives them an answer, on the leave question | Confirm leaving immediately |
| Esc during a wait | Cancel the wait; the tool decides what follows |
| Tab | In a form, move to the next field; from an open field, the same as Enter |
| Shift+Tab | The reverse of Tab: in a form, move to the previous field, stopping at the first |
| Left/Right, h/l on tabs, or in a page in tabs | Switch to the tab before or after, wrapping around; from a page, the focus stays in the pages |
| Down, Space, or Enter on tabs; Right, Space, or Enter in a column of tabs | Go into the active tab's page, or its sub-tabs |
| Up/Down, k/j in a column of tabs | Move between its tabs, wrapping around. A column inside a container goes out past its first tab, and wraps around to the outermost tabs past its last |
| Up on tabs; Esc or Backspace on tabs or in a column of tabs | Go out to the container around. On the outermost tabs, Up wraps around to the last row, Esc does what it does on any screen, and Backspace does nothing. Up on tabs, or on the first tab of a column, with a search box above goes to the box instead |
| / outside text | Open the nearest search box above the focus. Down from tabs stops at the box of the sub-tabs it goes into |
| In a search box | Typing narrows the rows below and Backspace deletes. Enter goes to the rows, Down to the tabs below the box, and Up to the container around, all keeping the query. Esc clears the query and returns to where the box opened from |
| Left/Right, Tab/Shift+Tab in lanes | Move between the lanes, around the ends and through a Submit row; each lane keeps where its focus was |
| Enter in a lane | Pick the option at the cursor and go to the lane on the right. The pick that leaves every lane picked answers, or goes to the Submit row |
| Space in a lane | Pick the option at the cursor, or undo its pick, and stay |
| Backspace in a lane | Go to the lane on the left |
| Up/Down in a lane with a search box | Pass through the box above the options, around the ends; / goes to the box |
| In a lane's search box | Typing narrows the options and Backspace deletes. Enter and Down go to the first option, Up to the last, and Esc clears the query, or without one does what it does on any screen |
| Up on the first item of a page in tabs; Down on its last | Go to the tabs above; wrap around to the outermost tabs |
| Left, h in a page beside a column of tabs | Go to the column |
| Left, h in a column of tabs inside a container | Go out to the container around, as Esc does; in the outermost column it does nothing |
| f in a column of tabs with favorites | Move the tab at the cursor under the favorites, or back to its section. The cursor stays where it was, on the tab after it |
| Space or Enter on a tab that opens a screen | Show the screen in place of the container; once it answers, or Esc leaves it, the container comes back with its pages as they were |
| Esc or Backspace in a container's page | Go out to its tabs. In an open form field, Backspace keeps its editing behavior |
| [ / ] | Step to the page before or after, through tabs at any depth; a column inside a container counts as one. From the rows, the focus goes to the column beside the page, if there is one |
| Space or Enter on a row of a submit tab, or on the submit item of a column | Submit every page at once, once every form's fields pass their checks; a refused field gets the focus. A confirmation the tool asks for shows in place above, and Submit waits for a review that runs in the background. Cancel does what Esc does on the outermost tabs. The tool's own rows act as one or the other |
| PgUp/PgDn on a row of a submit tab | Scroll the changes shown above a page |
| Ctrl+C | Leave at once from any screen, including during a wait and, on the alternate screen, between screens |

The leave question starts on the option to stay, so Enter keeps the user where they were.

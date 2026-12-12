# AGENTS.md

## Generalizing

<!-- dinyd-lock -->
1. Merge things only when the focus moves over the same unit and the same key does the same thing in each of them.
2. Give each kind its own type. A field or branch that means something for only some kinds marks different things merged into one.
3. An item set takes every kind of what it holds. A container owns the frame and the layout, the item set owns the cursor and the scrolling, and what it holds meets one shared contract: it draws in the width it is given, reports its height, names the keys it takes, and says when it is editing.
4. What components share is key rules: which key goes to which owner.
5. A merge shortens the caller's code. More options for the caller to fill means the merge went too far.
6. What differs from tool to tool stays in the tool ([Scope](README.md#scope)).
<!-- /dinyd-lock -->
7. A holder reaches what it holds only through the shared contract, so a new kind adds one type and changes no holder.
8. Before proposing a merge or a split, list what each key does in each thing today, read from the code and from the consumers that use it.

## Structure

- `Rows` and `Form` are separate item sets. `Rows` is a list of rows, each one control of its own type. `Form` is a sequence of sets, each one question with its items. In both, Up and Down move item by item, through a form's sets as through one list, and Left and Right move by unit: a subhead's group or a set.
- A row shows on one line a value the user can predict; a set lists every value of a question whose answers the user has to see. The tool decides which of the two a screen uses.
- Esc is the pair of Enter. Where Enter moves the focus on, to the next set, into a page, or to the next page of a flow, Esc moves it back the same way, and asks before leaving only where nowhere is further back. An Enter that changes a value has submitted it, so Esc leaves the value as it is. Ctrl+C leaves the flow from anywhere, for the home screen where there is one, asking first where something would be lost.

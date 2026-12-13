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

- `Rows` (one control per row) and `Fieldset` (one question per set) stay separate item sets.
- A row suits a value the user can predict, a set answers the user must see; the tool picks.
- Esc reverses Enter's move but never a submitted value; details in [Keys](README.md#keys).

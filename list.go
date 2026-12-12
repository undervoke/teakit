package teakit

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// listState is the state of one list while it is shown.
type listState struct {
	find    searchBox
	box     bool   // the focus is in the search box rather than the options
	digit   string // the first digit of a two-digit option number
	offered []bool // the options a lane's Shows offers; nil for all
	message message
}

// list is one list of options that takes one pick or checks any number of
// them, below a search box when it has one: a Select, a MultiSelect, or a
// lane of Lanes. It is built from the public fields for each use, over the
// state they keep.
type list struct {
	*listState
	options []Option
	after   []string
	cursor  *int
	search  string // the search box's placeholder; empty for none
	depth   int    // the depth left and right jump between
	hidden  []bool // the options a container's search hides; nil for none
	input   *Input // a Select's input, in the last option's place
	typed   string // the note of a lane's Typed row; empty for none
	one     bool   // takes one pick: a Select or a pick lane
	pick    *int   // a pick lane's pick; nil where enter answers with the cursor
	text    *string
	checks  *checkList // nil for a list that takes one pick
}

// checkList is what a list that checks its options holds.
type checkList struct {
	checked []bool
	origins *[]CheckOrigin
	order   *[]int // the checked options in the order they were checked; nil for none
	lock    bool
	accept  func(checked []bool) error
}

// listResult is what a key did in a list.
type listResult struct {
	out     outcome
	entered bool // enter, or a complete number in a list that takes one pick
	changed bool // the pick or the checks changed
	cmd     tea.Cmd
}

// start readies the list for a new showing, with the focus in its search box
// when it has one.
func (l list) start() {
	l.find, l.box, l.digit, l.message = searchBox{}, false, "", message{}
	if l.search != "" {
		l.find.start(l.search)
		l.box = true
		l.find.focus()
	}
	if l.checks != nil {
		l.checks.start(l.options)
	}
	*l.cursor = l.tree().visibleFocus(*l.cursor)
	if l.input != nil {
		l.input.start()
	}
	l.focusInput()
}

func (c *checkList) start(options []Option) {
	if len(*c.origins) != len(options) {
		origins := make([]CheckOrigin, len(options))
		copy(origins, *c.origins)
		*c.origins = origins
	}
	for i, o := range options {
		if o.Excluded {
			continue
		}
		if !c.checked[i] {
			(*c.origins)[i] = CheckOrigin{}
		} else if (*c.origins)[i] == (CheckOrigin{}) {
			(*c.origins)[i].Direct = true
		}
	}
	c.keepOrder()
}

// keepOrder drops the options no longer checked from the order and appends
// those newly checked, in input order.
func (c *checkList) keepOrder() {
	if c.order == nil {
		return
	}
	order := slices.DeleteFunc(slices.Clone(*c.order), func(i int) bool { return i < 0 || i >= len(c.checked) || !c.checked[i] })
	for i, checked := range c.checked {
		if checked && !slices.Contains(order, i) {
			order = append(order, i)
		}
	}
	*c.order = order
}

// shown returns the options as shown, the others excluded: those offered
// that the container's and the box's queries let through, the input, and the
// Typed row while there is search text. It counts the box's matches.
func (l list) shown() []Option {
	var qs []query
	if terms := l.find.terms(); len(terms) > 0 {
		qs = []query{{terms: terms}}
	}
	options := slices.Clone(l.options)
	n := len(options)
	if l.input != nil && n > 0 {
		n-- // the input stays
	}
	l.find.matches = 0
	for j := range n {
		o := &options[j]
		o.Excluded = o.Excluded || l.hidden != nil && l.hidden[j] || l.offered != nil && !l.offered[j] || !passes(*o, qs)
		if !o.Excluded {
			l.find.matches++
		}
	}
	if text := l.typedText(); text != "" {
		options = append(options, Option{Label: text, Note: l.typed})
	}
	return options
}

// typedText returns the text of the Typed row, or "" while it is not shown.
func (l list) typedText() string {
	if l.typed == "" {
		return ""
	}
	return strings.TrimSpace(l.find.query.Value)
}

func (l list) tree() groupTree { return optionsTree(l.shown(), l.input != nil) }

// keepCursor moves the cursor to the first option shown when what it was on
// is hidden.
func (l list) keepCursor() {
	if t := l.tree(); !slices.Contains(t.stops, *l.cursor) {
		*l.cursor = t.end(false, *l.cursor)
	}
}

// typing reports whether the cursor is on the input, which then takes the
// keys.
func (l list) typing() bool {
	n := len(l.options)
	return l.input != nil && !l.box && n > 0 && *l.cursor == n-1 && !l.options[n-1].Excluded && l.options[n-1].ReadOnly == ""
}

func (l list) focusInput() {
	switch {
	case l.input == nil:
	case l.typing():
		l.input.text.Focus()
	default:
		l.input.text.Blur()
		l.input.text.invalid = ""
	}
}

// entering reports that printable keys go into the box or the input.
func (l list) entering() bool { return l.find.open || l.typing() }

func (l list) edit(msg tea.Msg) tea.Cmd {
	switch {
	case l.find.open:
		cmd := l.find.edit(msg)
		l.keepCursor()
		return cmd
	case l.typing():
		return l.input.edit(msg)
	}
	return nil
}

func (l list) toBox() {
	if l.search != "" {
		l.box = true
		l.find.focus()
		l.focusInput()
	}
}

// land puts the focus on the box, or the first option without one, or on the
// last option.
func (l list) land(last bool) {
	if !last && l.search != "" {
		l.toBox()
		return
	}
	l.box = false
	l.find.blur()
	*l.cursor = l.tree().end(last, *l.cursor)
	l.focusInput()
}

// pressBox handles a key in the search box. Up goes out where e offers it.
func (l list) pressBox(msg tea.KeyPressMsg, e edges) (outcome, tea.Cmd) {
	switch key := msg.String(); key {
	case "down", "enter", "up":
		if key == "up" && e.up {
			return outUp, nil
		}
		if t := l.tree(); len(t.stops) > 0 {
			l.box = false
			l.find.blur()
			*l.cursor = t.end(key == "up", *l.cursor)
			l.focusInput()
		}
		return kept, nil
	case "esc":
		if l.find.query.Value == "" {
			return paneEdge(key, e), nil
		}
		l.find.clear()
		l.keepCursor()
		return kept, nil
	case "backspace":
		if l.find.query.Value == "" {
			return kept, nil
		}
	}
	return kept, l.edit(msg)
}

// press handles a key while the focus is on the options.
func (l list) press(msg tea.KeyPressMsg, e edges, room func() int) listResult {
	key := msg.String()
	if out := paneEdge(key, e); out != kept {
		return listResult{out: out}
	}
	l.message = message{}
	t := l.tree()
	*l.cursor = t.visibleFocus(*l.cursor)
	pos := slices.Index(t.stops, *l.cursor)
	if l.typing() {
		switch key {
		case "up", "down":
		case "enter":
			return listResult{entered: true}
		default:
			return listResult{cmd: l.input.edit(msg)}
		}
	}
	switch {
	case key == "/" && l.search != "",
		(key == "up" || key == "k") && pos <= 0 && l.search != "",
		(key == "down" || key == "j") && pos >= len(t.stops)-1 && l.search != "" && !e.down:
		l.toBox()
		return listResult{}
	}
	if out := listEdge(key, e, pos, len(t.stops)); out != kept {
		return listResult{out: out}
	}
	page := 0
	if groupDirection(key) != 0 {
		page = pageSize(room())
	}
	numbered := t.navigate(key, l.cursor, &l.digit, l.depth, page)
	l.focusInput()
	var r listResult
	switch {
	case key == "enter", numbered && l.one && !l.typing():
		r.entered = true
	case l.checks != nil && (key == "space" && len(t.stops) > 0 || key == "a" || key == "n"):
		r.changed = l.changeChecks(key, *l.cursor)
	case l.pick != nil && key == "space" && len(t.stops) > 0:
		if l.picked(*l.cursor) {
			*l.pick, *l.text = -1, ""
			r.changed = true
		} else {
			r.changed = l.pickAt()
		}
	}
	return r
}

// picked reports whether option j, or the Typed row past the options, is
// the lane's pick.
func (l list) picked(j int) bool {
	if l.pick == nil {
		return false
	}
	if j == len(l.options) {
		return *l.pick < 0 && *l.text != "" && *l.text == l.typedText()
	}
	return j == *l.pick
}

// pickAt picks the row at the cursor, and reports whether it could. A
// read-only option is refused, unless it is already the pick.
func (l list) pickAt() bool {
	at := *l.cursor
	if !slices.Contains(l.tree().stops, at) {
		return false
	}
	if at == len(l.options) {
		*l.pick, *l.text = -1, l.typedText()
		return true
	}
	if why := l.options[at].ReadOnly; why != "" && (l.pick == nil || at != *l.pick) {
		l.message = message{Error, why}
		return false
	}
	if l.pick != nil {
		*l.pick, *l.text = at, ""
	}
	return true
}

// changeChecks checks or unchecks option i for space, checks all for a, or
// clears the direct checks for n, and reports whether the checks changed.
func (l list) changeChecks(key string, i int) bool {
	c := l.checks
	if key == "space" && l.options[i].ReadOnly != "" {
		l.message = message{Error, l.options[i].ReadOnly}
		return false
	}
	if err := checkOrder(l.options); err != nil {
		l.message = message{Error, err.Error()}
		return false
	}
	p := copyChecks(c.checked, *c.origins)
	var err error
	switch key {
	case "a":
		for j, o := range l.options {
			if !o.Excluded && o.ReadOnly == "" && !o.Unfocusable {
				p.origins[j].Direct = true
			}
		}
		err = p.close(l.options, nil)
	case "n":
		expand := make([]bool, len(l.options))
		for j, o := range l.options {
			if !o.Excluded && o.ReadOnly == "" && !o.Unfocusable {
				p.origins[j].Direct = false
			}
			expand[j] = p.origins[j].Auto
		}
		err = p.close(l.options, expand)
		if err == nil {
			err = p.clearRefusal(l.options, c.checked)
		}
	case "space":
		if c.checked[i] {
			if c.lock {
				if names := requiredBy(l.options, c.checked, i); len(names) > 0 {
					l.message = message{Error, l.options[i].Label + " stays checked: required by " + strings.Join(names, ", ") + "."}
					return false
				}
			}
			p.remove(l.options, i, !c.lock)
		} else {
			p.origins[i].Direct = true
			expand := make([]bool, len(l.options))
			expand[i] = true
			err = p.close(l.options, expand)
		}
	}
	var also []string
	if key == "space" && err == nil {
		for j, o := range l.options {
			if j != i && c.checked[j] != p.checked[j] {
				also = append(also, o.Label)
			}
		}
	}
	before := slices.Clone(c.checked)
	if err == nil {
		err = p.publish(l.options, c.checked, *c.origins)
	}
	if err != nil {
		l.message = message{Error, err.Error()}
		return false
	}
	c.keepOrder()
	stays := false
	for j, o := range l.options {
		stays = stays || !o.Excluded && (*c.origins)[j].Auto
	}
	switch {
	case key == "n" && stays:
		l.message = message{Warning, "Cleared your checks; automatic checks stay until unchecked."}
	case len(also) > 0:
		verb := "unchecked"
		if c.checked[i] {
			verb = "checked"
		}
		l.message = message{Warning, "Also " + verb + " " + strings.Join(also, ", ") + "."}
	}
	return !slices.Equal(before, c.checked)
}

// withdraw unchecks the checked options that offered no longer holds, with
// their dependents, whatever lock says, since no key asked for it. It
// reports whether any was unchecked.
func (c *checkList) withdraw(options []Option, offered []bool) bool {
	p := copyChecks(c.checked, *c.origins)
	for i, checked := range p.checked {
		if checked && !offered[i] {
			p.remove(options, i, true)
		}
	}
	if slices.Equal(p.checked, c.checked) {
		return false
	}
	copy(c.checked, p.checked)
	copy(*c.origins, p.origins)
	c.keepOrder()
	return true
}

// accepted runs Accept on the checks and keeps why they were refused.
func (l list) accepted() bool {
	if l.checks == nil || l.checks.accept == nil {
		return true
	}
	if err := l.checks.accept(l.checks.checked); err != nil {
		l.message = message{Error, err.Error()}
		return false
	}
	return true
}

// why notes why a checked option stays or what an unchecked one needs.
func (l list) why(i int) string {
	c := l.checks
	if c.checked[i] {
		if names := requiredBy(l.options, c.checked, i); len(names) > 0 {
			why := "required by " + strings.Join(names, ", ")
			if c.lock {
				why += "; locked"
			}
			return why
		}
		if o := (*c.origins)[i]; o.Auto && !o.Direct {
			return "auto"
		}
	} else if deps := l.options[i].Requires; len(deps) > 0 {
		names := make([]string, 0, len(deps))
		for _, dep := range deps {
			names = append(names, l.options[dep].Label)
		}
		return "requires " + strings.Join(names, ", ")
	}
	return ""
}

// optionList returns the options as shown, focused or not.
func (l list) optionList(focus bool) optionList {
	o := optionList{options: l.shown(), after: l.after, input: l.input, cursor: *l.cursor, blurred: !focus || l.box}
	if l.checks != nil {
		o.checked = l.checks.checked
		if checkOrder(l.options) == nil {
			o.why = l.why
		}
	}
	if l.pick != nil {
		o.picked = l.picked
	}
	return o
}

// boxLines draws the search box cells wide, heavy only while it has the
// focus; nil without one.
func (l list) boxLines(cells int, focus bool) []string {
	if l.search == "" {
		return nil
	}
	return l.find.lines(cells, l.find.open && focus)
}

// items draws the box above the options, where it stays as they scroll.
func (l list) items(width int, focus bool) paneRows {
	options := l.optionList(focus).items(width)
	box := l.boxLines(width, focus)
	if box == nil {
		return options
	}
	if len(options.all) == 0 {
		none := []string{Muted.Render("No matches")}
		options = paneRows{all: none, window: func(int) []string { return none }}
	}
	return paneRows{
		all: slices.Concat(box, options.all),
		window: func(room int) []string {
			if room <= len(box) {
				return options.draw(room)
			}
			return slices.Concat(box, options.draw(room-len(box)))
		},
	}
}

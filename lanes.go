package teakit

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// Lanes asks for an answer in each of several lists side by side, where an
// answer in one list can narrow the others. Use it as a Step's Screen.
//
// Enter in a lane answers when no lane right of it has something to pick and
// every lane is satisfied; otherwise it moves to the lane on the right, in a
// pick lane after picking the option at the cursor. A pick lane is satisfied
// by a pick, or when it offers nothing it can pick; a check lane when its
// Accept passes. The first lane that is not gets the focus, with why.
//
// Home and End, or Tab and Shift+Tab, move to the lane before or after,
// around the ends; left and right move by group in a lane's list. / calls a
// pick or check lane's search filter, which narrows its options; while the
// caret is in it, Home and End are the query's, and Tab and Shift+Tab move
// lanes with the caret off and the query kept. The enter or number that
// takes a lane's selection releases its filter, whatever comes of it. Esc
// releases the filter of the lane with the focus first; then Esc and
// Backspace go back to the lane on the left, and from the Submit row to the
// last lane, and Esc on the first lane leaves the screen.
type Lanes struct {
	Title string
	// Body is the explanation under the title; nil for none.
	Body  func(width int) string
	Lanes []Lane
	// Submit, when set, labels a row below the lanes. The enter that would
	// answer goes to it instead, and its enter answers once every lane is
	// satisfied.
	Submit string
	Hint   string

	active int // the lane with the focus; len(Lanes) for the Submit row
	from   int // the lane the Submit row was reached from
	spots  []laneSpot
}

// LaneKind is what a lane takes.
type LaneKind int

const (
	// PickLane takes one of its options.
	PickLane LaneKind = iota
	// CheckLane takes any number of its options, as a MultiSelect does.
	CheckLane
	// OrderLane holds the checked options of another lane, in the order they
	// were checked, which it can change.
	OrderLane
)

// Lane is one list of Lanes. Outside its filter, it takes the keys a Select
// takes, and a check lane those of a MultiSelect.
type Lane struct {
	Title string
	Kind  LaneKind
	// Options are what a pick lane or a check lane offers; an order lane has
	// none of its own.
	Options []Option
	// Shows reports whether option i is offered, and may read what the other
	// lanes hold. It runs again after every change, from opening on, and a
	// pick or check of an option it no longer offers, or of an Excluded one,
	// is undone, a check with the options that require it, whatever
	// LockDependencies says. The search filter only narrows what is shown,
	// and undoes nothing. Nil offers every option. Space undoes a pick, which
	// two lanes that narrow each other need to change both.
	Shows func(i int) bool

	// Typed, when set on a pick lane, notes a last row that holds the
	// filter's text while it has any, for a value the options do not offer.
	// Picking it sets Text.
	Typed string
	// Pick is the index in Options of a pick lane's option picked, set in
	// place; -1 for none.
	Pick int
	// Text is the filter's text picked from the Typed row, while Pick is -1.
	Text string

	// Checked, Origins, LockDependencies, and Accept are those of a
	// MultiSelect, for a check lane. A nil Checked starts with none checked;
	// a nil Accept accepts any number, none included. Unlike a MultiSelect,
	// a check lane undoes a check of an Excluded option, as Shows says.
	Checked          []bool
	Origins          []CheckOrigin
	LockDependencies bool
	Accept           func(checked []bool) error
	// Order lists a check lane's checked options by index in Options, in the
	// order they were checked, set in place: checking appends at the end,
	// unchecking removes, and an order lane rearranges them. Opening appends
	// checked options it lacks in input order.
	Order []int

	// Pool is the index in Lanes of the check lane whose Order an order lane
	// shows. Shift+Up/Down moves the option at the cursor, and d or Delete
	// unchecks it there.
	Pool int
}

// laneSpot is the state of a lane while the screen is shown.
type laneSpot struct {
	listState
	cursor int // in Options, the Typed row past them, or in an order lane, in Order
}

// minLane is the narrowest a lane is drawn beside the others.
const minLane = 20

// list returns lane i as the list it is.
func (l *Lanes) list(i int) list {
	lane, sp := &l.Lanes[i], &l.spots[i]
	ls := list{listState: &sp.listState, cursor: &sp.cursor}
	switch lane.Kind {
	case PickLane:
		ls.options, ls.typed, ls.one, ls.pick, ls.text = lane.Options, lane.Typed, true, &lane.Pick, &lane.Text
	case CheckLane:
		ls.options = lane.Options
		ls.checks = &checkList{checked: lane.Checked, origins: &lane.Origins, order: &lane.Order, lock: lane.LockDependencies, accept: lane.Accept}
	case OrderLane:
		ls.options = l.ranked(i)
	}
	return ls
}

// pool returns the index of the check lane whose Order order lane i shows,
// or -1.
func (l *Lanes) pool(i int) int {
	if p := l.Lanes[i].Pool; p >= 0 && p < len(l.Lanes) && l.Lanes[p].Kind == CheckLane {
		return p
	}
	return -1
}

// ranked returns the options that order lane i holds, in order.
func (l *Lanes) ranked(i int) []Option {
	p := l.pool(i)
	if p < 0 {
		return nil
	}
	pool := l.Lanes[p]
	var options []Option
	for _, k := range pool.Order {
		if k >= 0 && k < len(pool.Options) {
			o := pool.Options[k]
			options = append(options, Option{Label: o.Label, Note: o.Note, ReadOnly: o.ReadOnly})
		}
	}
	return options
}

func (l *Lanes) start() {
	l.spots = make([]laneSpot, len(l.Lanes))
	l.active, l.from = 0, 0
	// Check lanes start first, so that the order lanes show their order kept.
	for _, kind := range []LaneKind{PickLane, CheckLane, OrderLane} {
		for i := range l.Lanes {
			lane := &l.Lanes[i]
			if lane.Kind != kind {
				continue
			}
			switch kind {
			case PickLane:
				if lane.Pick < 0 || lane.Pick >= len(lane.Options) {
					lane.Pick = -1
				} else {
					lane.Text = ""
				}
				l.spots[i].cursor = lane.Pick
			case CheckLane:
				if lane.Checked == nil {
					lane.Checked = make([]bool, len(lane.Options))
				}
			}
			l.list(i).start()
		}
	}
	l.settle()
	l.enter(0)
}

func (l *Lanes) resize(int)  {}
func (l *Lanes) loses() bool { return false }

func (l *Lanes) entering() bool {
	return l.active < len(l.spots) && l.spots[l.active].filter.caret
}

func (l *Lanes) edit(msg tea.Msg) tea.Cmd {
	if !l.entering() {
		return nil
	}
	return l.list(l.active).edit(msg)
}

// settle offers each lane's options for what the others hold, and undoes the
// picks and checks no longer offered until none is.
func (l *Lanes) settle() {
	for {
		for i, lane := range l.Lanes {
			if lane.Kind == OrderLane {
				l.spots[i].offered = nil
				continue
			}
			offered := make([]bool, len(lane.Options))
			for j, o := range lane.Options {
				offered[j] = !o.Excluded && (lane.Shows == nil || lane.Shows(j))
			}
			l.spots[i].offered = offered
		}
		undone := false
		for i := range l.Lanes {
			lane, offered := &l.Lanes[i], l.spots[i].offered
			switch lane.Kind {
			case PickLane:
				if p := lane.Pick; p >= 0 && !offered[p] {
					lane.Pick, undone = -1, true
				}
			case CheckLane:
				undone = l.list(i).checks.withdraw(lane.Options, offered) || undone
			}
		}
		if !undone {
			break
		}
	}
	for i := range l.spots {
		l.list(i).keepCursor()
	}
}

// pickable reports whether lane i has something to pick: an option offered
// that can be picked or checked anew. An order lane always has.
func (l *Lanes) pickable(i int) bool {
	lane := l.Lanes[i]
	if lane.Kind == OrderLane {
		return true
	}
	for j, o := range lane.Options {
		if l.spots[i].offered[j] && !o.Unfocusable && o.ReadOnly == "" {
			return true
		}
	}
	return false
}

// satisfied reports whether lane i holds a complete answer, and keeps why
// not.
func (l *Lanes) satisfied(i int) bool {
	switch lane := l.Lanes[i]; lane.Kind {
	case CheckLane:
		return l.list(i).accepted()
	case PickLane:
		if lane.Pick < 0 && lane.Text == "" && l.pickable(i) {
			l.spots[i].message = message{Error, "Choose one."}
			return false
		}
	}
	return true
}

// unsatisfied returns the first lane that is not satisfied, or -1.
func (l *Lanes) unsatisfied() int {
	for i := range l.Lanes {
		if !l.satisfied(i) {
			return i
		}
	}
	return -1
}

// onEnter goes on from lane i after enter: to the lane on the right while a
// lane right of i has something to pick, or else to the first lane not
// satisfied, the Submit row, or the answer.
func (l *Lanes) onEnter(i int) outcome {
	for j := i + 1; j < len(l.Lanes); j++ {
		if l.pickable(j) {
			l.enter(i + 1)
			return kept
		}
	}
	switch j := l.unsatisfied(); {
	case j >= 0:
		l.enter(j)
	case l.Submit != "":
		l.enter(len(l.Lanes))
	default:
		return answered
	}
	return kept
}

// enter gives lane i, or the Submit row, the focus where the lane had it,
// turning the caret off in the lane it leaves.
func (l *Lanes) enter(i int) {
	if l.active < len(l.spots) {
		if l.spots[l.active].filter.caret {
			l.spots[l.active].filter.leave()
			l.list(l.active).keepCursor()
		}
		if i == len(l.Lanes) {
			l.from = l.active
		}
	}
	l.active = i
}

// filters reports whether lane i has a search filter: an order lane has
// none.
func (l *Lanes) filters(i int) bool { return l.Lanes[i].Kind != OrderLane }

// move goes dir lanes over, around the ends, through the Submit row.
func (l *Lanes) move(dir int) {
	n := len(l.Lanes)
	if l.Submit != "" {
		n++
	}
	if n > 0 {
		l.enter(Move(l.active, dir, n))
	}
}

func (l *Lanes) press(msg tea.KeyPressMsg, e edges, room func() int) (outcome, tea.Cmd) {
	for i := range l.spots {
		l.spots[i].message = message{}
	}
	key := msg.String()
	// Home and End are the query's while the caret is on.
	switch caret := l.entering(); {
	case key == "tab", key == "end" && !caret:
		l.move(1)
		return kept, nil
	case key == "shift+tab", key == "home" && !caret:
		l.move(-1)
		return kept, nil
	}
	i := l.active
	if i == len(l.Lanes) {
		return l.pressSubmit(key, e), nil
	}
	ls := l.list(i)
	laneRoom := func() int { return l.laneRoom(i, room()) }
	var r listResult
	switch {
	case ls.filter.caret, key == "esc" && ls.filter.on():
		r = ls.press(msg, e, laneRoom)
	case key == "/" && !l.filters(i):
		return kept, nil
	case key == "backspace", key == "esc" && i > 0:
		if i > 0 {
			l.enter(i - 1)
		}
		return kept, nil
	case l.Lanes[i].Kind == OrderLane && l.pressOrder(key):
		return kept, nil
	default:
		r = ls.press(msg, e, laneRoom)
	}
	if r.changed {
		l.settle()
	}
	if !r.entered {
		return r.out, r.cmd
	}
	picked := true
	if l.Lanes[i].Kind == PickLane && slices.Contains(ls.tree().stops, l.spots[i].cursor) {
		if picked = ls.pickAt(); picked {
			l.settle()
		}
	}
	// The enter or number releases the filter, the pick refused or not; after
	// the pick, which the Typed row needs the filter's text for.
	ls.release()
	if !picked {
		return kept, nil
	}
	return l.onEnter(i), nil
}

// pressOrder moves or removes the option at the cursor of the order lane
// with the focus, and reports whether key did either.
func (l *Lanes) pressOrder(key string) bool {
	i := l.active
	switch key {
	case "shift+up", "shift+down", "d", "delete":
	default:
		return false
	}
	p, sp := l.pool(i), &l.spots[i]
	if p < 0 || sp.cursor < 0 || sp.cursor >= len(l.Lanes[p].Order) {
		return true
	}
	order, k := l.Lanes[p].Order, sp.cursor
	switch key {
	case "shift+up", "shift+down":
		to := k - 1
		if key == "shift+down" {
			to = k + 1
		}
		if to >= 0 && to < len(order) {
			order[k], order[to] = order[to], order[k]
			sp.cursor = to
		}
	default:
		pool := l.list(p)
		if pool.changeChecks("space", order[k]) {
			l.settle()
		}
		sp.message, pool.message = pool.message, message{}
		sp.cursor = min(k, len(l.Lanes[p].Order)-1)
	}
	return true
}

func (l *Lanes) pressSubmit(key string, e edges) outcome {
	switch key {
	case "enter", "space":
		if i := l.unsatisfied(); i >= 0 {
			l.enter(i)
			return kept
		}
		return answered
	case "up":
		l.enter(l.from)
	case "backspace", "esc":
		l.enter(max(len(l.Lanes)-1, 0))
	default:
		return paneEdge(key, e)
	}
	return kept
}

// laneRoom returns the rows lane i has for its options in the screen's room.
func (l *Lanes) laneRoom(i, room int) int {
	room -= 2 // the frame
	if l.Submit != "" {
		room -= 2
	}
	if l.filters(i) {
		room-- // the filter's line, drawn or not
	}
	return max(room, 1)
}

func (l *Lanes) chrome() chrome {
	hint := l.Hint
	if l.entering() {
		hint = filterHint
	}
	var msg message
	if l.active < len(l.spots) {
		msg = l.spots[l.active].message
	}
	return chrome{title: l.Title, body: l.Body, hint: hint, message: msg, keepEmpty: true}
}

func (l *Lanes) items(width int, _ bool) paneRows {
	return paneRows{
		all:    l.draw(width, -1),
		window: func(room int) []string { return l.draw(width, room) },
	}
}

// draw lays out the lanes and the Submit row below them in room rows, or in
// as many as they take for -1.
func (l *Lanes) draw(width, room int) []string {
	var foot []string
	if l.Submit != "" {
		row := "  " + l.Submit
		if l.active == len(l.Lanes) {
			row = Focus.Render("❯ " + l.Submit)
		}
		foot = []string{"", row}
	}
	if room >= 0 && room <= len(foot) {
		return foot[len(foot)-room:]
	}
	height := room
	if room >= 0 {
		height -= len(foot)
	}
	return append(l.lanes(width, height), foot...)
}

// lanes draws the lanes side by side, all as tall as the tallest within
// height, or one at a time below the names of all where they do not fit.
func (l *Lanes) lanes(width, height int) []string {
	n := len(l.Lanes)
	if n == 0 {
		return nil
	}
	widths := l.widths(width)
	single := widths == nil
	if single {
		widths = slices.Repeat([]int{width}, n)
	}
	tallest := 0
	for i, w := range widths {
		tallest = max(tallest, l.tallest(i, w))
	}
	if single {
		i := l.active
		if i == n {
			i = l.from
		}
		if height >= 0 {
			height--
		}
		if height < 0 || height > tallest {
			height = tallest
		}
		return append([]string{l.names(width)}, l.column(i, width, height)...)
	}
	if height < 0 || height > tallest {
		height = tallest
	}
	rows := make([]string, height)
	for i, w := range widths {
		for y, row := range l.column(i, w, height) {
			if i > 0 {
				rows[y] += " "
			}
			rows[y] += row
		}
	}
	return rows
}

// tallest is how many rows lane i takes cells wide with every option it may
// offer, so that it keeps its height as picks and queries narrow it.
func (l *Lanes) tallest(i, cells int) int {
	n := len(l.every(i).items(cells - 4).all)
	if l.filters(i) {
		n++ // the filter's line, so that calling it keeps the height
	}
	return max(n, 1) + 2
}

// every returns lane i's list with every option it may offer, unmarked.
func (l *Lanes) every(i int) optionList {
	lane := l.Lanes[i]
	switch lane.Kind {
	case CheckLane:
		o := optionList{options: lane.Options, checked: make([]bool, len(lane.Options))}
		if checkOrder(lane.Options) == nil {
			o.why = widestWhy(lane)
		}
		return o
	case OrderLane:
		var options []Option
		if p := l.pool(i); p >= 0 {
			for _, o := range l.Lanes[p].Options {
				options = append(options, Option{Label: o.Label, Note: o.Note, Excluded: o.Excluded})
			}
		}
		return optionList{options: options}
	}
	options := lane.Options
	if lane.Typed != "" {
		options = append(slices.Clone(options), Option{Note: lane.Typed})
	}
	return optionList{options: options, picked: func(int) bool { return false }}
}

// widestWhy returns, for each option of check lane lane, the widest note it
// can show: what it requires while unchecked, or what requires it, or auto,
// while checked.
func widestWhy(lane Lane) func(j int) string {
	n := len(lane.Options)
	origins := make([]CheckOrigin, n)
	held := list{options: lane.Options, checks: &checkList{checked: slices.Repeat([]bool{true}, n), origins: &origins, lock: lane.LockDependencies}}
	needs := list{options: lane.Options, checks: &checkList{checked: make([]bool, n), origins: &origins}}
	return func(j int) string {
		a, b := cmp.Or(held.why(j), "auto"), needs.why(j)
		if ansi.StringWidth(b) > ansi.StringWidth(a) {
			return b
		}
		return a
	}
}

// mark is what follows lane i's title: its pick, or how many it holds.
func (l *Lanes) mark(i int) string {
	lane := l.Lanes[i]
	switch lane.Kind {
	case CheckLane:
		checked, total := 0, 0
		for j := range lane.Options {
			if l.spots[i].offered[j] {
				total++
				if lane.Checked[j] {
					checked++
				}
			}
		}
		return fmt.Sprintf(" (%d/%d)", checked, total)
	case OrderLane:
		return fmt.Sprintf(" (%d)", len(l.ranked(i)))
	}
	if lane.Pick >= 0 {
		return " ✓ " + ansi.Strip(lane.Options[lane.Pick].Label)
	}
	if lane.Text != "" {
		return " ✓ " + lane.Text
	}
	return ""
}

// names lists the lanes with their marks, for one lane shown at a time.
func (l *Lanes) names(width int) string {
	var names []string
	for i, lane := range l.Lanes {
		role := Muted
		if i == l.active || l.active == len(l.Lanes) && i == l.from {
			role = Focus
		}
		names = append(names, role.Render(lane.Title+l.mark(i)))
	}
	return clip(strings.Join(names, "  "), width)
}

// widths shares width among the lanes and the gaps between them: each lane
// takes what it needs, the widest narrowed first where they do not fit, and
// any rest is shared. It returns nil when a lane would be narrower than
// minLane.
func (l *Lanes) widths(width int) []int {
	n := len(l.Lanes)
	avail := width - (n - 1)
	if avail < n*minLane {
		return nil
	}
	need := make([]int, n)
	for i := range need {
		need[i] = max(l.natural(i), minLane)
	}
	limit := slices.Max(need)
	sum := func() int {
		total := 0
		for _, w := range need {
			total += min(w, limit)
		}
		return total
	}
	for sum() > avail {
		limit--
	}
	widths := make([]int, n)
	for i, w := range need {
		widths[i] = min(w, limit)
	}
	narrowed := limit < slices.Max(need)
	for k, left := 0, avail-sum(); left > 0; k = (k + 1) % n {
		if !narrowed || need[k] > limit {
			widths[k]++
			left--
		}
	}
	return widths
}

// natural is the width lane i takes framed: its widest option or group
// header, with its number and mark, or its title.
func (l *Lanes) natural(i int) int {
	lane := l.Lanes[i]
	every := l.every(i)
	w := ansi.StringWidth(lane.Title) + 2
	// The cursor's lead, the widest number, and the mark of a pick or check.
	lead := 2 + len(strconv.Itoa(len(every.options))) + 2
	switch {
	case every.checked != nil:
		lead += 4
	case every.picked != nil:
		lead += 2
	}
	for _, o := range every.options {
		if o.Excluded {
			continue
		}
		var named []*Group // innermost first
		for g := o.Group; g != nil; g = g.parent {
			if g.Label != "" {
				named = append(named, g)
			}
		}
		for k, g := range named {
			w = max(w, len(groupIndent)*(len(named)-1-k)+ansi.StringWidth(g.Label))
		}
		w = max(w, len(groupIndent)*len(named)+lead+ansi.StringWidth(o.annotated(o.Label, "")))
	}
	return w + 4
}

// column draws lane i framed, cells wide and rows tall, or as tall as it
// takes for -1.
func (l *Lanes) column(i, cells, rows int) []string {
	lane, ls := l.Lanes[i], l.list(i)
	focus := i == l.active
	b, role := lightBox, Header
	if focus {
		b, role = heavyBox, Focus
	}
	title := lane.Title + l.mark(i)
	inner := cells - 4
	options := ls.optionList(focus)
	line := ls.filter.line(inner)
	list := options.items(inner)
	if !slices.ContainsFunc(options.options, func(o Option) bool { return !o.Excluded }) {
		none := []string{Muted.Render("No options")}
		list = paneRows{all: none, window: func(int) []string { return none }}
	}
	var body []string
	switch room := rows - 2; {
	case rows < 0:
		body = slices.Concat(line, list.all)
	case rows < 3:
		return slices.Repeat([]string{spaces(cells)}, rows)
	default:
		if room <= len(line) {
			line = nil
		}
		body = slices.Concat(line, list.draw(room-len(line)))
	}
	out := []string{b.cap(title, cells, role)}
	for _, row := range body {
		out = append(out, b.v+" "+padTo(row, inner)+" "+b.v)
	}
	for len(out) < rows-1 {
		out = append(out, b.v+spaces(cells-2)+b.v)
	}
	return append(out, b.bl+b.rule(cells-2)+b.br)
}

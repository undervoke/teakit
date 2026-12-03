package teakit

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// Lanes asks for one pick in each of several lists side by side, where a
// pick in one list can narrow the others. Use it as a Step's Screen.
//
// Left and Right, or Tab and Shift+Tab, move between the lanes, and each lane
// keeps where its focus was. Enter picks the option at the cursor and goes to
// the lane on the right; Space picks it, or undoes its pick, and stays.
// Backspace goes to the lane on the left. In a lane with a search box, Up and
// Down pass through the box above the options, and / goes to it; in the box,
// keys type, Enter and Down go to the options, and Esc clears the query. The
// focus starts at the top of the leftmost lane. Lanes too narrow for the
// terminal give way to one lane at a time.
type Lanes struct {
	Title string
	// Body is the explanation under the title; nil for none.
	Body  func(width int) string
	Lanes []Lane
	// Submit, when set, labels a row below the lanes whose Enter answers once
	// every lane has a pick. Without it, the Enter that leaves every lane
	// picked answers.
	Submit string
	Hint   string
	// SearchHint replaces Hint while a search box has the focus.
	SearchHint string

	active  int // the lane with the focus; len(Lanes) for the Submit row
	from    int // the lane the Submit row was reached from
	spots   []laneSpot
	refusal string
}

// Lane is one list of Lanes, which takes one of its options. A lane that
// offers no option it can pick needs no pick.
type Lane struct {
	Title   string
	Options []Option
	// Search, when set, is the placeholder of a search box above the options,
	// which narrows them by their label, note, Keywords, and groups.
	Search string
	// Typed, when set, notes a last row that holds the search text, for a
	// value the options do not offer. Picking it sets Text.
	Typed string
	// Shows reports whether option i is offered, and may read the other
	// lanes' Pick and Text. It runs again after every pick, and a pick it no
	// longer offers is undone. Nil offers every option.
	Shows func(i int) bool
	// Pick is the index in Options of the option picked, set in place; -1
	// for none.
	Pick int
	// Text is the search text picked from the Typed row, while Pick is -1.
	Text string
}

// laneSpot is the state of a lane while the screen is shown.
type laneSpot struct {
	find    searchBox
	box     bool // the focus is in the search box rather than the options
	cursor  int  // in Options, or len(Options) for the Typed row
	offered []bool
}

// minLane is the narrowest a lane is drawn beside the others.
const minLane = 20

func (l *Lanes) start() {
	l.spots = make([]laneSpot, len(l.Lanes))
	l.active, l.from, l.refusal = 0, 0, ""
	for i := range l.Lanes {
		lane, sp := &l.Lanes[i], &l.spots[i]
		if lane.Pick < 0 || lane.Pick >= len(lane.Options) {
			lane.Pick = -1
		} else {
			lane.Text = ""
		}
		sp.cursor = lane.Pick
		if lane.Search != "" {
			sp.find.start(lane.Search)
			sp.box = true
		}
	}
	l.settle()
	l.enter(0)
}

func (l *Lanes) resize(int)  {}
func (l *Lanes) loses() bool { return false }

func (l *Lanes) entering() bool {
	return l.active < len(l.spots) && l.spots[l.active].find.open
}

func (l *Lanes) edit(msg tea.Msg) tea.Cmd {
	if !l.entering() {
		return nil
	}
	cmd := l.spots[l.active].find.edit(msg)
	l.keepCursor(l.active)
	return cmd
}

// settle offers each lane's options for the picks, and undoes the picks no
// longer offered until none is.
func (l *Lanes) settle() {
	for {
		for i, lane := range l.Lanes {
			offered := make([]bool, len(lane.Options))
			for j, o := range lane.Options {
				offered[j] = !o.Excluded && (lane.Shows == nil || lane.Shows(j))
			}
			l.spots[i].offered = offered
		}
		undone := false
		for i := range l.Lanes {
			if p := l.Lanes[i].Pick; p >= 0 && !l.spots[i].offered[p] {
				l.Lanes[i].Pick, undone = -1, true
			}
		}
		if !undone {
			break
		}
	}
	for i := range l.spots {
		l.keepCursor(i)
	}
}

// options returns lane i's options as shown, the others excluded: those
// offered that its query lets through, and the Typed row while there is
// search text. It counts the matches of the search box.
func (l *Lanes) options(i int) []Option {
	sp := &l.spots[i]
	var qs []query
	if terms := sp.find.terms(); len(terms) > 0 {
		qs = []query{{terms: terms}}
	}
	options := slices.Clone(l.Lanes[i].Options)
	sp.find.matches = 0
	for j := range options {
		options[j].Excluded = !sp.offered[j] || !passes(options[j], qs)
		if !options[j].Excluded {
			sp.find.matches++
		}
	}
	if text := l.typed(i); text != "" {
		options = append(options, Option{Label: text, Note: l.Lanes[i].Typed})
	}
	return options
}

// typed returns the text of lane i's Typed row, or "" while it is not shown.
func (l *Lanes) typed(i int) string {
	if l.Lanes[i].Typed == "" {
		return ""
	}
	return strings.TrimSpace(l.spots[i].find.query.Value)
}

func (l *Lanes) tree(i int) groupTree { return optionsTree(l.options(i), false) }

// keepCursor moves lane i's cursor to its first option shown when what it
// was on is hidden.
func (l *Lanes) keepCursor(i int) {
	sp := &l.spots[i]
	if t := l.tree(i); !slices.Contains(t.stops, sp.cursor) {
		sp.cursor = t.end(false, sp.cursor)
	}
}

// picked reports whether row j of lane i holds its pick.
func (l *Lanes) picked(i, j int) bool {
	lane := l.Lanes[i]
	if j == len(lane.Options) {
		return lane.Pick < 0 && lane.Text != "" && lane.Text == l.typed(i)
	}
	return j == lane.Pick
}

// pickLabel returns what lane i picked, or "" for nothing.
func (l *Lanes) pickLabel(i int) string {
	if lane := l.Lanes[i]; lane.Pick >= 0 {
		return ansi.Strip(lane.Options[lane.Pick].Label)
	}
	return l.Lanes[i].Text
}

// pick picks the row at lane i's cursor, and reports whether it could.
func (l *Lanes) pick(i int) bool {
	lane, at := &l.Lanes[i], l.spots[i].cursor
	if !slices.Contains(l.tree(i).stops, at) {
		return false
	}
	if at == len(lane.Options) {
		lane.Pick, lane.Text = -1, l.typed(i)
	} else {
		if why := lane.Options[at].ReadOnly; why != "" && at != lane.Pick {
			l.refusal = why
			return false
		}
		lane.Pick, lane.Text = at, ""
	}
	l.settle()
	return true
}

func (l *Lanes) undo(i int) {
	l.Lanes[i].Pick, l.Lanes[i].Text = -1, ""
	l.settle()
}

// unpicked returns the first lane that still needs a pick, or -1.
func (l *Lanes) unpicked() int {
	for i, lane := range l.Lanes {
		if lane.Pick >= 0 || lane.Text != "" {
			continue
		}
		for j, o := range lane.Options {
			if l.spots[i].offered[j] && !o.Unfocusable && o.ReadOnly == "" {
				return i
			}
		}
	}
	return -1
}

// enter gives lane i, or the Submit row, the focus where the lane had it.
func (l *Lanes) enter(i int) {
	if l.active < len(l.spots) {
		l.spots[l.active].find.blur()
		if i == len(l.Lanes) {
			l.from = l.active
		}
	}
	l.active = i
	if i < len(l.spots) && l.spots[i].box {
		l.spots[i].find.focus()
	}
}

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

func (l *Lanes) toBox(i int) {
	if l.Lanes[i].Search != "" {
		l.spots[i].box = true
		l.spots[i].find.focus()
	}
}

func (l *Lanes) press(msg tea.KeyPressMsg, e edges, room func() int) (outcome, tea.Cmd) {
	l.refusal = ""
	switch msg.String() {
	case "right", "tab":
		l.move(1)
		return kept, nil
	case "left", "shift+tab":
		l.move(-1)
		return kept, nil
	}
	switch {
	case l.active == len(l.Lanes):
		return l.pressSubmit(msg.String(), e), nil
	case l.spots[l.active].find.open:
		return l.pressBox(msg, e)
	}
	return l.pressList(msg.String(), e, room), nil
}

// pressBox handles a key in the focused lane's search box.
func (l *Lanes) pressBox(msg tea.KeyPressMsg, e edges) (outcome, tea.Cmd) {
	i := l.active
	sp := &l.spots[i]
	switch key := msg.String(); key {
	case "down", "enter", "up":
		if t := l.tree(i); len(t.stops) > 0 {
			sp.box = false
			sp.find.blur()
			sp.cursor = t.end(key == "up", sp.cursor)
		}
		return kept, nil
	case "esc":
		if sp.find.query.Value == "" {
			return paneEdge(key, e), nil
		}
		sp.find.clear()
		l.keepCursor(i)
		return kept, nil
	case "backspace":
		if sp.find.query.Value == "" {
			return kept, nil
		}
	}
	cmd := sp.find.edit(msg)
	l.keepCursor(i)
	return kept, cmd
}

// pressList handles a key in the focused lane's options.
func (l *Lanes) pressList(key string, e edges, room func() int) outcome {
	i := l.active
	sp := &l.spots[i]
	t := l.tree(i)
	var typed string
	switch key {
	case "/":
		l.toBox(i)
	case "up", "down":
		pos, last := slices.Index(t.stops, sp.cursor), len(t.stops)-1
		if l.Lanes[i].Search != "" && (key == "up" && pos <= 0 || key == "down" && pos >= last) {
			l.toBox(i)
			break
		}
		t.pick(key, &sp.cursor, &typed)
	case "pgup", "pgdown":
		t.navigate(key, &sp.cursor, &typed, 0, pageSize(l.laneRoom(i, room())))
	case "enter":
		if !l.pick(i) {
			break
		}
		switch {
		case l.unpicked() >= 0:
			l.move(1)
		case l.Submit == "":
			return answered
		default:
			l.enter(len(l.Lanes))
		}
	case "space":
		if l.picked(i, sp.cursor) {
			l.undo(i)
		} else {
			l.pick(i)
		}
	case "backspace":
		if i > 0 {
			l.enter(i - 1)
		}
	default:
		return paneEdge(key, e)
	}
	return kept
}

// pressSubmit handles a key on the Submit row: Enter answers, or goes to a
// lane that needs a pick.
func (l *Lanes) pressSubmit(key string, e edges) outcome {
	switch key {
	case "enter", "space":
		if i := l.unpicked(); i >= 0 {
			l.enter(i)
			return kept
		}
		return answered
	case "up":
		l.enter(l.from)
	case "backspace":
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
	if l.Lanes[i].Search != "" {
		room -= 3
	}
	return max(room, 1)
}

func (l *Lanes) chrome() chrome {
	hint := l.Hint
	if l.entering() && l.SearchHint != "" {
		hint = l.SearchHint
	}
	return chrome{title: l.Title, body: l.Body, hint: hint, message: message{Error, l.refusal}, keepEmpty: true}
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
	lane := l.Lanes[i]
	options := lane.Options
	if lane.Typed != "" {
		options = append(slices.Clone(options), Option{Note: lane.Typed})
	}
	n := len(optionList{options: options, bare: true, picked: func(int) bool { return false }}.items(cells - 4).all)
	if lane.Search != "" {
		n += 3
	}
	return max(n, 1) + 2
}

// names lists the lanes with their picks, for one lane shown at a time.
func (l *Lanes) names(width int) string {
	var names []string
	for i, lane := range l.Lanes {
		name := lane.Title
		if label := l.pickLabel(i); label != "" {
			name += " ✓ " + label
		}
		role := Muted
		if i == l.active || l.active == len(l.Lanes) && i == l.from {
			role = Focus
		}
		names = append(names, role.Render(name))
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
// header, its title, or its search box.
func (l *Lanes) natural(i int) int {
	lane := l.Lanes[i]
	w := ansi.StringWidth(lane.Title) + 2
	if lane.Search != "" {
		w = max(w, ansi.StringWidth(lane.Search)+8)
	}
	for _, o := range lane.Options {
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
		w = max(w, len(groupIndent)*len(named)+4+ansi.StringWidth(o.annotated(o.Label, "")))
	}
	return w + 4
}

// column draws lane i framed, cells wide and rows tall, or as tall as it
// takes for -1.
func (l *Lanes) column(i, cells, rows int) []string {
	lane, sp := l.Lanes[i], &l.spots[i]
	b, role := lightBox, Header
	if i == l.active {
		b, role = heavyBox, Focus
	}
	title := lane.Title
	if label := l.pickLabel(i); label != "" {
		title += " ✓ " + label
	}
	inner := cells - 4
	options := l.options(i)
	var box []string
	if lane.Search != "" {
		box = sp.find.lines(inner)
	}
	list := optionList{
		options: options, cursor: sp.cursor, blurred: i != l.active || sp.box, bare: true,
		picked: func(j int) bool { return l.picked(i, j) },
	}.items(inner)
	if !slices.ContainsFunc(options, func(o Option) bool { return !o.Excluded }) {
		none := []string{Muted.Render("No options")}
		list = paneRows{all: none, window: func(int) []string { return none }}
	}
	var body []string
	switch room := rows - 2; {
	case rows < 0:
		body = slices.Concat(box, list.all)
	case rows < 3:
		return slices.Repeat([]string{spaces(cells)}, rows)
	default:
		if room <= len(box) {
			box = nil
		}
		body = slices.Concat(box, list.draw(room-len(box)))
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

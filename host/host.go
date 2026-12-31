package host

import (
	"encoding/json"
	"slices"
	"time"

	"ofam.dev/o-tui/fb"
	"ofam.dev/o-tui/presenter"
	"ofam.dev/o-tui/renderer"
	"ofam.dev/o-tui/screen"
	"ofam.dev/o-tui/value"
	"ofam.dev/o-tui/views"
)

// Rows is the collection source name that a page's lines occupy in its view.
const Rows = "rows"

// Reading is what a page has to show. Values is asked for each frame, since relative
// timestamps such as "3m ago" can change with time alone.
type Reading struct {
	Values func() []value.Field // of the page as a whole
	Lines  []Line
	Away   bool      // input goes to another part of the page
	Pins   int       // for a Spec with Tall: pinned ancestor rows to keep in sight
	Wake   time.Time // when the picture changes by itself
}

// Arrange constructs the collection presenter for the lines: presenter.NewList, NewTable or NewOutline.
type Arrange func(value.Loaded[presenter.Dataset], value.RegionState, presenter.Shape) presenter.CollectionPresenter

// Spec configures one declarative Host.
type Spec struct {
	View    []byte // a JSON-encoded views.ViewRecord
	Arrange Arrange
	// HeadingLines, Gap, Sticky and Outline shape the lines. Sections come from the lines themselves.
	HeadingLines, Gap int
	Sticky            bool
	Outline           presenter.OutlineRules
	MinW, MinH        int  // a smaller page receives small=true and does not scroll
	Chrome            int  // lines around the list, for page-sized motions
	Tall              bool // lines may be higher than the viewport, which scrolls through them
	Margin            bool // keep rows in sight around the cursor according to Settle.Scrolloff
	Stays             bool // cursor stays at its index when rows come and go rather than following its key
	// Stamp changes when Read would answer differently. Without it, Read runs at every step.
	Stamp func(Snapshot) string
	Read  func(Snapshot) Reading
	// Do runs first. Host handles default navigation intents unless Do returns handled=true.
	Do       func(Intent, Snapshot) ([]Effect, bool)
	Painters map[string]Painter // custom Go painters keyed by canvas name
	Moved    func()             // called when the cursor moves to another row
	Scope    string             // HitZone scope: "modal" inside a dialog, or "page" by default
}

// Host holds the strictly encapsulated runtime state of one declarative page.
type Host struct {
	spec      Spec
	views     views.Views
	view      views.Template
	draw      renderer.Renderer
	reading   Reading
	data      lines
	stamp     string
	read      bool
	rows      presenter.CollectionPresenter
	state     value.RegionState
	size      value.Size
	margin    int
	pastEnd   bool
	fitLines  int
	fitRows   int
	stay      int  // for Spec.Stays: target index preserved across row count changes
	resting   bool // frame is not live
	viewEnd   int  // row index after the last visible row
	roomOf    value.Size
	roomLines int // cached lines left by the view for the list; 0 means unknown
	palette   screen.Palette
	theme     value.Theme
}

// New compiles the view record in spec and initializes a Host.
// A malformed view record panics immediately so page tests catch view defects.
func New(spec Spec) *Host {
	h := &Host{spec: spec, views: views.New(), draw: renderer.New()}
	var rec views.ViewRecord
	if err := json.Unmarshal(spec.View, &rec); err != nil {
		panic("the view of a page: " + err.Error())
	}
	rec.Root = ExpandComponents(rec.Root)
	source := func(views.SourceInput) value.Loaded[presenter.Dataset] { return h.data.loaded() }
	if err := h.views.RegisterSource(views.SourceSpec{Name: Rows}, source); err != nil {
		panic(err.Error())
	}
	var wrong []views.Problem
	if h.view, wrong = h.views.Compile(rec); len(wrong) > 0 {
		panic(wrong[0].String())
	}
	h.build()
	return h
}

// WakeAt returns the next scheduled self-refresh timestamp from the last Reading.
func (h *Host) WakeAt() time.Time { return h.reading.Wake }

// Size returns the width and height from the last Settle or initial Draw.
func (h *Host) Size() (w, hi int) { return h.size.W, h.size.H }

// build re-presents the lines after data or state changes.
func (h *Host) build() {
	was := h.state.Cursor
	if h.spec.Stays {
		h.state.Cursor, h.state.At = "", h.stay
	}
	h.arrange()
	if h.state.Cursor != was {
		h.changed()
	}
}

func (h *Host) arrange() {
	h.roomLines = 0
	pins := h.reading.Pins
	if h.resting {
		pins = 0
	}
	shape := presenter.Shape{
		Lines: "lines", Group: "section", Heading: "heading", HeadingLines: h.spec.HeadingLines, Gap: h.spec.Gap, Sticky: h.spec.Sticky, Scrolloff: h.margin, ScrollPastEnd: h.pastEnd, Outline: h.spec.Outline,
		Tall: presenter.TallRows{
			On: h.spec.Tall, Above: "above", Below: "below", Active: "active", Caret: "caret", Away: h.reading.Away || h.resting, Pins: pins,
		},
	}
	h.take(h.spec.Arrange(h.data.loaded(), h.state, shape))
}

func (h *Host) take(next presenter.CollectionPresenter) { h.rows, h.state = next, next.State() }

func (h *Host) moved() {
	h.stay = h.state.At
	h.changed()
}

func (h *Host) changed() {
	h.roomLines = 0
	if h.spec.Moved != nil {
		h.spec.Moved()
	}
}

// Refresh re-reads the page when Stamp changed (or when Stamp is nil).
func (h *Host) Refresh(s Snapshot) {
	if s != nil {
		if pastEnd := s.ScrollPastEnd(); pastEnd != h.pastEnd {
			h.pastEnd = pastEnd
			if h.read {
				h.arrange()
			}
		}
	}
	stamp := ""
	if h.spec.Stamp != nil {
		if stamp = h.spec.Stamp(s); stamp != "" && h.read && stamp == h.stamp {
			return
		}
	}
	if h.spec.Read != nil {
		h.reading = h.spec.Read(s)
	} else {
		h.reading = Reading{}
	}
	h.data, h.stamp, h.read = linesOf(h.reading.Lines), stamp, true
	h.build()
}

// Current returns the index of the focused line among the lines of the last Reading.
func (h *Host) Current() (int, bool) {
	if h.rows.Count() == 0 {
		return 0, false
	}
	return h.data.index(string(h.state.Cursor))
}

// At returns the index of the focused row among the currently listed rows.
func (h *Host) At() int { return h.rows.State().At }

// Select moves the cursor to listed row index row.
func (h *Host) Select(row int) {
	h.state.Cursor, h.state.At = "", max(0, row)
	h.arrange()
	h.moved()
}

// Listed returns the Reading.Lines indices of every currently listed row, whether visible or scrolled out.
func (h *Host) Listed() []int {
	_, items := h.rows.Window(1 << 30)
	out := make([]int, len(items))
	for i, it := range items {
		out[i], _ = h.data.index(it.Ref().ID)
	}
	return out
}

// Open reports whether children under key are currently shown.
func (h *Host) Open(key string) bool {
	return slices.Contains(h.state.Folded, value.NodeID(key)) == h.spec.Outline.Closed
}

// Folded returns the sorted list of toggled fold keys.
func (h *Host) Folded() (out []string) {
	for _, key := range h.state.Folded {
		out = append(out, string(key))
	}
	slices.Sort(out)
	return out
}

// SetOpen sets whether children under key are shown.
func (h *Host) SetOpen(key string, open bool) {
	if h.Open(key) == open {
		return
	}
	next, _, _ := h.rows.Transition(value.UIMotion{Kind: value.MotionFold, To: refOf(key)})
	h.take(next)
	h.read = false // a page may read other lines now
}

// Focus moves the cursor to the line with Key == key, reporting whether it is currently listed.
func (h *Host) Focus(key string) bool {
	next, _, _ := h.rows.Transition(value.UIMotion{Kind: value.MotionTo, To: refOf(key)})
	h.take(next)
	h.moved()
	return h.state.Cursor == value.NodeID(key)
}

// Show refreshes the page with the cursor on key. If key is not listed, it opens inside and tries again.
func (h *Host) Show(key, inside string, s Snapshot) {
	at, try := h.state.At, func() bool {
		h.state.Cursor, h.read = value.NodeID(key), false
		h.Refresh(s)
		return h.rows.Count() > 0 && h.state.Cursor == value.NodeID(key)
	}
	if !try() {
		h.SetOpen(inside, true)
		h.state.At, h.stay = at, at
		try()
	}
}

// Reset returns the cursor to the first line while preserving folded state.
func (h *Host) Reset() {
	h.state, h.read = value.RegionState{Folded: h.state.Folded}, false
	h.data, h.viewEnd, h.stay = lines{}, 0, 0
	h.build()
	h.moved()
}

func (h *Host) move(m value.UIMotion) {
	m.Kind = value.MotionMove
	if h.rows.Count() == 0 {
		h.state.Cursor, h.state.At = "", 0
		h.arrange()
	}
	next, _, _ := h.rows.Transition(m)
	h.take(next)
	h.moved()
}

// Do runs Refresh -> Spec.Do -> built-in navigation (if unhandled) -> Refresh -> settle.
func (h *Host) Do(in Intent, s Snapshot) []Effect {
	h.Refresh(s)
	var out []Effect
	done := false
	if h.spec.Do != nil {
		out, done = h.spec.Do(in, s)
	}
	if !done {
		out = append(out, h.step(in, s)...)
	}
	if _, isSettle := in.(Settle); done || !isSettle || !h.read {
		h.Refresh(s)
	}
	h.settle()
	return out
}

func (h *Host) step(in Intent, s Snapshot) (out []Effect) {
	switch in := in.(type) {
	case Settle:
		h.size = value.Size{W: in.W, H: in.H}
		changed := false
		if s != nil {
			if pastEnd := s.ScrollPastEnd(); pastEnd != h.pastEnd {
				h.pastEnd = pastEnd
				changed = true
			}
		}
		if m := max(0, in.Scrolloff); m != h.margin {
			h.margin = m
			changed = true
		}
		if changed {
			h.build()
		}
	case Select:
		h.move(value.UIMotion{By: in.Index - h.state.At, Name: "lines", Height: h.scrolls()})
	case Wheel:
		h.move(value.UIMotion{By: in.Delta, Name: "wheel", Height: h.wheelHeight()})
	case JumpRoot:
		h.move(value.UIMotion{By: in.Delta, Name: "section"})
	case Click:
		h.move(value.UIMotion{By: in.Index - h.state.At})
		if in.Double && h.spec.Do != nil {
			out, _ = h.spec.Do(Command{Name: "open"}, s)
		}
	}
	return out
}

func (h *Host) wheelHeight() int {
	if h.small(h.size) || h.size == (value.Size{}) {
		return 0
	}
	return h.listHeight(h.size)
}

// ScrollTop positions the first visible row directly (used by line-viewport hosts).
func (h *Host) ScrollTop(top int) {
	if h.rows.Count() == 0 {
		return
	}
	top = max(0, min(top, h.rows.Count()-1))
	h.state.Top, h.state.At, h.state.Cursor = top, top, ""
	h.arrange()
	h.settle()
}

func (h *Host) scrolls() int {
	if !h.spec.Tall || h.small(h.size) || h.size == (value.Size{}) {
		return 0
	}
	return h.listHeight(h.size)
}

func (h *Host) small(size value.Size) bool { return size.W < h.spec.MinW || size.H < h.spec.MinH }

// settle scrolls until the cursor is in sight.
func (h *Host) settle() {
	if h.small(h.size) {
		return
	}
	height := h.listHeight(h.size)
	rowsCount := h.rows.Count()
	if height != h.fitLines || rowsCount != h.fitRows {
		// Refit on resize or growth. Removing rows alone must not pull a
		// scrolled viewport back up just to fill space below the last row.
		refit := height != h.fitLines || rowsCount > h.fitRows
		h.fitLines, h.fitRows = height, rowsCount
		if h.pastEnd && refit {
			h.pastEnd = false
			h.arrange()
			next, _, _ := h.rows.Transition(value.UIMotion{Kind: value.MotionMove, Height: height})
			h.take(next)
			h.pastEnd = true
			h.arrange()
		}
	}
	next, _, _ := h.rows.Transition(value.UIMotion{Kind: value.MotionMove, Height: height})
	h.take(next)
	h.stay = h.state.At
	win, _ := h.rows.Window(height)
	h.viewEnd = win.Total - win.After
}

// Facts reports the current cursor, viewport bounds, and focused line index.
func (h *Host) Facts(s Snapshot) Facts {
	if h.spec.Stamp == nil {
		h.Refresh(s)
	}
	n := h.rows.Count()
	c := Cursor{Size: n, Chrome: h.spec.Chrome, RowHeight: 1, HasViewport: true, InHistory: true}
	if n > 0 {
		c.At, c.ViewTop = h.state.At, min(h.state.Top, n-1)
		if c.ViewBottom = h.viewEnd - 1; h.viewEnd <= c.ViewTop || h.viewEnd > n {
			c.ViewBottom = n - 1
		}
	}
	f := Facts{Cursor: c}
	f.Line, f.HasFocused = h.Current()
	return f
}

func (h *Host) bind(size value.Size, height int, live bool) views.ViewNode {
	fields := []value.Field{{Name: "live", Value: value.BoolOf(live)}, {Name: "small", Value: value.BoolOf(h.small(size))}}
	if h.reading.Values != nil {
		fields = append(fields, h.reading.Values()...)
	}
	return h.views.Bind(h.view, views.BindInput{
		State:       value.StateSnapshot{Viewport: size},
		Item:        presenter.NewItem(value.Record{Fields: fields}, value.NounDef{}, nil, nil),
		Collections: map[string]presenter.CollectionPresenter{Rows: h.rows},
		Heights:     map[string]int{Rows: height},
	})
}

func (h *Host) listHeight(size value.Size) int {
	if h.roomLines > 0 && h.roomOf == size {
		return h.roomLines
	}
	h.roomOf, h.roomLines = size, 1
	tree := h.draw.Layout(h.bind(size, 0, true), value.Rect{W: size.W, H: size.H}, h.theme, "")
	for b := range tree.Boxes() {
		if b.Kind == views.Scroll {
			h.roomLines = max(1, b.Rect.H)
		}
	}
	h.forget()
	return h.roomLines
}

// Draw lays out, paints, blits, registers hit zones, and invokes custom painters on c.
func (h *Host) Draw(c Canvas, s Snapshot) {
	if c.Screen == nil {
		return
	}
	area := value.Rect{X: c.Area.X, Y: c.Area.Y, W: c.Area.W, H: c.Area.H}
	fresh := h.size == (value.Size{})
	if fresh {
		h.size = area.Size()
	}
	if h.spec.Stamp == nil {
		h.Refresh(s)
	}
	if fresh {
		h.settle()
	}
	if !c.Live {
		h.resting = true
		h.arrange()
		defer func() { h.resting = false; h.arrange() }()
	}
	if h.theme.ID == "" || h.palette != c.Palette {
		h.palette, h.theme = c.Palette, themeOf(c.Palette)
	}
	height := h.listHeight(area.Size())
	tree := h.draw.Layout(h.bind(area.Size(), height, c.Live), area, h.theme, "")
	h.colorsFor(tree.Tones())
	buf := fb.On(c.Screen)
	buf.Blit(area, h.draw.Paint(tree, area, h.theme, ""))
	for layer := 1; layer < tree.Layers(); layer++ {
		at, grid := h.draw.PaintLayer(tree, layer, h.theme, "")
		buf.BlitLayer(layer, at, grid)
	}
	h.tellScreen(c, s, tree, height)
	h.forget()
}

func (h *Host) forget() {
	views.Reuse(h.views)
	renderer.Reuse(h.draw)
}

// Area returns the laid-out rectangle of a named canvas at the size of the last Settle.
func (h *Host) Area(canvas string) (at value.Rect, ok bool) {
	tree := h.draw.Layout(h.bind(h.size, 0, true), value.Rect{W: h.size.W, H: h.size.H}, h.theme, "")
	for b := range tree.Boxes() {
		if b.Canvas == canvas {
			at, ok = b.Rect, true
		}
	}
	h.forget()
	return at, ok
}

// Place captures the current cursor key, index, and top scroll offset for persistence.
func (h *Host) Place(s Snapshot) presenter.Kept {
	h.Refresh(s)
	row := presenter.Kept{At: h.state.At, Top: h.state.Top}
	if h.rows.Count() > 0 {
		row.ID = string(h.state.Cursor)
	}
	return row
}

// Return restores a previously captured cursor position.
func (h *Host) Return(to presenter.Kept, s Snapshot) {
	h.read = false
	h.Refresh(s)
	h.state.At = max(0, to.At)
	if to.ID != "" && h.data.has(to.ID) {
		h.state.Cursor = value.NodeID(to.ID)
	} else {
		h.state.Cursor = ""
	}
	at := h.state.At
	h.viewEnd = 0
	h.arrange()
	h.state.Top = max(0, to.Top)
	if to.ID != "" && string(h.state.Cursor) == to.ID {
		h.state.Top = max(0, h.state.Top+h.state.At-at)
	}
	h.arrange()
	h.stay = h.state.At
}

// Keep encodes the cursor position, folded keys, and caller-supplied fields for session persistence.
func (h *Host) Keep(s Snapshot, own ...value.Field) value.Fields {
	out := append(value.Fields{{Name: "row", Value: asValue(h.Place(s))}}, own...)
	if len(h.state.Folded) > 0 {
		var open []value.Field
		for _, key := range h.state.Folded {
			open = append(open, value.Field{Name: string(key), Value: value.BoolOf(true)})
		}
		out = append(out, value.Field{Name: "open", Value: value.ObjectOf(open...)})
	}
	return out
}

// Resume restores cursor position and folded state from JSON produced by Keep.
func (h *Host) Resume(raw json.RawMessage, s Snapshot) {
	var k struct {
		Row  presenter.Kept  `json:"row"`
		Open map[string]bool `json:"open"`
	}
	if !ReadKept(raw, &k) {
		return
	}
	for key, open := range k.Open {
		if open && !slices.Contains(h.state.Folded, value.NodeID(key)) {
			h.state.Folded = append(h.state.Folded, value.NodeID(key))
		}
	}
	slices.Sort(h.state.Folded)
	h.Return(k.Row, s)
}

func asValue(kept presenter.Kept) (out value.FieldValue) {
	raw, err := json.Marshal(kept)
	if err == nil {
		_ = out.UnmarshalJSON(raw)
	}
	return out
}

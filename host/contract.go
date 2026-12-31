// Package host runs a declarative page whose layout is a views.ViewRecord.
// The page supplies rows of named values and command handlers; Host tracks cursor,
// scrolloff, scroll-past-end, folding, persistence, layout, hit zones, and cell blitting.
package host

import (
	"encoding/json"
	"errors"

	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/renderer"
	"ofam.dev/o-tui/screen"
	"ofam.dev/o-tui/value"
)

// Snapshot is the read-only environment passed to Host during Refresh, Do, Facts, Draw,
// and cursor persistence. A nil Snapshot is valid and leaves scroll-past-end unchanged.
type Snapshot interface {
	ScrollPastEnd() bool
}

// StaticSnapshot is a simple Snapshot value with a fixed scroll-past-end preference.
type StaticSnapshot struct {
	PastEnd bool
}

// ScrollPastEnd reports whether lists should scroll past the last row up to scrolloff.
func (s StaticSnapshot) ScrollPastEnd() bool { return s.PastEnd }

// Intent is an input delivered to Host.Do.
type Intent interface{ hostIntent() }

// Settle reports the available viewport size and Vim-style scrolloff margin.
type Settle struct {
	W, H      int
	Covered   bool
	Scrolloff int
}

// Select moves the cursor to row Index.
type Select struct{ Index int }

// Wheel reports a mouse-wheel scroll over the page (negative = up, positive = down).
type Wheel struct {
	Delta int
	Kind  string
	ID    string
	X, Y  int
}

// JumpRoot steps across section or root boundaries by Delta steps.
type JumpRoot struct{ Delta int }

// Click reports a click on a painted hit zone. Double triggers Command{Name: "open"} when unhandled.
type Click struct {
	Kind   string
	ID     string
	Index  int
	Sub    int
	X, Y   int
	Double bool
}

// Command is a named host or page operation (for example "open" on double-click).
type Command struct {
	Name string
	N    int
	Arg  string
}

// CustomIntent wraps a caller-defined intent value so Spec.Do handles it inside Host.Do's
// Refresh -> Spec.Do -> Refresh -> settle lifecycle.
type CustomIntent struct{ Value any }

func (Settle) hostIntent()       {}
func (Select) hostIntent()       {}
func (Wheel) hostIntent()        {}
func (JumpRoot) hostIntent()     {}
func (Click) hostIntent()        {}
func (Command) hostIntent()      {}
func (CustomIntent) hostIntent() {}

// Effect is a side-effect returned by Spec.Do and forwarded out of Host.Do.
type Effect any

// Cursor describes the host's list or grid cursor and visible viewport bounds.
type Cursor struct {
	At, Size, Chrome, RowHeight int
	Columns                     int
	ViewTop, ViewBottom         int
	HasViewport                 bool
	InHistory                   bool
}

// Facts describes the host's current cursor, viewport, and focused line index.
type Facts struct {
	Cursor     Cursor
	Line       int  // index in Reading.Lines of the focused row
	HasFocused bool // true when a row is focused
}

// Canvas is one frame's drawing target for Host.Draw.
type Canvas struct {
	Screen  *screen.Screen
	Area    screen.Rect
	Palette screen.Palette
	Live    bool // false while input focus is elsewhere (e.g. an overlay over the page)
	// OnText, when set, is called for every placed text fragment painted in the frame.
	OnText func(renderer.PlacedText)
	// OnMark, when set, is called for every placed box carrying the "record" trait with its line index.
	OnMark func(line int, ref value.Ref, at screen.Rect)
	// User is an optional caller-owned context forwarded onto Place.Canvas.User for custom Painters.
	User any
}

// Painter draws a named canvas region that Go renders directly inside a declarative view.
type Painter func(Place)

// Place is the geometry, styling, and row context passed to a Painter.
// Line is -1 outside the list, and Back is the background color painted behind Clip.
type Place struct {
	Canvas   Canvas
	Snapshot Snapshot
	Rect     screen.Rect
	Clip     screen.Rect // the visible intersection of Rect
	Line     int
	Focused  bool
	Active   bool // focused and input goes here
	Back     vt.Color
	Fore     vt.Color // resolved from the canvas tone
	Attrs    vt.Attr  // resolved from the canvas weight/style
}

// ReadKept decodes a persisted JSON payload into into. Fields whose JSON type changed
// are left untouched; returns false only when the payload cannot be decoded at all.
func ReadKept(kept json.RawMessage, into any) bool {
	var otherType *json.UnmarshalTypeError
	err := json.Unmarshal(kept, into)
	return err == nil || errors.As(err, &otherType)
}

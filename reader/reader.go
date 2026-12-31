// Package reader provides a scrollable framed document/file viewer built on
// ofam.dev/o-tui/markdown and ofam.dev/o-tui/screen, with plain/formatted toggling,
// pluggable custom formatters, and host.Cursor scroll integration.
package reader

import (
	"fmt"
	"path/filepath"

	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/host"
	"ofam.dev/o-tui/screen"
)

// Document is the content shown by a View. Truncated indicates the source continues beyond Text.
type Document struct {
	Path          string // optional path (used for default title/subtitle and format detection)
	Title         string // optional display title override (defaults to filepath.Base(Path))
	Subtitle      string // optional muted subtitle shown beside title
	Format        string // optional explicit format ("markdown", "text", etc.); empty auto-detects from Path
	Text          string
	Truncated     bool
	TruncatedNote string // optional note appended to position counter when Truncated (default ", and the file goes on")
}

// Content is a laid-out scrollable line sequence rendered by View.
// Callers may supply custom Content implementations (e.g. JSON outlines, CSV tables, syntax highlighters)
// via Options.Layout, or rely on the built-in Markdown & plain-text layout engine.
type Content interface {
	Format() string
	Len() int
	Draw(scr *screen.Screen, i, x, y, w int, fg, bg vt.Color, pal screen.Palette)
}

// LayoutFunc lays out doc for width columns, returning rendered Content.
// When plain is true, the formatter should show text as written.
type LayoutFunc func(doc Document, width int, plain bool) Content

// Options configures a reader View.
type Options struct {
	Plain       bool       // start in plain/as-written mode
	Layout      LayoutFunc // optional custom formatter; nil uses built-in Markdown/text renderer
	FooterHints string     // optional footer hint prefix; empty uses default hints
}

// KeyBinding describes one default normal-mode key binding for the reader.
type KeyBinding struct {
	Key     string
	Mode    string
	Command string
}

// DefaultKeys returns the standard reader key bindings.
func DefaultKeys() []KeyBinding {
	return []KeyBinding{
		{Key: "esc", Mode: "normal", Command: "close"},
		{Key: "q", Mode: "normal", Command: "close"},
		{Key: "v", Mode: "normal", Command: "switch"},
		{Key: "space", Mode: "normal", Command: "page_down"},
		{Key: "y", Mode: "normal", Command: "copy_path"},
		{Key: "o", Mode: "normal", Command: "open"},
	}
}

// Event is an outcome returned by View.Command.
type Event interface{ readerEvent() }

// Close requests closing the reader view.
type Close struct{}

// Action requests a host-handled action (such as "copy_path" or "open") for Path.
type Action struct {
	Name string
	Path string
}

func (Close) readerEvent()  {}
func (Action) readerEvent() {}

// View holds the private state of a scrollable document reader.
type View struct {
	doc         Document
	layout      LayoutFunc
	footerHints string
	lines       Content
	w, h        int
	top         int
	plain       bool
	chosen      bool
}

// New creates a reader View for doc configured by opts.
func New(doc Document, opts Options) *View {
	lay := opts.Layout
	if lay == nil {
		lay = DefaultLayout
	}
	return &View{
		doc:         doc,
		layout:      lay,
		footerHints: opts.FooterHints,
		plain:       opts.Plain,
	}
}

func (v *View) rows() int { return max(1, v.h-5) }
func (v *View) last() int {
	if v.lines == nil {
		return 0
	}
	return max(0, v.lines.Len()-v.rows())
}

// Top returns the 0-based index of the first visible line.
func (v *View) Top() int { return v.top }

// Plain reports whether the reader is currently showing unformatted plain text.
func (v *View) Plain() bool { return v.plain }

// Chosen reports whether the user has explicitly toggled plain/formatted mode.
func (v *View) Chosen() bool { return v.chosen }

// SetPlain updates plain mode unless the user already toggled it explicitly.
func (v *View) SetPlain(plain bool) {
	if v.chosen || plain == v.plain {
		return
	}
	v.plain = plain
	v.lay()
	v.ScrollTo(v.top)
}

// ForceRelayout re-runs layout at the current width (e.g. when a host style setting changed).
func (v *View) ForceRelayout() {
	v.lay()
	v.ScrollTo(v.top)
}

// ScrollTo clamps and sets the top visible line index.
func (v *View) ScrollTo(top int) { v.top = max(0, min(top, v.last())) }

// PageDown advances by one viewport height minus one overlap row.
func (v *View) PageDown() { v.ScrollTo(v.top + v.rows() - 1) }

// PageUp moves backward by one viewport height minus one overlap row.
func (v *View) PageUp() { v.ScrollTo(v.top - (v.rows() - 1)) }

// Settle updates viewport dimensions and lays out content if width changed.
func (v *View) Settle(w, h int) {
	if w != v.w || v.lines == nil {
		v.w = w
		v.lay()
	}
	v.h = h
	v.ScrollTo(v.top)
}

// Select sets the top visible line index.
func (v *View) Select(index int) { v.ScrollTo(index) }

// Command executes a named reader command ("close", "switch", "page_down", "page_up", "copy_path", "open").
func (v *View) Command(name string) Event {
	switch name {
	case "close":
		return Close{}
	case "switch":
		v.plain, v.chosen = !v.plain, true
		v.lay()
		v.ScrollTo(v.top)
	case "page_down":
		v.PageDown()
	case "page_up":
		v.PageUp()
	case "copy_path":
		return Action{Name: "copy_path", Path: v.doc.Path}
	case "open":
		return Action{Name: "open", Path: v.doc.Path}
	}
	return nil
}

// Cursor describes the scrollable viewport for standard list motions (j/k/G/gg/ctrl+d/ctrl+u).
func (v *View) Cursor() host.Cursor {
	return host.Cursor{At: v.top, Size: v.last() + 1, RowHeight: 1}
}

// LineCount returns the total number of laid-out lines.
func (v *View) LineCount() int {
	if v.lines == nil {
		return 0
	}
	return v.lines.Len()
}

func (v *View) lay() {
	if v.w <= 0 {
		return
	}
	v.lines = v.layout(v.doc, max(8, v.w-4), v.plain)
}

// Draw paints the framed reader into r on scr using pal.
func (v *View) Draw(scr *screen.Screen, r screen.Rect, pal screen.Palette) {
	if scr == nil || r.W < 6 || r.H < 6 {
		return
	}
	if r.W != v.w || r.H != v.h || v.lines == nil {
		v.Settle(r.W, r.H)
	}
	scr.DrawBox(r, pal.Focus, pal.Surface, true)
	x, w := r.X+2, r.W-4
	if w < 1 {
		return
	}
	how := "text"
	if v.lines != nil && v.lines.Format() != "" {
		how = v.lines.Format()
	}
	if v.plain {
		how += ", as it is"
	}
	title := v.doc.Title
	if title == "" && v.doc.Path != "" {
		title = filepath.Base(v.doc.Path)
	}
	at := scr.DrawBadge(x, r.Y+1, x+w, how, pal.Bg, pal.Cyan, true) + 1
	at = scr.DrawTruncated(at, r.Y+1, max(0, x+w-at), title, pal.Text, pal.Surface, vt.AttrBold) + 2
	if v.doc.Subtitle != "" && at < x+w {
		scr.DrawTruncated(at, r.Y+1, x+w-at, v.doc.Subtitle, pal.Muted, pal.Surface, 0)
	}

	total := v.LineCount()
	for row := 0; row < v.rows() && v.top+row < total; row++ {
		v.lines.Draw(scr, v.top+row, x, r.Y+3+row, w, pal.Text, pal.Surface, pal)
	}

	foot := r.Y + r.H - 2
	place := "0 of 0"
	if total > 0 {
		place = fmt.Sprintf("%d–%d of %d", v.top+1, min(total, v.top+v.rows()), total)
	}
	if v.doc.Truncated {
		note := v.doc.TruncatedNote
		if note == "" {
			note = ", and the file goes on"
		}
		place += note
	}
	other := "v as it is"
	if v.plain {
		other = "v laid out"
	}
	hints := v.footerHints
	if hints == "" {
		hints = "j/k scroll · space page · " + other + " · esc close"
	}
	placeW := screen.StringWidth(place)
	scr.DrawTruncated(x, foot, max(0, w-placeW-2), hints, pal.Muted, pal.Surface, 0)
	if placeW < w {
		scr.DrawText(x+w-placeW, foot, placeW, place, pal.TextDim, pal.Surface, 0)
	}
}

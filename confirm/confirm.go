// Package confirm is a reusable confirmation dialog for destructive or guarded actions,
// focusing Cancel by default so an accidental Enter stays safe, with optional settle delay,
// scroll-to-read gating for long descriptions, and explicit button-choice enforcement.
package confirm

import (
	"fmt"
	"strings"
	"time"

	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/host"
	"ofam.dev/o-tui/screen"
)

// Options configures a new confirmation Dialog.
type Options struct {
	Title          string
	Badge          string
	TargetLabel    string
	TargetMeta     string
	TargetIcon     string
	TargetColor    string
	Body           string
	ConfirmLabel   string
	CancelLabel    string
	HardDanger     bool
	DefaultConfirm bool // focus Confirm initially for non-destructive confirmations
	// Settle is how long a yes is ignored after the dialog was first drawn and after each key,
	// so that a key meant for something else, or a held one, never says yes. 0 takes it at once.
	Settle time.Duration
	// ByChoice disables direct 'y' confirmation: the Confirm button must be selected first.
	ByChoice bool
}

// KeyBinding describes one default normal-mode key binding for a confirmation dialog.
type KeyBinding struct {
	Key     string
	Mode    string
	Command string
}

// DefaultKeys returns the standard confirmation dialog key bindings.
func DefaultKeys() []KeyBinding {
	return []KeyBinding{
		{Key: "y", Mode: "normal", Command: "confirm"},
		{Key: "Y", Mode: "normal", Command: "confirm"},
		{Key: "n", Mode: "normal", Command: "cancel"},
		{Key: "N", Mode: "normal", Command: "cancel"},
		{Key: "esc", Mode: "normal", Command: "cancel"},
		{Key: "q", Mode: "normal", Command: "cancel"},
		{Key: "enter", Mode: "normal", Command: "submit"},
		{Key: "space", Mode: "normal", Command: "submit"},
		{Key: "tab", Mode: "normal", Command: "toggle"},
		{Key: "backtab", Mode: "normal", Command: "toggle"},
	}
}

// Event is an outcome returned by Dialog.Command.
type Event interface{ confirmEvent() }

// Accepted is emitted when the user confirms the action.
type Accepted struct{}

// Cancelled is emitted when the user cancels the confirmation dialog.
type Cancelled struct{}

// Status is emitted when confirmation is blocked (unread text, settle delay, or ByChoice).
type Status struct{ Text string }

func (Accepted) confirmEvent()  {}
func (Cancelled) confirmEvent() {}
func (Status) confirmEvent()    {}

// Dialog holds the private state of an open confirmation dialog.
type Dialog struct {
	title        string
	badge        string
	targetLabel  string
	targetMeta   string
	targetIcon   string
	targetColor  string
	body         string
	confirmLabel string
	cancelLabel  string
	hardDanger   bool
	selected     int // 0 = Cancel (safe default), 1 = Confirm
	settle       time.Duration
	byChoice     bool
	quietSince   time.Time // the first drawing or the last key
	lastKey      string
	early        bool // the key at hand came too soon to be a yes

	w, h  int
	lines []string // the text, wrapped for w
	top   int      // the first line that shows
	seen  int      // the lines from the start that were on the screen
	drawn bool
}

// New creates a confirmation Dialog with Cancel selected by default unless
// DefaultConfirm is set on a non-destructive confirmation.
func New(o Options) *Dialog {
	sel := 0
	if o.DefaultConfirm && !o.HardDanger {
		sel = 1
	}
	return &Dialog{
		title:        o.Title,
		badge:        o.Badge,
		targetLabel:  o.TargetLabel,
		targetMeta:   o.TargetMeta,
		targetIcon:   o.TargetIcon,
		targetColor:  o.TargetColor,
		body:         o.Body,
		confirmLabel: o.ConfirmLabel,
		cancelLabel:  o.CancelLabel,
		hardDanger:   o.HardDanger,
		selected:     sel,
		settle:       o.Settle,
		byChoice:     o.ByChoice,
	}
}

// Pressed records every key press before the dialog handles it. Repeating the same key
// requires twice the settle duration to guard against key-repeat accidents.
func (d *Dialog) Pressed(key string, now time.Time) {
	wait := d.settle
	if key == d.lastKey {
		wait *= 2
	}
	d.early = d.settle > 0 && (d.quietSince.IsZero() || now.Sub(d.quietSince) < wait)
	d.quietSince, d.lastKey = now, key
}

// Shown records when the dialog first appeared on screen. Only the first call counts.
func (d *Dialog) Shown(now time.Time) {
	if d.quietSince.IsZero() {
		d.quietSince = now
	}
}

func (d *Dialog) accept() Event {
	if d.Unread() {
		if d.room() < 1 {
			return Status{Text: "Make the window larger first: this question does not fit in it"}
		}
		where := "j scrolls to the end, then answer"
		if d.top > d.seen { // the end shows, but not what comes before it
			where = "k goes back to what you did not see"
		}
		return Status{Text: "You did not see all of it yet. " + where}
	}
	if d.early {
		return Status{Text: "Too soon to count: read it, wait a moment, answer again"}
	}
	return Accepted{}
}

// Placed reports whether the dialog knows its viewport dimensions.
func (d *Dialog) Placed() bool { return d.w > 0 }

// Place updates the dialog's viewport dimensions and re-wraps text if width changed.
func (d *Dialog) Place(w, h int) {
	if w != d.w {
		read := d.drawn && d.seen >= len(d.lines)
		d.lines, d.seen = d.text(w), 0
		if read {
			d.seen = len(d.lines)
		}
	}
	d.w, d.h = w, h
	d.scroll(d.top)
}

// text collects all prose shown in the dialog body, folding any truncated header lines into it.
func (d *Dialog) text(w int) []string {
	iw := w - 4
	var cut []string
	for _, line := range []struct {
		text string
		room int
	}{{d.title, iw - screen.StringWidth(d.badge) - 6}, {d.targetLabel, iw - 4}, {d.targetMeta, iw - 4}} {
		if screen.StringWidth(line.text) > max(line.room, 8) {
			cut = append(cut, line.text)
		}
	}
	body := strings.Join(append(cut, d.body), "\n")
	if body == "" {
		return nil
	}
	var out []string
	for para := range strings.SplitSeq(body, "\n") {
		lines, _, _ := screen.WrapCells(para, 0, iw)
		for i := range lines[1:] { // leading word-join space does not begin a wrapped line
			lines[i+1] = strings.TrimPrefix(lines[i+1], " ")
		}
		out = append(out, lines...)
	}
	return out
}

func (d *Dialog) room() int {
	if !d.low() {
		return d.h - frameLines
	}
	if d.targetMeta == "" {
		return d.h - lowFrameLines
	}
	return d.h - lowFrameLines - 1
}

// low reports whether the viewport is short enough that blank spacer rows are omitted.
func (d *Dialog) low() bool { return d.h-frameLines < min(4, len(d.lines)) }

// Long reports whether the dialog body requires scrolling at its current size.
func (d *Dialog) Long() bool { return d.Placed() && len(d.lines) > max(0, d.room()) }

// Rows reports how many body lines are currently visible.
func (d *Dialog) Rows() int {
	if d.Long() {
		return max(1, d.room()-1)
	}
	return len(d.lines)
}

func (d *Dialog) scroll(top int) { d.top = max(0, min(top, len(d.lines)-d.Rows())) }

// Unread reports whether part of the body text has never been visible on screen.
func (d *Dialog) Unread() bool {
	if !d.drawn {
		return d.Long()
	}
	return d.seen < len(d.lines)
}

// Accent is the colour of the dialog's border, badge and focused confirm button.
func (d *Dialog) Accent(pal screen.Palette) vt.Color {
	if d.hardDanger {
		return pal.Rose
	}
	return pal.Amber
}

func (d *Dialog) Choice() int         { return d.selected }
func (d *Dialog) SetChoice(idx int)   { d.selected = max(0, min(idx, 1)) }
func (d *Dialog) StepChoice(step int) { d.SetChoice(d.selected + step) }
func (d *Dialog) Toggle()             { d.selected = (d.selected + 1) % 2 }
func (d *Dialog) Confirming() bool    { return d.selected == 1 }
func (d *Dialog) Top() int            { return d.top }
func (d *Dialog) LineCount() int      { return len(d.lines) }

// Select scrolls the body when Long, or chooses a button index otherwise.
func (d *Dialog) Select(index int) {
	if d.Long() {
		d.scroll(index)
		return
	}
	d.SetChoice(index)
}

// Click handles a mouse click on a dialog hit zone.
func (d *Dialog) Click(kind string, index int) {
	if kind == "choice" {
		d.SetChoice(index)
	}
}

// Command handles one named command ("confirm", "cancel", "submit", "toggle") and returns
// Accepted, Cancelled, Status, or nil.
func (d *Dialog) Command(name string) Event {
	switch name {
	case "confirm":
		if d.byChoice {
			return Status{Text: "This needs more than y: tab chooses " + d.confirmLabel + ", enter does it"}
		}
		return d.accept()
	case "cancel":
		return Cancelled{}
	case "submit":
		if d.Confirming() {
			return d.accept()
		}
		return Cancelled{}
	case "toggle":
		d.Toggle()
	}
	return nil
}

// Cursor describes the dialog's scrollable body cursor when Long, or its 2-button choice cursor.
func (d *Dialog) Cursor() host.Cursor {
	if d.Long() {
		return host.Cursor{At: d.top, Size: len(d.lines) - d.Rows() + 1, RowHeight: 1, Chrome: d.h - d.Rows()}
	}
	return host.Cursor{At: d.selected, Size: 2, RowHeight: 1}
}

// frameLines is what the dialog needs around its text.
const frameLines = 12

// lowFrameLines is that without empty lines and without the line below the name.
const lowFrameLines = 6

// Height is how many lines a box of this width needs to show the whole text.
func (d *Dialog) Height(w int) int { return len(d.text(w)) + frameLines }

// Draw paints the confirmation dialog into box on scr using pal, registering modal choice hit zones.
func (d *Dialog) Draw(scr *screen.Screen, box screen.Rect, pal screen.Palette) {
	scr.DrawBox(box, d.Accent(pal), pal.Surface, true)

	x := box.X + 2
	iw := box.W - 4
	y := box.Y + 1
	footerY := box.Y + box.H - 2
	d.Place(box.W, box.H)
	low, strip := d.low(), 2
	if low && d.targetMeta == "" {
		strip = 1
	}
	space := func() { // an empty line, where there is room for one
		if !low {
			y++
		}
	}

	tx := scr.DrawBadge(x, y, x+iw, d.badge, pal.Bg, d.Accent(pal), true) + 2
	scr.DrawTruncated(tx, y, max(x+iw-tx, 8), d.title, pal.Text, pal.Surface, vt.AttrBold)
	y++
	space()

	// Target summary strip
	scr.FillRect(screen.Rect{X: x, Y: y, W: iw, H: strip}, ' ', pal.Text, pal.Bg, 0)
	tCol := pal.SemanticColor(d.targetColor)
	scr.DrawText(x+1, y, 2, d.targetIcon, tCol, pal.Bg, vt.AttrBold)
	scr.DrawTruncated(x+3, y, max(iw-4, 8), d.targetLabel, pal.Text, pal.Bg, vt.AttrBold)
	if d.targetMeta != "" {
		scr.DrawTruncated(x+3, y+1, max(iw-4, 8), d.targetMeta, pal.Muted, pal.Bg, 0)
	}
	y += strip
	space()

	d.drawn = true
	if d.room() >= 1 || len(d.lines) == 0 {
		if end := d.top + d.Rows(); d.top <= d.seen {
			d.seen = max(d.seen, end)
		}
	}
	for _, line := range d.lines[d.top : d.top+d.Rows()] {
		scr.DrawText(x, y, iw, line, pal.TextDim, pal.Surface, 0)
		y++
	}
	if d.Long() {
		more := "↑ k scrolls back"
		if left := len(d.lines) - d.top - d.Rows(); left > 0 {
			more = fmt.Sprintf("↓ %d more lines · j scrolls", left)
		} else if d.Unread() {
			more = "↑ k goes back to what you did not see"
		}
		scr.DrawTruncated(x, y, iw, more, d.Accent(pal), pal.Surface, vt.AttrBold)
		y++
	}
	space()

	// Action buttons (Cancel selected by default; Confirm highlighted unmistakably when focused)
	if y < footerY-1 && !low {
		scr.DrawHLine(x, y, iw, pal.Border, pal.Surface)
		y += 2
	}
	btnY := min(y, footerY-2)
	if low {
		btnY = footerY - 1
	}
	cancelLabel := fmt.Sprintf("  %s (n)  ", d.cancelLabel)
	confirmLabel, help := fmt.Sprintf("  %s (y)  ", d.confirmLabel), "y confirm · n/esc cancel · h/l, j/k or tab switch · enter select"
	if d.byChoice {
		confirmLabel, help = "  "+d.confirmLabel+"  ", "tab chooses, enter does it · n/esc cancel"
	}
	if d.Long() {
		help = "j/k scroll · tab choose · n/esc cancel · " + map[bool]string{true: "a yes counts after the end", false: "you saw all of it"}[d.Unread()]
	}
	cancelX := x
	var cancelEnd, confirmX, confirmEnd int
	if d.selected == 0 {
		cancelEnd = scr.DrawBadge(cancelX, btnY, x+iw, "▸"+cancelLabel, pal.Bg, pal.Focus, true)
		confirmX = cancelEnd + 3
		confirmEnd = scr.DrawBadge(confirmX, btnY, x+iw, confirmLabel, pal.TextDim, pal.SurfaceHi, false)
	} else {
		cancelEnd = scr.DrawBadge(cancelX, btnY, x+iw, cancelLabel, pal.TextDim, pal.SurfaceHi, false)
		confirmX = cancelEnd + 3
		confirmEnd = scr.DrawBadge(confirmX, btnY, x+iw, "▸"+confirmLabel, pal.Bg, d.Accent(pal), true)
	}
	if cancelEnd > cancelX {
		scr.AddHit(screen.HitZone{
			Rect:  screen.Rect{X: cancelX, Y: btnY, W: cancelEnd - cancelX, H: 1},
			Scope: "modal",
			Kind:  "choice",
			ID:    "cancel",
			Index: 0,
		})
	}
	if confirmEnd > confirmX {
		scr.AddHit(screen.HitZone{
			Rect:  screen.Rect{X: confirmX, Y: btnY, W: confirmEnd - confirmX, H: 1},
			Scope: "modal",
			Kind:  "choice",
			ID:    "confirm",
			Index: 1,
		})
	}

	scr.DrawTruncated(x, footerY, iw, help, pal.Muted, pal.Surface, 0)
}

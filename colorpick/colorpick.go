package colorpick

import (
	"cmp"
	"slices"
	"strings"

	"ofam.dev/o-edit/textedit"
	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/host"
	"ofam.dev/o-tui/screen"
	"ofam.dev/o-tui/searchbox"
)

// Options configures a new color Picker.
type Options struct {
	Title        string
	Current      string
	HexMode      bool
	ExtraOptions []string // additional named options included in semantic mode
	Swatches     []Swatch // optional custom swatch list; nil uses built-in swatches
}

// KeyBinding describes one default key binding for the color picker.
type KeyBinding struct {
	Key     string
	Mode    string
	When    string
	Command string
}

// DefaultKeys returns the standard color picker key bindings.
func DefaultKeys(hexMode bool) []KeyBinding {
	rows := []KeyBinding{
		{Key: "esc", Mode: "insert", Command: "normal"},
		{Key: "enter", Mode: "insert", When: "hexInput", Command: "confirm_hex"},
		{Key: "enter", Mode: "insert", Command: "normal"},
	}
	for _, pair := range [][2]string{
		{"enter", "confirm"}, {"esc", "close"}, {"q", "close"},
		{"/", "filter"}, {"i", "filter"}, {"a", "filter"}, {"A", "filter"},
	} {
		rows = append(rows, KeyBinding{Key: pair[0], Mode: "normal", Command: pair[1]})
	}
	if hexMode {
		rows = append(rows,
			KeyBinding{Key: "#", Mode: "normal", Command: "hex_input"},
			KeyBinding{Key: "c", Mode: "normal", Command: "hex_input"},
		)
	}
	return rows
}

// Event is a sealed outcome returned by Picker.Command or Picker.Click.
type Event interface{ colorpickEvent() }

// Picked is emitted when the user confirms a semantic color name or "#RRGGBB" hex value.
type Picked struct{ Value string }

// Cancelled is emitted when the user closes the color picker without picking.
type Cancelled struct{}

func (Picked) colorpickEvent()    {}
func (Cancelled) colorpickEvent() {}

// FilterFunc reports whether sw matches query. Returning nil from Options or SetFilter
// uses the built-in fuzzy searchbox matcher over Swatch Name, Hex, and Group.
type FilterFunc func(query string, sw Swatch) bool

// DrawFilterBarFunc paints a custom filter bar row inside [x, x+w) at y.
// When nil in DrawOptions, Picker renders a built-in filter bar.
type DrawFilterBarFunc func(scr *screen.Screen, x, y, w int, editing bool, buf *textedit.Buffer, matched, total int, pal screen.Palette)

// DrawOptions configures one frame of Picker.Draw.
type DrawOptions struct {
	Live          bool
	Filter        FilterFunc        // optional per-frame filter override
	DrawFilterBar DrawFilterBarFunc // optional custom filter bar painter
}

// Picker holds the strictly encapsulated state of a visual color swatch picker.
type Picker struct {
	title, current, hexErr             string
	hexMode, editing, hexInput         bool
	swatches                           []Swatch
	buf, hexBuf                        *textedit.Buffer
	cursor, topRow, cols, lastW, lastH int
	filter                             FilterFunc
	host                               *host.Host
	see                                *sight
}

// New creates a color Picker configured by opts.
func New(opts Options) *Picker {
	sw := buildSwatches(opts)
	cur := 0
	want := strings.TrimSpace(opts.Current)
	if opts.HexMode {
		if norm, ok := NormalizeHex(want); ok {
			want = norm
		}
	}
	for i, s := range sw {
		if (opts.HexMode && strings.EqualFold(s.Hex, want)) || strings.EqualFold(s.Name, want) {
			cur = i
			break
		}
	}
	initHex := "#"
	if norm, ok := NormalizeHex(opts.Current); ok {
		initHex = norm
	}
	p := &Picker{
		title:    cmp.Or(strings.TrimSpace(opts.Title), "Pick Color"),
		current:  want,
		hexMode:  opts.HexMode,
		swatches: sw,
		buf:      textedit.New(""),
		hexBuf:   textedit.New(initHex),
		cursor:   cur,
		cols:     3,
	}
	return p.initHost()
}

// SetFilter installs a custom swatch filter (nil restores the built-in fuzzy filter).
func (p *Picker) SetFilter(fn FilterFunc) { p.filter = fn }

// Title returns the picker's title.
func (p *Picker) Title() string { return p.title }

// Current returns the initially selected color value.
func (p *Picker) Current() string { return p.current }

// HexMode reports whether the picker returns TrueColor #RRGGBB hex codes.
func (p *Picker) HexMode() bool { return p.hexMode }

// Editing reports whether text input (filter or hex entry) is active.
func (p *Picker) Editing() bool { return p.editing }

// HexInput reports whether custom #RRGGBB hex entry is active.
func (p *Picker) HexInput() bool { return p.hexInput }

// HexError returns the latest custom hex validation error, or "".
func (p *Picker) HexError() string { return p.hexErr }

// Caret returns the rune offset of the active input buffer cursor.
func (p *Picker) Caret() int { return p.activeBuf().Cursor() }

// TextLen returns the rune length of the active input buffer.
func (p *Picker) TextLen() int { return p.activeBuf().Len() }

// EditText returns the text of the active input buffer (hex buffer or filter buffer).
func (p *Picker) EditText() string { return p.activeBuf().String() }

// Query returns the current filter query string.
func (p *Picker) Query() string { return p.buf.String() }

// Columns returns the active swatch grid column count.
func (p *Picker) Columns() int { return max(1, p.cols) }

// TopRow returns the 0-based index of the first visible swatch grid row.
func (p *Picker) TopRow() int { return p.topRow }

// Total returns the unfiltered number of swatches.
func (p *Picker) Total() int { return len(p.swatches) }

// Count returns the number of swatches matching the current filter.
func (p *Picker) Count() int { return len(p.filtered(p.filter)) }

// Filtered returns a copy of the swatches matching the active filter.
func (p *Picker) Filtered() []Swatch { return slices.Clone(p.filtered(p.filter)) }

// Selected returns the currently focused swatch, if any.
func (p *Picker) Selected() (Swatch, bool) {
	items := p.filtered(p.filter)
	if len(items) == 0 {
		return Swatch{}, false
	}
	return items[max(0, min(p.cursor, len(items)-1))], true
}

// Cursor describes the swatch grid cursor for standard navigation bindings.
func (p *Picker) Cursor() host.Cursor {
	items := p.filtered(p.filter)
	return host.Cursor{
		At:        max(0, min(p.cursor, max(0, len(items)-1))),
		Size:      len(items),
		Columns:   max(1, p.cols),
		Chrome:    10,
		RowHeight: 1,
	}
}

func (p *Picker) activeBuf() *textedit.Buffer {
	if p.hexInput {
		return p.hexBuf
	}
	return p.buf
}

func (p *Picker) filtered(fn FilterFunc) []Swatch {
	q := strings.TrimSpace(p.buf.String())
	if q == "" {
		return p.swatches
	}
	var out []Swatch
	if fn != nil {
		for _, sw := range p.swatches {
			if fn(q, sw) {
				out = append(out, sw)
			}
		}
	} else {
		m := searchbox.Compile("fuzzy", q)
		for _, sw := range p.swatches {
			if searchbox.Matches(m, q, sw.Name, sw.Hex, sw.Group) {
				out = append(out, sw)
			}
		}
	}
	if p.hexMode {
		if norm, ok := NormalizeHex(q); ok && !slices.ContainsFunc(out, func(sw Swatch) bool { return strings.EqualFold(sw.Hex, norm) }) {
			out = append([]Swatch{{Name: "custom", Hex: norm, Group: "Custom"}}, out...)
		}
	}
	return out
}

func gridColsFor(hexMode bool, w int) int {
	cellW := 18
	if hexMode {
		cellW = 22
	}
	return max(1, min(5, max(16, w-4)/cellW))
}

func visibleGridRowsFor(h int) int {
	if h <= 0 {
		return 6
	}
	return max(1, h-10)
}

func settleGrid(cursor, topRow, cols, w, h, n int, hexMode bool) (nextCursor, nextTop, nextCols int) {
	nextCols = max(1, cols)
	if w > 0 {
		nextCols = gridColsFor(hexMode, w)
	}
	if n <= 0 {
		return 0, 0, nextCols
	}
	nextCursor = max(0, min(cursor, n-1))
	row := nextCursor / nextCols
	vis := visibleGridRowsFor(h)
	totalRows := (n + nextCols - 1) / nextCols
	nextTop = topRow
	if row < nextTop {
		nextTop = row
	} else if row >= nextTop+vis {
		nextTop = row - vis + 1
	}
	nextTop = max(0, min(nextTop, max(0, totalRows-vis)))
	return nextCursor, nextTop, nextCols
}

func (p *Picker) settle(n int) {
	p.cursor, p.topRow, p.cols = settleGrid(p.cursor, p.topRow, p.cols, p.lastW, p.lastH, n, p.hexMode)
}

// Settle updates viewport dimensions and clamps grid cursor and scroll offset.
func (p *Picker) Settle(w, h int) {
	p.lastW, p.lastH = w, h
	p.settle(len(p.filtered(p.filter)))
}

// Type delivers a typed rune while editing (filter or custom hex input).
func (p *Picker) Type(r rune) bool {
	if !p.editing {
		return false
	}
	if p.hexInput {
		p.hexErr = ""
		p.hexBuf.TypeRune(r)
		return true
	}
	if !searchbox.TypeRune(p.buf, r) {
		return false
	}
	p.cursor = 0
	p.settle(len(p.filtered(p.filter)))
	return true
}

// ReplaceBeforeCaret atomically replaces back runes before the caret in the active buffer.
func (p *Picker) ReplaceBeforeCaret(back int, text string) {
	p.hexErr = ""
	p.activeBuf().ReplaceBeforeCaret(back, text)
	if !p.hexInput {
		p.cursor = 0
		p.settle(len(p.filtered(p.filter)))
	}
}

// Edit applies a readline editing operation (or moves swatch focus on previous/next while filtering).
func (p *Picker) Edit(op string) bool {
	if !p.editing {
		return false
	}
	items := p.filtered(p.filter)
	if !p.hexInput && (op == "previous" || op == "next") {
		step := 1
		if op == "previous" {
			step = -1
		}
		p.moveBy(step, len(items))
		return true
	}
	changed := p.activeBuf().ApplyReadline(op)
	if changed && !p.hexInput {
		p.cursor = 0
		p.settle(len(p.filtered(p.filter)))
	}
	return changed
}

// Select moves the cursor to swatch index.
func (p *Picker) Select(index int) {
	items := p.filtered(p.filter)
	if len(items) > 0 {
		p.cursor = max(0, min(index, len(items)-1))
		p.settle(len(items))
	}
}

// Click handles a mouse click on a picker hit zone, confirming on double-click.
func (p *Picker) Click(kind string, index int, double bool) Event {
	items := p.filtered(p.filter)
	if kind == "swatch" && index >= 0 && index < len(items) {
		p.cursor = index
		p.settle(len(items))
		if double {
			return p.command("confirm", items)
		}
	}
	return nil
}

// Wheel moves the swatch cursor vertically by delta grid rows.
func (p *Picker) Wheel(delta int) {
	p.moveBy(delta*max(1, p.cols), len(p.filtered(p.filter)))
}

// Command executes a named picker command ("normal", "filter", "hex_input", "confirm_hex",
// "left", "right", "up", "down", "first", "last", "confirm", "close").
func (p *Picker) Command(name string) Event {
	return p.command(name, p.filtered(p.filter))
}

func (p *Picker) moveBy(delta, n int) {
	if n <= 0 {
		return
	}
	p.cursor = max(0, min(p.cursor+delta, n-1))
	p.settle(n)
}

func (p *Picker) command(name string, items []Swatch) Event {
	switch name {
	case "normal":
		p.editing, p.hexInput, p.hexErr = false, false, ""
	case "filter":
		p.editing, p.hexInput, p.hexErr = true, false, ""
		p.buf.ApplyReadline("end")
	case "hex_input":
		if p.hexMode {
			p.editing, p.hexInput, p.hexErr = true, true, ""
			if strings.TrimSpace(p.hexBuf.String()) == "" {
				p.hexBuf.Set("#")
			}
			p.hexBuf.ApplyReadline("end")
		}
	case "confirm_hex":
		if norm, ok := NormalizeHex(p.hexBuf.String()); ok {
			return Picked{Value: norm}
		}
		p.hexErr = "Enter 3 or 6 hex digits (e.g. #38BDF8)"
	case "left":
		p.moveBy(-1, len(items))
	case "right":
		p.moveBy(1, len(items))
	case "down":
		p.moveBy(max(1, p.cols), len(items))
	case "up":
		p.moveBy(-max(1, p.cols), len(items))
	case "first":
		p.cursor = 0
		p.settle(len(items))
	case "last":
		p.cursor = max(0, len(items)-1)
		p.settle(len(items))
	case "confirm":
		if len(items) == 0 {
			if p.hexMode {
				if norm, ok := NormalizeHex(p.buf.String()); ok {
					return Picked{Value: norm}
				}
			}
			return nil
		}
		sw := items[max(0, min(p.cursor, len(items)-1))]
		val := sw.Name
		if p.hexMode {
			val = sw.Hex
		}
		return Picked{Value: val}
	case "close":
		return Cancelled{}
	}
	return nil
}

// drawDefaultFilterBar renders a clean standalone filter bar when DrawOptions.DrawFilterBar is nil.
func drawDefaultFilterBar(sc *screen.Screen, x, y, iw int, editing bool, buf *textedit.Buffer, matched, total int, pal screen.Palette) {
	sc.FillRect(screen.Rect{X: x, Y: y, W: iw, H: 1}, ' ', pal.Text, pal.Bg, 0)
	tag, tagFG, tagBG := "NORMAL", pal.Bg, pal.Cyan
	if editing {
		tag, tagFG, tagBG = "FILTER", pal.Bg, pal.Emerald
	}
	tx := sc.DrawBadge(x, y, x+iw, tag, tagFG, tagBG, true) + 1
	rightX := x + iw
	if matched >= 0 && total >= 0 {
		cnt := strings.TrimSpace(itoa(matched) + " / " + itoa(total))
		cntW := screen.StringWidth(cnt) + 2
		if rightX-tx >= cntW+10 {
			rightX -= cntW
			cntFG := pal.TextDim
			if matched == 0 && total > 0 && strings.TrimSpace(buf.String()) != "" {
				cntFG = pal.Rose
			}
			sc.DrawBadge(rightX, y, rightX+cntW, cnt, cntFG, pal.SurfaceHi, false)
			rightX--
		}
	}
	filterW := max(rightX-tx-2, 6)
	vis, cur := screen.WindowLine(buf.String(), buf.Cursor(), filterW)
	sc.DrawText(tx, y, filterW+2, "> "+vis, pal.Amber, pal.Bg, vt.AttrBold)
	if editing {
		sc.SetCursor(tx+2+min(cur, filterW-1), y, true)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

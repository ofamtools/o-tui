package pill

import (
	"strconv"

	"github.com/mattn/go-runewidth"
	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/screen"
)

// defaultNarrow is the widest line that still shows "first mark and total"
// instead of "marks and +N" when MarkLine.Narrow is not set.
const defaultNarrow = 3

// Mark is one single-cell mark of a MarkLine.
type Mark struct {
	Key   string         // caller's identifier, returned with the mark's area
	Glyph string         // first rune is drawn; a wide glyph draws as a dot
	Color vt.Color       // glyph colour (ignored while focused or dim)
	Fill  vt.Color       // optional cell fill (ignored while focused or dim)
	Dim   bool           // dimmed inactive state
	Hit   screen.HitZone // optional clickable hit zone (registered when Hit.Kind != "")
}

// MarkLine describes one line of marks. Marks keep the caller's order; the first
// one stays in sight, so put the most urgent one first.
type MarkLine struct {
	Marks    []Mark
	Gap      int            // cells between marks (0 = none)
	Focused  bool           // whether Marks[FocusIdx] has the keyboard focus
	FocusIdx int            // index of the focused mark, kept in sight
	Tail     string         // muted text after the marks; dropped before a mark or the count is
	BG       vt.Color       // background of the line's cells
	Narrow   int            // widest "mark and total" width (0 = 3, <0 = only when nothing else fits)
	MoreHit  screen.HitZone // optional hit zone of the +N or total (registered when Kind != "")
}

// MarkArea is the cell area of one drawn mark.
type MarkArea struct {
	Index int // index into MarkLine.Marks
	Key   string
	Rect  screen.Rect
}

// MarkLineResult reports what DrawMarks drew.
type MarkLineResult struct {
	Cells int         // cells used, never more than the width
	Rows  int         // height to reserve: one line, also with no marks
	Marks []MarkArea  // drawn marks, left to right
	More  screen.Rect // area of the +N or total (zero when not drawn)
	Rest  int         // marks not drawn
}

// DrawMarks paints line at (x, y) within width cells. Marks that do not fit are
// counted in "+N"; in a narrow line the first mark (and the focused one) is
// followed by the total number of marks instead. Only the focused mark uses the
// palette's focus colours.
func DrawMarks(s *screen.Screen, x, y, width int, line MarkLine, pal screen.Palette) MarkLineResult {
	res := MarkLineResult{Rows: 1}
	if s == nil || width <= 0 || len(line.Marks) == 0 {
		return res
	}
	focus := -1
	if line.Focused && line.FocusIdx >= 0 && line.FocusIdx < len(line.Marks) {
		focus = line.FocusIdx
	}
	gap := max(0, line.Gap)

	tail := line.Tail
	shown, count, compact := planMarks(len(line.Marks), width-runewidth.StringWidth(tail), focus, gap, line.Narrow)
	if tail != "" && (compact || len(shown) == 0) {
		tail = ""
		shown, count, compact = planMarks(len(line.Marks), width, focus, gap, line.Narrow)
	}
	if compact {
		gap = 0
	}

	cx, right := x, x+width
	space := func() {
		for range gap {
			cx = s.DrawText(cx, y, right-cx, " ", pal.Muted, line.BG, 0)
		}
	}
	res.Marks = make([]MarkArea, 0, len(shown))
	for n, i := range shown {
		if n > 0 {
			space()
		}
		m := line.Marks[i]
		fg, bg, attrs := markColors(m, i == focus, line.BG, pal)
		s.DrawText(cx, y, 1, string(SingleCellGlyph(m.Glyph)), fg, bg, attrs)
		area := screen.Rect{X: cx, Y: y, W: 1, H: 1}
		res.Marks = append(res.Marks, MarkArea{Index: i, Key: m.Key, Rect: area})
		addMarkHit(s, m.Hit, area)
		cx++
	}
	res.Rest = len(line.Marks) - len(shown)
	if count != "" {
		space()
		from := cx
		cx = s.DrawText(cx, y, right-cx, count, pal.Muted, line.BG, 0)
		res.More = screen.Rect{X: from, Y: y, W: cx - from, H: 1}
		addMarkHit(s, line.MoreHit, res.More)
	}
	if tail != "" {
		cx = s.DrawText(cx, y, right-cx, tail, pal.Muted, line.BG, 0)
	}
	res.Cells = cx - x
	return res
}

// planMarks picks the indexes of the drawn marks and the count text for n marks
// in width cells. compact reports the "first mark and total" form, which has no gaps.
func planMarks(n, width, focus, gap, narrow int) (shown []int, count string, compact bool) {
	if width <= 0 {
		return nil, "", true
	}
	if n <= width && n+(n-1)*gap <= width {
		shown = make([]int, n)
		for i := range shown {
			shown[i] = i
		}
		return shown, "", false
	}
	if narrow == 0 {
		narrow = defaultNarrow
	}
	if width > narrow {
		need := 1
		if focus > 0 {
			need = 2
		}
		for k := min(n-1, width); k >= need; k-- {
			count = "+" + strconv.Itoa(n-k)
			if k+k*gap+len(count) > width {
				continue
			}
			// The first mark stays; the other k-1 are a window that holds the focus.
			start := max(1, focus-k+2)
			shown = append(make([]int, 0, k), 0)
			for i := start; i < start+k-1; i++ {
				shown = append(shown, i)
			}
			return shown, count, false
		}
	}
	shown = []int{0}
	switch {
	case focus > 0 && width == 1:
		shown[0] = focus // one cell: what the keyboard acts on wins
	case focus > 0:
		shown = append(shown, focus)
	}
	count = strconv.Itoa(n)
	if n == 1 || len(shown)+len(count) > width {
		count = "" // a cut number would be a wrong number
	}
	return shown, count, true
}

func markColors(m Mark, focused bool, lineBG vt.Color, pal screen.Palette) (fg, bg vt.Color, attrs vt.Attr) {
	switch {
	case focused:
		return pal.Bg, pal.Focus, vt.AttrBold
	case m.Dim:
		return pal.Muted, lineBG, 0
	}
	bg = lineBG
	if !m.Fill.IsDefault() {
		bg = NonFocusColor(m.Fill, pal.Surface, pal)
	}
	return NonFocusColor(m.Color, pal.Text, pal), bg, vt.AttrBold
}

func addMarkHit(s *screen.Screen, zone screen.HitZone, area screen.Rect) {
	if zone.Kind != "" {
		zone.Rect = area
		s.AddHit(zone)
	}
}

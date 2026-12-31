package searchbox

import (
	"slices"
	"strings"

	"github.com/mattn/go-runewidth"
	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/screen"
)

// HighlightStyle returns a high-contrast semantic highlight style (fg, bg, attrs)
// that NEVER collides with the exclusive pal.Focus accent color.
func HighlightStyle(fg, bg vt.Color, attrs vt.Attr, pal screen.Palette) (vt.Color, vt.Color, vt.Attr) {
	hlFG := pal.Amber
	if hlFG == pal.Focus || hlFG.IsDefault() {
		for _, cand := range []vt.Color{pal.Cyan, pal.Emerald, pal.Text} {
			if cand != pal.Focus && !cand.IsDefault() {
				hlFG = cand
				break
			}
		}
	}
	hlBG := bg
	if bg != pal.FocusBg && !pal.RunningBg.IsDefault() && pal.RunningBg != pal.Focus && pal.RunningBg != pal.FocusBg {
		hlBG = pal.RunningBg
	}
	return hlFG, hlBG, attrs | vt.AttrBold | vt.AttrUnderline
}

// DrawHighlighted draws text truncated to maxWidth cells while highlighting any
// rune positions covered by spans using a non-Focus semantic style.
// When highlight is false or spans is empty, it delegates directly to sc.DrawTruncated.
func DrawHighlighted(
	sc *screen.Screen,
	x, y, maxWidth int,
	text string,
	fg, bg vt.Color,
	attrs vt.Attr,
	spans []Span,
	pal screen.Palette,
	highlight bool,
) int {
	if sc == nil || maxWidth <= 0 {
		return x
	}
	if !highlight || len(spans) == 0 {
		return sc.DrawTruncated(x, y, maxWidth, text, fg, bg, attrs)
	}
	sw, sh := sc.Size()
	if y < 0 || y >= sh {
		return x
	}
	limit := min(x+maxWidth, sw)
	if limit <= x {
		return x
	}
	needsEllipsis := runewidth.StringWidth(text) > maxWidth
	if needsEllipsis && maxWidth == 1 {
		return sc.DrawText(x, y, 1, "…", fg, bg, attrs)
	}
	drawLimit := limit
	if needsEllipsis {
		drawLimit = min(x+maxWidth-1, sw)
	}

	hlFG, hlBG, hlAttrs := HighlightStyle(fg, bg, attrs, pal)
	cx := x
	runeIdx := 0
	for _, r := range text {
		if r == '\n' || r == '\r' {
			break
		}
		if r == '\t' {
			r = ' '
		}
		rw := runewidth.RuneWidth(r)
		if rw <= 0 {
			runeIdx++
			continue
		}
		if cx+rw > drawLimit {
			break
		}
		cfg, cbg, cattr := fg, bg, attrs
		if SpanContains(spans, runeIdx) {
			cfg, cbg, cattr = hlFG, hlBG, hlAttrs
		}
		if cx >= 0 {
			sc.SetCell(cx, y, vt.Cell{Rune: r, FG: cfg, BG: cbg, Attrs: cattr, Width: uint8(rw)})
			if rw == 2 && cx+1 < drawLimit {
				sc.SetCell(cx+1, y, vt.Cell{Rune: 0, FG: cfg, BG: cbg, Attrs: cattr, Width: 0})
			}
		}
		cx += rw
		runeIdx++
	}
	if needsEllipsis && cx < limit {
		sc.SetCell(cx, y, vt.Cell{Rune: '…', FG: fg, BG: bg, Attrs: attrs, Width: 1})
		cx++
	}
	return cx
}

// MarkArea highlights spans found in each already-drawn line of area, skipping any
// excluded rectangles in without (such as embedded terminals).
func MarkArea(sc *screen.Screen, area screen.Rect, without []screen.Rect, spans func(string) []Span, pal screen.Palette) {
	if sc == nil || spans == nil {
		return
	}
	skip := func(x, y int) bool {
		for _, r := range without {
			if x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H {
				return true
			}
		}
		return false
	}
	w, h := sc.Size()
	for y := max(0, area.Y); y < min(h, area.Y+area.H); y++ {
		var line []rune
		var at []int // the column of each rune
		for x := max(0, area.X); x < min(w, area.X+area.W); x++ {
			cell := sc.CellAt(x, y)
			switch {
			case skip(x, y):
				line, at = append(line, '\n'), append(at, x)
			case cell.Rune != 0:
				line, at = append(line, cell.Rune), append(at, x)
			case cell.Width != 0:
				line, at = append(line, ' '), append(at, x)
			}
		}
		for _, sp := range spans(string(line)) {
			for i := sp.Start; i < min(sp.End, len(at)); i++ {
				if skip(at[i], y) {
					continue
				}
				for x := at[i]; x < at[i]+max(1, int(sc.CellAt(at[i], y).Width)); x++ {
					cell := sc.CellAt(x, y)
					cell.FG, cell.BG, cell.Attrs = HighlightStyle(cell.FG, cell.BG, cell.Attrs, pal)
					sc.SetCell(x, y, cell)
				}
			}
		}
	}
}

// MarkMatches overlays match highlight styling onto already-drawn cells starting at (x, y).
// text must match the runes painted at (x, y) (e.g., after painting pills or custom spans).
func MarkMatches(sc *screen.Screen, x, y, maxWidth int, text string, spans []Span, pal screen.Palette) {
	if sc == nil || len(spans) == 0 {
		return
	}
	at, limit, i := x, x+maxWidth, 0
	for _, r := range text {
		w := runewidth.RuneWidth(r)
		if at+w > limit {
			return
		}
		if SpanContains(spans, i) {
			for col := at; col < at+w; col++ {
				cell := sc.CellAt(col, y)
				cell.FG, cell.BG, cell.Attrs = HighlightStyle(cell.FG, cell.BG, cell.Attrs, pal)
				sc.SetCell(col, y, cell)
			}
		}
		at += w
		i++
	}
}

// Matches tests title and secondary strings against m. In fuzzy mode, the query may
// fuzzy-match title, whereas secondary text requires every whitespace-delimited query word
// to appear verbatim (case-insensitively) to avoid spurious subsequence hits on long prose.
func Matches(m Matcher, text, title string, more ...string) bool {
	if m == nil || m.IsEmpty() {
		return true
	}
	if _, ok := m.MatchText(title); ok {
		return true
	}
	all := title + "\n" + strings.Join(more, "\n")
	if !m.Fuzzy() {
		return slices.ContainsFunc(append([]string{all}, more...), func(one string) bool {
			_, ok := m.MatchText(one)
			return ok
		})
	}
	all = strings.ToLower(all)
	for _, word := range strings.Fields(strings.ToLower(text)) {
		if !strings.Contains(all, word) {
			return false
		}
	}
	return true
}

// Found returns the slice indices of items for which match returns true.
func Found[T any](items []T, match func(T) bool) []int {
	var rows []int
	for i, item := range items {
		if match(item) {
			rows = append(rows, i)
		}
	}
	return rows
}

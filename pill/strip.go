package pill

import (
	"fmt"
	"strings"

	"github.com/mattn/go-runewidth"
	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/screen"
)

// StripOptions configures horizontal windowing and overflow for DrawStrip and MeasureStrip.
type StripOptions struct {
	MaxItems int // maximum items shown at once (0 = unlimited)
	FocusIdx int // index of focused item to keep visible (-1 = none)
}

func overflowFormat(st Style) string {
	if st.OverflowFmt != "" {
		return st.OverflowFmt
	}
	return " +%d"
}

func scrollLeftMarker(st Style) string {
	if st.ScrollLeft != "" {
		return st.ScrollLeft
	}
	if st.Variant == VariantCompact {
		return "‹"
	}
	return "‹ "
}

// MeasureStrip computes the horizontal window [start, end) of pills that fits within maxW,
// preserving opts.FocusIdx when set, along with the exact cell width and overflow suffix.
func MeasureStrip(pills []Pill, maxW int, st Style, opts StripOptions) (width, start, end int, suffix string) {
	if maxW <= 0 || len(pills) == 0 {
		return 0, 0, 0, ""
	}
	gap := effectiveGap(st)
	leftMarker := scrollLeftMarker(st)
	leftW := runewidth.StringWidth(leftMarker)
	ovFmt := overflowFormat(st)

	limit := len(pills)
	if opts.MaxItems > 0 && opts.MaxItems < limit {
		limit = opts.MaxItems
	}
	focus := opts.FocusIdx
	if focus < 0 || focus >= len(pills) {
		focus = -1
	}

	widths := make([]int, len(pills))
	for i, p := range pills {
		widths[i] = Measure(p, st)
	}

	for n := limit; n > 0; n-- {
		s := 0
		if focus >= 0 {
			s = max(0, focus-n+1)
		}
		e := min(len(pills), s+n)
		s = max(0, e-n)

		need := 0
		for i := s; i < e; i++ {
			if i > s {
				need += gap
			}
			need += widths[i]
		}
		if s > 0 && maxW >= leftW+1 {
			need += leftW
		}
		suf := ""
		if e < len(pills) {
			suf = fmt.Sprintf(ovFmt, len(pills)-e)
			need += runewidth.StringWidth(suf)
		}
		if need <= maxW || n == 1 {
			// Compute actual drawn width capped to maxW.
			w := 0
			if s > 0 && maxW >= leftW+1 {
				w += leftW
			}
			for i := s; i < e; i++ {
				if i > s {
					w += gap
				}
				w += widths[i]
			}
			if suf != "" && runewidth.StringWidth(suf) <= maxW-w {
				w += runewidth.StringWidth(suf)
			} else if suf != "" {
				suf = ""
			}
			return min(maxW, w), s, e, suf
		}
	}
	return 0, 0, 0, ""
}

// DrawStrip paints a single-row horizontal strip of pills inside [x, x+maxW),
// keeping opts.FocusIdx in view, drawing left/right overflow indicators, and registering
// hit zones for every visible pill. Returns the final X column and number of pills drawn.
func DrawStrip(s *screen.Screen, x, y, maxW int, pills []Pill, st Style, opts StripOptions, pal screen.Palette) (endX int, drawn int) {
	if s == nil || maxW <= 0 || len(pills) == 0 {
		return x, 0
	}
	_, start, end, suffix := MeasureStrip(pills, maxW, st, opts)
	if end <= start {
		return x, 0
	}
	right := x + maxW
	cx := x
	gap := effectiveGap(st)
	leftMarker := scrollLeftMarker(st)
	if start > 0 && maxW >= runewidth.StringWidth(leftMarker)+1 {
		cx = s.DrawText(cx, y, right-cx, leftMarker, pal.Muted, st.RowBG, 0)
	}
	gapStr := ""
	if gap > 0 {
		gapStr = strings.Repeat(" ", gap)
	}
	for i := start; i < end && cx < right; i++ {
		p := pills[i]
		if opts.FocusIdx == i {
			p.Focused = true
		}
		pillStyle := st
		if end-start == 1 {
			pillStyle.AllowTruncate = true
		}
		nx := Draw(s, cx, y, right, p, pillStyle, pal)
		if nx == cx {
			break
		}
		cx = nx
		drawn++
		if i+1 < end && gap > 0 && cx < right {
			cx = s.DrawText(cx, y, right-cx, gapStr, pal.Muted, st.RowBG, 0)
		}
	}
	if suffix != "" && runewidth.StringWidth(suffix) <= right-cx {
		cx = s.DrawText(cx, y, right-cx, suffix, pal.Muted, st.RowBG, 0)
	}
	return cx, drawn
}

// MeasureWrapped reports how many vertical rows pills need when wrapped across width columns.
func MeasureWrapped(pills []Pill, width int, st Style) int {
	if width <= 0 || len(pills) == 0 {
		return 0
	}
	gap := effectiveGap(st)
	lineStep := 1 + max(0, st.LineGap)
	rows := 1
	cx := 0
	for _, p := range pills {
		pw := Measure(p, st)
		if pw == 0 {
			continue
		}
		if cx > 0 && cx+gap+pw > width {
			rows += lineStep
			cx = 0
		}
		if cx > 0 {
			cx += gap
		}
		cx += min(pw, width)
	}
	return rows
}

// DrawWrapped paints pills wrapped across multiple rows inside area, registering a
// screen.HitZone for each rendered pill. If pills exceed area.H, the final line renders
// a muted overflow indicator when space allows. Returns rows occupied and pills drawn.
func DrawWrapped(s *screen.Screen, area screen.Rect, pills []Pill, st Style, pal screen.Palette) (rows int, drawn int) {
	if s == nil || area.W <= 0 || area.H <= 0 || len(pills) == 0 {
		return 0, 0
	}
	gap := effectiveGap(st)
	gapStr := ""
	if gap > 0 {
		gapStr = strings.Repeat(" ", gap)
	}
	lineStep := 1 + max(0, st.LineGap)
	right := area.X + area.W
	bottom := area.Y + area.H

	cx := area.X
	cy := area.Y
	usedRows := 0

	for i, p := range pills {
		pw := Measure(p, st)
		if pw == 0 {
			continue
		}
		need := pw
		if cx > area.X {
			need += gap
		}
		if cx > area.X && cx+need > right {
			nextY := cy + lineStep
			if nextY >= bottom {
				remaining := len(pills) - i
				more := fmt.Sprintf(overflowFormat(st), remaining)
				if runewidth.StringWidth(more) <= right-cx {
					s.DrawText(cx, cy, right-cx, more, pal.Muted, st.RowBG, vt.AttrItalic)
				}
				break
			}
			cy = nextY
			cx = area.X
		}
		if cx > area.X && gap > 0 {
			cx = s.DrawText(cx, cy, right-cx, gapStr, pal.Muted, st.RowBG, 0)
		}
		pillStyle := st
		if cx == area.X {
			pillStyle.AllowTruncate = true
		}
		nx := Draw(s, cx, cy, right, p, pillStyle, pal)
		if nx == cx {
			break
		}
		cx = nx
		drawn++
		usedRows = cy - area.Y + 1
	}
	return usedRows, drawn
}

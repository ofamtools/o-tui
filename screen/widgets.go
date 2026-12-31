package screen

import (
	"math"

	"ofam.dev/o-term/vt"
)

// DrawFilterChipHit draws a filter chip and registers its clickable HitZone when zone.Kind != "".
func (s *Screen) DrawFilterChipHit(x, y, maxX int, label string, active bool, pal Palette, zone HitZone) int {
	endX := s.DrawFilterChip(x, y, maxX, label, active, pal)
	if endX > x && zone.Kind != "" {
		zone.Rect = Rect{X: x, Y: y, W: endX - x, H: 1}
		s.AddHit(zone)
	}
	return endX
}

// DrawFilterChipHitZone draws a filter chip and registers a clickable HitZone over its bounds.
func (s *Screen) DrawFilterChipHitZone(x, y, maxX int, label string, active bool, pal Palette, scope, kind, id string, index int) int {
	endX := s.DrawFilterChip(x, y, maxX, label, active, pal)
	if endX > x {
		s.AddHit(HitZone{Rect: Rect{X: x, Y: y, W: endX - x, H: 1}, Scope: scope, Kind: kind, ID: id, Index: index})
	}
	return endX
}

// DrawBadgeHit draws a padded pill badge and registers its clickable HitZone when zone.Kind != "".
func (s *Screen) DrawBadgeHit(x, y, maxX int, label string, fg, bg vt.Color, bold bool, zone HitZone) int {
	endX := s.DrawBadge(x, y, maxX, label, fg, bg, bold)
	if endX > x && zone.Kind != "" {
		zone.Rect = Rect{X: x, Y: y, W: endX - x, H: 1}
		s.AddHit(zone)
	}
	return endX
}

// DrawBadgeHitZone draws a padded pill badge and registers a clickable HitZone over its bounds.
func (s *Screen) DrawBadgeHitZone(x, y, maxX int, label string, fg, bg vt.Color, bold bool, scope, kind, id string, index int) int {
	endX := s.DrawBadge(x, y, maxX, label, fg, bg, bold)
	if endX > x {
		s.AddHit(HitZone{Rect: Rect{X: x, Y: y, W: endX - x, H: 1}, Scope: scope, Kind: kind, ID: id, Index: index})
	}
	return endX
}

// DrawCardBoxHit draws a rounded card box and registers hit when hit.Kind is non-empty.
func (s *Screen) DrawCardBoxHit(r Rect, borderFG, fillBG vt.Color, fill bool, hit HitZone) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	s.DrawBox(r, borderFG, fillBG, fill)
	if hit.Kind != "" {
		hit.Rect = r
		s.AddHit(hit)
	}
}

// DrawCardBoxHitClipped draws a rounded card box clipped to clip and registers a clickable HitZone
// over the visible intersection.
func (s *Screen) DrawCardBoxHitClipped(r, clip Rect, borderFG, fillBG vt.Color, scope, kind, id string, index int) {
	if r.W < 2 || r.H < 2 || clip.W <= 0 || clip.H <= 0 {
		return
	}
	x0, y0 := max(r.X, clip.X), max(r.Y, clip.Y)
	x1, y1 := min(r.X+r.W, clip.X+clip.W), min(r.Y+r.H, clip.Y+clip.H)
	if x0 >= x1 || y0 >= y1 {
		return
	}
	if x0 == r.X && y0 == r.Y && x1 == r.X+r.W && y1 == r.Y+r.H {
		s.DrawBox(r, borderFG, fillBG, true)
	} else {
		s.FillRect(Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}, ' ', borderFG, fillBG, 0)
		left, right, top, bot := r.X, r.X+r.W-1, r.Y, r.Y+r.H-1
		set := func(x, y int, ch rune) {
			if x >= x0 && x < x1 && y >= y0 && y < y1 {
				s.SetCell(x, y, vt.Cell{Rune: ch, FG: borderFG, BG: fillBG, Width: 1})
			}
		}
		if top >= y0 && top < y1 {
			set(left, top, '╭')
			set(right, top, '╮')
			for x := max(left+1, x0); x < min(right, x1); x++ {
				set(x, top, '─')
			}
		}
		if bot >= y0 && bot < y1 {
			set(left, bot, '╰')
			set(right, bot, '╯')
			for x := max(left+1, x0); x < min(right, x1); x++ {
				set(x, bot, '─')
			}
		}
		for y := max(top+1, y0); y < min(bot, y1); y++ {
			set(left, y, '│')
			set(right, y, '│')
		}
	}
	s.AddHit(HitZone{Rect: Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}, Scope: scope, Kind: kind, ID: id, Index: index})
}

// DrawTextHit draws truncated text and registers hit across its rendered bounds when hit.Kind is non-empty.
func (s *Screen) DrawTextHit(x, y, maxW int, text string, fg, bg vt.Color, attrs vt.Attr, hit HitZone) int {
	endX := s.DrawTruncated(x, y, maxW, text, fg, bg, attrs)
	if endX > x && hit.Kind != "" {
		hit.Rect = Rect{X: x, Y: y, W: endX - x, H: 1}
		s.AddHit(hit)
	}
	return endX
}

// DrawProgressBar renders a horizontal visual bar of width cells.
// When pct < 0, it draws a muted dashed unavailable track.
func (s *Screen) DrawProgressBar(x, y, width int, pct float64, fillFG, trackFG, bg vt.Color) {
	if width <= 0 {
		return
	}
	if pct < 0 || math.IsNaN(pct) || math.IsInf(pct, 0) {
		for i := 0; i < width; i++ {
			ch := '─'
			if i%2 == 1 {
				ch = ' '
			}
			s.SetCell(x+i, y, vt.Cell{Rune: ch, FG: trackFG, BG: bg, Width: 1})
		}
		return
	}
	clamped := math.Max(0, math.Min(100, pct))
	filled := int(math.Round(clamped / 100.0 * float64(width)))
	if clamped > 0 && filled == 0 {
		filled = 1
	}
	for i := 0; i < width; i++ {
		if i < filled {
			s.SetCell(x+i, y, vt.Cell{Rune: '━', FG: fillFG, BG: bg, Width: 1, Attrs: vt.AttrBold})
		} else {
			s.SetCell(x+i, y, vt.Cell{Rune: '─', FG: trackFG, BG: bg, Width: 1})
		}
	}
}

// DrawSlantedBar renders a horizontal slanted-cell progress bar (▰/▱) for share in [0, 100].
func (s *Screen) DrawSlantedBar(x, y, width, share int, fillFG, trackFG, bg vt.Color) {
	if width <= 0 {
		return
	}
	filled := min(max(share, 0), 100) * width / 100
	if share > 0 && filled == 0 {
		filled = 1
	}
	if share >= 100 {
		filled = width
	}
	for i := range width {
		cell := vt.Cell{Rune: '▱', FG: trackFG, BG: bg, Width: 1}
		if i < filled {
			cell.Rune, cell.FG = '▰', fillFG
		}
		s.SetCell(x+i, y, cell)
	}
}

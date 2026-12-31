package grid

import (
	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/screen"
)

// Gutter is the cell prefix before the first column: 1 focus-bar cell plus the star gutter.
const Gutter = 1 + screen.StarGutterWidth

// Look configures the geometry, visible columns, focus target, and scope for painting a grid.
type Look struct {
	X, W    int // full row bounds including Gutter
	View    View
	Row     int // focused row index
	Col     int // focused column index
	Scope   string
	Focused bool // true when keyboard input targets this grid
}

// Head describes one rendered column header cell.
type Head struct {
	Text string
	FG   vt.Color
}

// Header paints the column header row at y on scr using pal.
func (l Look) Header(scr *screen.Screen, pal screen.Palette, y int, head func(col int) Head) {
	if scr == nil || l.W <= 0 {
		return
	}
	scr.FillRect(screen.Rect{X: l.X, Y: y, W: l.W, H: 1}, ' ', pal.Muted, pal.Surface, 0)
	x := l.X + Gutter
	for i, col := range l.View.Cols {
		w := max(1, l.View.Widths[i]-1)
		h := head(col)
		fg, bg, attr := h.FG, pal.Surface, vt.AttrBold
		if l.Focused && col == l.Col && l.Scope != Row {
			fg, bg = pal.Bg, pal.Focus
			if l.Scope == Cell {
				fg, bg, attr = pal.Focus, pal.FocusBg, attr|vt.AttrUnderline
			}
			scr.FillRect(screen.Rect{X: x, Y: y, W: w, H: 1}, ' ', fg, bg, attr)
		}
		scr.DrawTruncated(x, y, w, h.Text, fg, bg, attr)
		x += l.View.Widths[i]
	}
}

// Value describes the content and optional tree/outline prefix markers of one grid cell.
type Value struct {
	Text         string
	FG           vt.Color
	Attrs        vt.Attr
	Column       string // column identifier recorded on cell hit zones
	Before, Mark string
	MarkFG       vt.Color
}

// Line identifies one row passed to Look.Line.
type Line struct {
	Index   int
	ID      string
	Starred bool
}

// Line paints one grid row at y on scr using pal and registers row and cell hit zones.
func (l Look) Line(scr *screen.Screen, pal screen.Palette, y int, row Line, value func(col int) Value) {
	if scr == nil || l.W <= 0 {
		return
	}
	here := row.Index == l.Row
	bg := pal.Bg
	switch {
	case here && l.Focused && l.Scope == Row:
		bg = pal.FocusBg
	case here:
		bg = pal.SurfaceHi
	case row.Index%2 == 1:
		bg = pal.Surface
	}
	all := screen.Rect{X: l.X, Y: y, W: l.W, H: 1}
	scr.FillRect(all, ' ', pal.Text, bg, 0)
	if here && l.Focused {
		scr.SetCell(l.X, y, vt.Cell{Rune: '▌', FG: pal.Focus, BG: bg, Width: 1})
	}
	scr.DrawStarGutter(l.X+1, y, row.Starred, bg, pal)
	scr.AddHit(screen.HitZone{Rect: all, Scope: "page", Kind: "row", ID: row.ID, Index: row.Index, Sub: -1})
	x := l.X + Gutter
	for i, col := range l.View.Cols {
		at := screen.Rect{X: x, Y: y, W: max(1, l.View.Widths[i]-1), H: 1}
		v := value(col)
		l.cell(scr, pal, at, bg, v, here, col)
		scr.AddHit(screen.HitZone{Rect: at, Scope: "page", Kind: "cell", ID: v.Column, Index: row.Index, Sub: col})
		x += l.View.Widths[i]
	}
}

func (l Look) cell(scr *screen.Screen, pal screen.Palette, at screen.Rect, rowBG vt.Color, v Value, here bool, col int) {
	bg := rowBG
	inCol := l.Focused && col == l.Col
	focused := inCol && here && l.Scope != Row
	if focused || inCol && l.Scope == Column {
		bg = pal.FocusBg
		scr.FillRect(at, ' ', pal.Text, bg, 0)
	}
	if focused {
		if at.X > l.X+Gutter {
			scr.SetCell(at.X-1, at.Y, vt.Cell{Rune: '▏', FG: pal.Focus, BG: rowBG, Width: 1})
		}
		v.Attrs |= vt.AttrBold | vt.AttrUnderline
		if v.Text == "" {
			v.Text, v.FG = "—", pal.Focus
		}
	}
	x, end := at.X, at.X+at.W
	if v.Before != "" {
		x = scr.DrawTruncated(x, at.Y, end-x, v.Before, pal.Muted, bg, 0)
	}
	if v.Mark != "" && end-x > 2 {
		x = scr.DrawText(x, at.Y, 2, v.Mark, v.MarkFG, bg, vt.AttrBold)
	}
	if end > x {
		scr.DrawTruncated(x, at.Y, end-x, v.Text, v.FG, bg, v.Attrs)
	}
}

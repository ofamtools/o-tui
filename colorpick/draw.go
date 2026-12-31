package colorpick

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/mattn/go-runewidth"
	"ofam.dev/o-edit/textedit"
	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/host"
	"ofam.dev/o-tui/presenter"
	"ofam.dev/o-tui/screen"
	"ofam.dev/o-tui/value"
)

//go:embed view.json
var viewRecord []byte

// frameState is an immutable per-frame layout snapshot so Draw never mutates Picker.
type frameState struct {
	title, current, hexErr string
	hexMode, editing       bool
	hexInput               bool
	totalSwatches          int
	cursor, topRow, cols   int
	lastW, lastH           int
	buf, hexBuf            *textedit.Buffer
	items                  []Swatch
	gridRows, totalRows    int
	drawFilterBar          DrawFilterBarFunc
	valid                  bool
}

type sight struct {
	frame frameState
}

func (s *sight) set(f frameState)     { s.frame = f }
func (s *sight) snapshot() frameState { return s.frame }

func (p *Picker) initHost() *Picker {
	p.see = &sight{}
	p.host = host.New(host.Spec{
		View:     viewRecord,
		Arrange:  presenter.NewList,
		Scope:    "modal",
		Read:     p.read,
		Do:       func(host.Intent, host.Snapshot) ([]host.Effect, bool) { return nil, false },
		Painters: map[string]host.Painter{"scrollBadge": p.drawScrollBadge, "bar": p.drawBar, "grid": p.drawGrid, "preview": p.drawPreview},
	})
	return p
}

// Draw paints the color picker into area on scr using pal without mutating Picker state.
func (p *Picker) Draw(scr *screen.Screen, area screen.Rect, pal screen.Palette, opts DrawOptions) {
	if scr == nil || area.W < 6 || area.H < 6 {
		return
	}
	fn := opts.Filter
	if fn == nil {
		fn = p.filter
	}
	items := p.filtered(fn)
	cur, top, cols := settleGrid(p.cursor, p.topRow, p.cols, area.W, area.H, len(items), p.hexMode)
	bodyH, previewH := max(1, area.H-6), 0
	if bodyH >= 7 {
		previewH = 4
	}
	p.see.set(frameState{
		title:         p.title,
		current:       p.current,
		hexErr:        p.hexErr,
		hexMode:       p.hexMode,
		editing:       p.editing,
		hexInput:      p.hexInput,
		totalSwatches: len(p.swatches),
		cursor:        cur,
		topRow:        top,
		cols:          cols,
		lastW:         area.W,
		lastH:         area.H,
		buf:           p.buf,
		hexBuf:        p.hexBuf,
		items:         items,
		gridRows:      max(1, bodyH-previewH),
		totalRows:     (len(items) + cols - 1) / cols,
		drawFilterBar: opts.DrawFilterBar,
		valid:         true,
	})
	p.host.Draw(host.Canvas{Screen: scr, Area: area, Palette: pal, Live: opts.Live}, nil)
}

func (p *Picker) read(host.Snapshot) host.Reading {
	v := p.see.snapshot()
	if !v.valid {
		return host.Reading{}
	}
	iw, showPreview, previewH := max(8, v.lastW-4), v.lastH-6 >= 7, 0
	if showPreview {
		previewH = 4
	}
	modeLbl := "SEMANTIC"
	if v.hexMode {
		modeLbl = "HEX #RRGGBB"
	}
	title := runewidth.Truncate(fmt.Sprintf("Color Picker · %s  (%d / %d)", v.title, len(v.items), v.totalSwatches), max(4, iw-len(modeLbl)-14), "…")
	emptyMsg := "No matching colors. Press / to change the filter."
	if v.hexMode {
		emptyMsg = "No matching colors. Press / to change the filter or # for custom #RRGGBB."
	}
	foot, hasHexErr := "h/j/k/l move · / filter · enter pick · esc cancel", false
	if v.hexMode {
		foot = "h/j/k/l move · / filter · # custom hex · enter pick · esc cancel"
	}
	if v.hexInput {
		foot = "HEX INPUT · type #RRGGBB · enter apply · esc back to swatches"
		if v.hexErr != "" {
			foot, hasHexErr = v.hexErr, true
		}
	} else if v.editing {
		foot = "FILTER · type name or hex · enter/esc normal, then enter pick"
	}
	return host.Reading{Values: func() []value.Field {
		return []value.Field{
			host.Text("title", title),
			host.Text("modeBadge", " "+modeLbl+" "),
			host.Flag("empty", len(v.items) == 0),
			host.Text("emptyMsg", emptyMsg),
			host.Flag("showPreview", showPreview),
			{Name: "previewH", Value: value.IntOf(previewH)},
			host.Text("foot", foot),
			host.Flag("hasHexErr", hasHexErr),
		}
	}}
}

func (p *Picker) drawScrollBadge(at host.Place) {
	v := p.see.snapshot()
	if v.valid {
		at.Canvas.Screen.DrawScrollBadge(at.Rect.X+at.Rect.W, at.Rect.Y, v.topRow, min(v.gridRows, max(0, v.totalRows-v.topRow)), v.totalRows, at.Canvas.Palette, at.Canvas.Palette.Surface)
	}
}

func (p *Picker) drawBar(at host.Place) {
	v := p.see.snapshot()
	if !v.valid || at.Rect.W < 1 {
		return
	}
	sc, pal, x, y, iw := at.Canvas.Screen, at.Canvas.Palette, at.Rect.X, at.Rect.Y, at.Rect.W
	if v.hexInput {
		sc.FillRect(screen.Rect{X: x, Y: y, W: iw, H: 1}, ' ', pal.Text, pal.Bg, 0)
		tx := sc.DrawBadge(x, y, x+iw, "HEX #", pal.Bg, pal.Amber, true) + 1
		raw := v.hexBuf.String()
		vis, cur := screen.WindowLine(raw, v.hexBuf.Cursor(), max(8, iw-(tx-x)-14))
		sc.DrawTruncated(tx, y, max(4, iw-(tx-x)-12), "> "+vis, pal.Amber, pal.Bg, vt.AttrBold)
		sc.SetCursor(tx+2+cur, y, true)
		if norm, ok := NormalizeHex(raw); ok && iw >= 24 {
			col, px := screen.Hex(norm), x+iw-12
			for i := range 4 {
				sc.SetCell(px+i, y, vt.Cell{Rune: '█', FG: col, BG: pal.Bg, Width: 1})
			}
			sc.DrawTruncated(px+5, y, 7, norm, pal.Text, pal.Bg, vt.AttrBold)
		}
		return
	}
	if v.drawFilterBar != nil {
		v.drawFilterBar(sc, x, y, iw, v.editing, v.buf, len(v.items), v.totalSwatches, pal)
		return
	}
	drawDefaultFilterBar(sc, x, y, iw, v.editing, v.buf, len(v.items), v.totalSwatches, pal)
}

func (p *Picker) drawGrid(at host.Place) {
	v := p.see.snapshot()
	if !v.valid || len(v.items) == 0 || at.Rect.W < 1 || at.Rect.H < 1 {
		return
	}
	sc, pal, r, cols := at.Canvas.Screen, at.Canvas.Palette, at.Rect, max(1, v.cols)
	cellW := max(10, r.W/cols)
	for row := 0; row < r.H && (v.topRow+row)*cols < len(v.items); row++ {
		for col := 0; col < cols; col++ {
			idx := (v.topRow+row)*cols + col
			if idx >= len(v.items) {
				break
			}
			cx, cy, cw, sw, focused := r.X+col*cellW, r.Y+row, cellW-1, v.items[idx], idx == v.cursor
			bg, attr := pal.Surface, vt.Attr(0)
			if focused {
				bg, attr = pal.FocusBg, vt.AttrBold
				sc.FillRect(screen.Rect{X: cx, Y: cy, W: cw, H: 1}, ' ', pal.Text, bg, 0)
				sc.SetCell(cx, cy, vt.Cell{Rune: '▌', FG: pal.Focus, BG: bg, Width: 1})
			}
			colRGB := SwatchColor(sw, v.hexMode, pal)
			sc.SetCell(cx+2, cy, vt.Cell{Rune: '█', FG: colRGB, BG: bg, Width: 1})
			sc.SetCell(cx+3, cy, vt.Cell{Rune: '█', FG: colRGB, BG: bg, Width: 1})
			label, val := sw.Name, sw.Name
			if v.hexMode {
				val = sw.Hex
			}
			if (v.hexMode && strings.EqualFold(sw.Hex, v.current)) || strings.EqualFold(sw.Name, v.current) {
				label += " ●"
			}
			if v.hexMode && cw >= 20 {
				sc.DrawTruncated(cx+5, cy, cw-13, label, pal.Text, bg, attr)
				sc.DrawTruncated(cx+cw-7, cy, 7, sw.Hex, pal.Muted, bg, 0)
			} else {
				sc.DrawTruncated(cx+5, cy, max(4, cw-5), label, pal.Text, bg, attr)
			}
			sc.AddHit(screen.HitZone{Rect: screen.Rect{X: cx, Y: cy, W: cw, H: 1}, Scope: "modal", Kind: "swatch", ID: val, Index: idx})
		}
	}
}

func (p *Picker) drawPreview(at host.Place) {
	v := p.see.snapshot()
	if !v.valid || (len(v.items) == 0 && !v.hexInput) || at.Rect.H < 2 || at.Rect.W < 8 {
		return
	}
	sc, pal, x, y, iw := at.Canvas.Screen, at.Canvas.Palette, at.Rect.X, at.Rect.Y, at.Rect.W
	var sw Swatch
	if v.hexInput {
		if norm, ok := NormalizeHex(v.hexBuf.String()); ok {
			sw = Swatch{Name: "custom", Hex: norm, Group: "Custom"}
		} else {
			sc.DrawTruncated(x, y, iw, "Type a 3- or 6-digit hex color such as #38BDF8 or #F59E0B", pal.Muted, pal.Surface, vt.AttrItalic)
			return
		}
	} else {
		sw = v.items[max(0, min(v.cursor, len(v.items)-1))]
	}
	col := SwatchColor(sw, v.hexMode, pal)
	for dy := range 2 {
		for dx := range 6 {
			sc.SetCell(x+dx, y+dy, vt.Cell{Rune: '█', FG: col, BG: pal.Surface, Width: 1})
		}
	}
	infoX, val := x+8, sw.Name
	if v.hexMode {
		val = sw.Hex
	}
	sc.DrawTruncated(infoX, y, max(4, iw-8), fmt.Sprintf("%s  ·  %s  (%s)", sw.Name, sw.Hex, sw.Group), pal.Text, pal.Surface, vt.AttrBold)
	cx := sc.DrawBadge(infoX, y+1, x+iw, val, ContrastFG(col, pal), col, true) + 2
	cx = sc.DrawTruncated(cx, y+1, max(0, x+iw-cx), "◈ Sample Title", col, pal.Surface, vt.AttrBold) + 2
	if v.current != "" && !strings.EqualFold(v.current, val) {
		sc.DrawTruncated(cx, y+1, max(0, x+iw-cx), "was "+v.current, pal.Muted, pal.Surface, 0)
	}
}

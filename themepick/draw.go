package themepick

import (
	"cmp"
	_ "embed"
	"fmt"
	"strconv"
	"strings"

	"ofam.dev/o-edit/textedit"
	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/host"
	"ofam.dev/o-tui/presenter"
	"ofam.dev/o-tui/screen"
	"ofam.dev/o-tui/value"
)

//go:embed view.json
var viewRecord []byte

type tokenRow struct {
	label, prop, hex string
	col              vt.Color
	dflt             bool
}

// frameState is an immutable per-frame layout snapshot so Draw never mutates Picker.
type frameState struct {
	title, current string
	insert         bool
	totalEntries   int
	cur, top       int
	buf            *textedit.Buffer
	items          []entry
	area           screen.Rect
	drawFilterBar  DrawFilterBarFunc
	sample         PreviewSample
	valid          bool
}

type sight struct {
	frame   frameState
	visible []entry
}

func (s *sight) set(f frameState)     { s.frame = f }
func (s *sight) setVisible(v []entry) { s.visible = v }
func (s *sight) snapshot() frameState { return s.frame }
func (s *sight) visibleAt(i int) (entry, bool) {
	if i < 0 || i >= len(s.visible) {
		return entry{}, false
	}
	return s.visible[i], true
}

func (p *Picker) initHost() *Picker {
	p.see = &sight{}
	p.host = host.New(host.Spec{
		View:     viewRecord,
		Arrange:  presenter.NewList,
		Scope:    "modal",
		Read:     p.read,
		Do:       func(host.Intent, host.Snapshot) ([]host.Effect, bool) { return nil, false },
		Painters: map[string]host.Painter{"filter": p.drawFilter, "dots": p.drawDots, "preview": p.drawPreview},
	})
	return p
}

// Draw paints the theme picker into area on scr using pal without mutating Picker state.
func (p *Picker) Draw(scr *screen.Screen, area screen.Rect, pal screen.Palette, opts DrawOptions) {
	if scr == nil || area.W < 6 || area.H < 6 {
		return
	}
	fn := opts.Filter
	if fn == nil {
		fn = p.filter
	}
	items := p.filtered(fn)
	rows := p.rows // copy by value so Draw never mutates Picker
	if area.H > 0 {
		rows.Settle(len(items), visibleRowsFor(area.W, area.H, len(items)))
	} else {
		rows.Select(rows.At(len(items)), len(items))
	}
	p.see.set(frameState{
		title:         p.title,
		current:       p.current,
		insert:        p.insert,
		totalEntries:  len(p.entries),
		cur:           rows.At(len(items)),
		top:           rows.Top(),
		buf:           p.buf,
		items:         items,
		area:          area,
		drawFilterBar: opts.DrawFilterBar,
		sample:        opts.Sample.withDefaults(),
		valid:         true,
	})
	p.host.Draw(host.Canvas{Screen: scr, Area: area, Palette: pal, Live: opts.Live}, nil)
}

func (p *Picker) read(host.Snapshot) host.Reading {
	v := p.see.snapshot()
	if !v.valid {
		return host.Reading{}
	}
	box := v.area
	iw, bodyH := max(8, box.W-4), max(1, box.H-bodyChrome)
	twoPane := iw >= twoPaneWidth
	listH := listHeight(box.W, bodyH, len(v.items))
	listW := iw
	if twoPane {
		listW = max(22, min(34, iw*38/100))
	}
	maxRows, cur, start := max(1, listH-1), v.cur, v.top
	var vis []entry
	var lines []host.Line
	for i := start; i < len(v.items) && i < start+maxRows; i++ {
		e := v.items[i]
		vis = append(vis, e)
		label := e.theme.Title
		if e.theme.ID == v.current && !e.empty {
			label += " ★"
		}
		sel, empty, hasDots := i == cur, e.empty, !e.empty && listW >= 18
		lines = append(lines, host.Line{Key: strconv.Itoa(i), Values: func() []value.Field {
			return []value.Field{
				host.Text("label", label),
				host.Flag("sel", sel),
				host.Flag("empty", empty),
				host.Flag("hasDots", hasDots),
			}
		}})
	}
	p.see.setVisible(vis)

	foot := "j/k preview theme · / filter · enter apply · esc cancel"
	if v.insert {
		foot = "FILTER · type theme name · enter/esc normal, then enter apply"
	}
	title := fmt.Sprintf("◐ %s  (%d / %d)", v.title, len(v.items), v.totalEntries)
	return host.Reading{Lines: lines, Values: func() []value.Field {
		return []value.Field{
			host.Text("title", title),
			host.Flag("twoPane", twoPane),
			{Name: "listH", Value: value.IntOf(listH)},
			host.Flag("showPreview", bodyH-listH >= 4),
			host.Text("foot", foot),
		}
	}}
}

func (p *Picker) drawFilter(at host.Place) {
	v := p.see.snapshot()
	if !v.valid || at.Rect.W < 1 {
		return
	}
	if v.drawFilterBar != nil {
		v.drawFilterBar(at.Canvas.Screen, at.Rect.X, at.Rect.Y, at.Rect.W, v.insert, v.buf, len(v.items), v.totalEntries, at.Canvas.Palette)
		return
	}
	drawDefaultFilterBar(at.Canvas.Screen, at.Rect.X, at.Rect.Y, at.Rect.W, v.insert, v.buf, len(v.items), v.totalEntries, at.Canvas.Palette)
}

func (p *Picker) drawDots(at host.Place) {
	e, ok := p.see.visibleAt(at.Line)
	if !ok || e.empty || at.Rect.W < 4 {
		return
	}
	prev := e.theme.ResolvedPalette()
	for j, col := range []vt.Color{prev.Bg, prev.Surface, prev.Accent, prev.Text} {
		at.Canvas.Screen.SetCell(at.Rect.X+j, at.Rect.Y, vt.Cell{Rune: '█', FG: col, BG: at.Back, Width: 1})
	}
}

func (p *Picker) drawPreview(at host.Place) {
	v := p.see.snapshot()
	if !v.valid || len(v.items) == 0 || at.Rect.H < 2 || at.Rect.W < 10 {
		return
	}
	sc, pal, area := at.Canvas.Screen, at.Canvas.Palette, at.Rect
	e := v.items[max(0, min(v.cur, len(v.items)-1))]
	if e.empty {
		sc.DrawTruncated(area.X, area.Y, area.W, "No Theme Override", pal.Text, pal.Surface, vt.AttrBold)
		sc.DrawTruncated(area.X, area.Y+2, area.W, "Clears this theme reference so it inherits the active global theme.", pal.Muted, pal.Surface, vt.AttrItalic)
		return
	}
	prev, y := e.theme.ResolvedPalette(), area.Y
	cx := sc.DrawTruncated(area.X, y, max(4, area.W-12), e.theme.Title, pal.Text, pal.Surface, vt.AttrBold)
	if e.theme.ID == v.current {
		sc.DrawBadge(cx+2, y, area.X+area.W, "ACTIVE", pal.Bg, pal.Emerald, true)
	}
	y += 2

	tokens, cols := themeTokens(e.theme, prev), 1
	if area.W >= 46 {
		cols = 2
	}
	tokenRows := (len(tokens) + cols - 1) / cols
	maxTokenRows := max(1, min(tokenRows, area.H-2))
	if area.H >= 13 {
		maxTokenRows = min(tokenRows, max(5, area.H-8))
	}
	colW := area.W / cols
	for i, tok := range tokens {
		r, col := i%max(1, maxTokenRows), i/max(1, maxTokenRows)
		if col >= cols || y+r >= area.Y+area.H {
			continue
		}
		tx, tw := area.X+col*colW, colW-1
		sc.SetCell(tx, y+r, vt.Cell{Rune: '█', FG: tok.col, BG: pal.Surface, Width: 1})
		sc.SetCell(tx+1, y+r, vt.Cell{Rune: '█', FG: tok.col, BG: pal.Surface, Width: 1})
		label := fmt.Sprintf(" %-9s %s", tok.label, tok.hex)
		if tok.dflt && tw >= 22 {
			label += " ·"
		}
		sc.DrawTruncated(tx+2, y+r, max(2, tw-2), label, pal.TextDim, pal.Surface, 0)
	}
	if cardY, cardH := y+maxTokenRows+1, area.Y+area.H-(y+maxTokenRows+1); cardH >= 5 && area.W >= 18 {
		drawLiveCard(sc, screen.Rect{X: area.X, Y: cardY, W: area.W, H: min(cardH, 9)}, e.theme.Title, prev, v.sample)
	}
}

func drawLiveCard(sc *screen.Screen, r screen.Rect, name string, prev screen.Palette, sample PreviewSample) {
	sc.DrawBox(r, prev.Border, prev.Bg, true)
	ix, iw, y := r.X+2, max(4, r.W-4), r.Y+1
	if y >= r.Y+r.H-1 {
		return
	}
	sc.FillRect(screen.Rect{X: r.X + 1, Y: y, W: max(0, r.W-2), H: 1}, ' ', prev.Text, prev.Surface, 0)
	hx := sc.DrawTruncated(ix, y, max(4, iw-14), "◈ "+name, prev.Accent, prev.Surface, vt.AttrBold) + 2
	hx = sc.DrawTruncated(hx, y, max(0, r.X+r.W-2-hx), sample.Tab1, prev.Text, prev.Surface, vt.AttrBold) + 2
	sc.DrawTruncated(hx, y, max(0, r.X+r.W-2-hx), sample.Tab2, prev.Muted, prev.Surface, 0)
	if y++; y < r.Y+r.H-1 {
		sc.DrawTruncated(ix, y, iw, sample.Item1, prev.Text, prev.Bg, 0)
		y++
	}
	if y < r.Y+r.H-1 {
		sc.FillRect(screen.Rect{X: r.X + 1, Y: y, W: max(0, r.W-2), H: 1}, ' ', prev.Text, prev.FocusBg, 0)
		sc.SetCell(r.X+1, y, vt.Cell{Rune: '▌', FG: prev.Focus, BG: prev.FocusBg, Width: 1})
		sc.DrawTruncated(ix, y, iw, sample.Item2, prev.Text, prev.FocusBg, vt.AttrBold)
		y++
	}
	if y < r.Y+r.H-1 {
		sc.FillRect(screen.Rect{X: r.X + 1, Y: y, W: max(0, r.W-2), H: 1}, ' ', prev.Muted, prev.Surface, 0)
		sx := sc.DrawTruncated(ix, y, max(4, iw/2), sample.AccentLabel, prev.Accent, prev.Surface, vt.AttrBold) + 2
		sx = sc.DrawTruncated(sx, y, max(0, r.X+r.W-2-sx), sample.IncomingLabel, prev.Incoming, prev.Surface, 0) + 2
		sc.DrawTruncated(sx, y, max(0, r.X+r.W-2-sx), sample.WarnLabel, prev.NoProject, prev.Surface, 0)
		y++
	}
	if y < r.Y+r.H-1 {
		sc.DrawTruncated(ix, y, iw, sample.Footer, prev.Muted, prev.Bg, vt.AttrItalic)
	}
}

func themeTokens(th Theme, prev screen.Palette) []tokenRow {
	defs := []struct {
		label, prop string
		col         vt.Color
	}{
		{"Bg", "bg", prev.Bg}, {"Surface", "surface", prev.Surface}, {"Accent", "accent", prev.Accent},
		{"Focus", "focus", prev.Focus}, {"FocusBg", "focusBg", prev.FocusBg}, {"Text", "text", prev.Text},
		{"Muted", "muted", prev.Muted}, {"Incoming", "incoming", prev.Incoming}, {"NoProject", "noProject", prev.NoProject},
	}
	out := make([]tokenRow, len(defs))
	for i, d := range defs {
		raw := th.Token(d.prop)
		out[i] = tokenRow{label: d.label, prop: d.prop, hex: cmp.Or(strings.ToUpper(raw), formatHex(d.col)), col: d.col, dflt: raw == ""}
	}
	return out
}

func formatHex(c vt.Color) string {
	if !c.IsRGB() {
		return "—"
	}
	r, g, b := c.Components()
	return fmt.Sprintf("#%02X%02X%02X", r, g, b)
}

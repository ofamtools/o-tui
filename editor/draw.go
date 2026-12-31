package editor

import (
	"fmt"
	"strings"

	"ofam.dev/o-edit/modal"
	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/screen"
)

// chrome is the lines around the editor body: the header above, and status + hints below.
const chrome = 4

// Draw paints the editor (header, active lens body, and footer) into area on scr using pal.
func (e *Editor) Draw(scr *screen.Screen, area screen.Rect, pal screen.Palette, live bool) {
	if scr == nil || area.W <= 0 || area.H <= 0 {
		return
	}
	scr.FillRect(area, ' ', pal.Text, pal.Bg, 0)
	f := e.cur
	if f == nil {
		e.drawEmpty(scr, area, pal)
		return
	}
	if area.W < 20 || area.H <= chrome {
		return
	}
	e.drawHead(scr, area, pal)
	body := screen.Rect{X: area.X, Y: area.Y + 2, W: area.W, H: area.H - chrome}
	f.lens().draw(scr, pal, live, body, e.search.Text())
	e.drawFoot(scr, area, pal)
}

func (e *Editor) drawEmpty(scr *screen.Screen, r screen.Rect, pal screen.Palette) {
	lines := e.emptyLines
	if len(lines) == 0 {
		lines = []string{"No file is open."}
	}
	for i, line := range lines {
		if r.Y+1+i*2 >= r.Y+r.H {
			break
		}
		scr.DrawTruncated(r.X+2, r.Y+1+i*2, max(0, r.W-4), line, pal.Muted, pal.Bg, 0)
	}
}

func (e *Editor) drawHead(scr *screen.Screen, r screen.Rect, pal screen.Palette) {
	f := e.cur
	mode, color := "NORMAL", pal.Cyan
	switch {
	case !f.inText():
		mode, color = strings.ToUpper(string(f.lens().view())), pal.Violet
	case f.editor().Mode() == modal.Insert:
		mode, color = "INSERT", pal.Emerald
	case f.editor().Selecting():
		mode, color = strings.ToUpper(string(f.editor().Mode())), pal.Amber
	}
	end := r.X + r.W
	x := scr.DrawBadge(r.X+1, r.Y, end, mode, pal.Bg, color, true) + 1
	x = scr.DrawTruncated(x, r.Y, end-x, f.name(), pal.Text, pal.Bg, vt.AttrBold) + 1
	switch {
	case f.dirty():
		x = scr.DrawText(x, r.Y, end-x, "● not saved", pal.Orange, pal.Bg, vt.AttrBold) + 1
	case f.onDisk() == "":
		x = scr.DrawText(x, r.Y, end-x, "new", pal.Lime, pal.Bg, 0) + 1
	}
	if n := len(e.Dirty()); n > 1 || n == 1 && !f.dirty() {
		x = scr.DrawText(x, r.Y, end-x, map[bool]string{true: "1 other file", false: fmt.Sprintf("%d files", n)}[n == 1]+" not saved (alt+n)", pal.Orange, pal.Bg, 0) + 1
	}
	var views []string
	for _, v := range f.views() {
		name := string(v)
		if v == f.lens().view() {
			name = "[" + name + "]"
		}
		views = append(views, name)
	}
	right := strings.Join(views, " ") + " "
	if at := end - len(right); at > x {
		scr.DrawText(at, r.Y, len(right), right, pal.Muted, pal.Bg, 0)
		end = at
	}
	scr.DrawTruncated(x, r.Y, end-x-1, f.folder(), pal.Muted, pal.Bg, 0)
}

func (e *Editor) drawFoot(scr *screen.Screen, r screen.Rect, pal screen.Palette) {
	f := e.cur
	y := r.Y + r.H - 2
	scr.FillRect(screen.Rect{X: r.X, Y: y, W: r.W, H: 1}, ' ', pal.Text, pal.Surface, 0)
	scr.DrawTruncated(r.X+1, y, r.W-2, f.lens().where(), pal.Text, pal.Surface, 0)
	scr.DrawTruncated(r.X+1, y+1, r.W-2, f.lens().hint(), pal.Muted, pal.Bg, 0)
}

package input

import (
	"fmt"

	"ofam.dev/o-edit/textedit"
	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/composer"
	"ofam.dev/o-tui/screen"
)

// Draw paints the input dialog inside box on s using pal and opts.
func (d *Dialog) Draw(s *screen.Screen, box screen.Rect, pal screen.Palette, opts Options) {
	if s == nil || box.W < 6 || box.H < 6 {
		return
	}
	s.DrawBox(box, pal.Focus, pal.Surface, true)
	x, w := box.X+2, box.W-4
	footer := box.Y + box.H - 2

	y := d.drawContext(s, box, pal, x, box.Y+1, w)
	s.DrawHLine(x, y, w, pal.Border, pal.Surface)
	d.drawEditor(s, pal, x, y+1, w, footer, opts)

	foot := "j/k scroll info · h/l/w/b/0/$ Vim motions · i/a insert · enter confirm · esc close"
	if d.insert {
		foot = "enter confirm · shift+enter newline · esc normal · Readline (ctrl+a/e/w/u/k/y)"
	}
	s.DrawTruncated(x, footer, w, foot, pal.Muted, pal.Surface, 0)
}

func (d *Dialog) drawContext(s *screen.Screen, box screen.Rect, pal screen.Palette, x, y, w int) int {
	lines := d.context(w)
	rows := contextRows(len(lines), box.H)
	end := min(len(lines), d.top+rows)
	badgeY := y
	for _, l := range lines[min(d.top, end):end] {
		switch l.part {
		case partTitle:
			s.DrawText(x, y, w, l.text, pal.Accent, pal.Surface, vt.AttrBold)
		case partBody:
			s.DrawText(x, y, w, l.text, pal.Text, pal.Surface, 0)
		case partHint:
			s.DrawText(x, y, w, l.text, pal.Muted, pal.Surface, vt.AttrItalic)
		}
		y++
	}
	if len(lines) > rows {
		badge := fmt.Sprintf("info %d-%d/%d", d.top+1, end, len(lines))
		s.DrawText(x+max(0, w-len(badge)), badgeY, len(badge), badge, pal.Amber, pal.Surface, vt.AttrBold)
	}
	return y
}

func (d *Dialog) drawEditor(s *screen.Screen, pal screen.Palette, x, y, w, footer int, opts Options) {
	text := d.text.String()
	width := max(w-2, 12)
	d.text.SetWrapWidth(width)
	d.text.SetWrapMode(textedit.WrapInput)
	d.text.SetVisualLines(opts.VisualLines)
	lines, row, col := composer.WrapRichInput(text, d.text.Cursor(), width, opts.Pills)

	mode, fg, bg := "NORMAL", pal.Cyan, pal.SurfaceHi
	if d.insert {
		mode, fg, bg = "INSERT", pal.Bg, pal.Emerald
	}
	next := s.DrawBadge(x, y, x+w, mode, fg, bg, true) + 1
	s.DrawTruncated(next, y, max(x+w-next, 0), fmt.Sprintf("%d chars · %d lines", len([]rune(text)), len(lines)), pal.Muted, pal.Surface, 0)
	y++

	maxH := max(1, footer-y)
	expanded := d.editorExpanded(opts)
	h := d.EditorHeight(w, maxH, opts)
	s.FillRect(screen.Rect{X: x, Y: y, W: w, H: h}, ' ', pal.Text, pal.Bg, 0)
	if text == "" {
		placeholder := d.prompt.Placeholder
		if placeholder == "" {
			placeholder = "type your response… (shift+enter newline)"
		}
		s.DrawTruncated(x+1, y, width, placeholder, pal.Muted, pal.Bg, vt.AttrItalic)
		if d.insert {
			s.SetCursor(x+1, y, true)
		}
		return
	}
	if !expanded {
		composer.DrawCompactRichLine(s, x+1, y, width, text, pal.Text, pal.Muted, pal.Bg, 0, pal, opts.Pills)
		return
	}
	top := max(0, row-h+1)
	for i, l := range lines[top:min(len(lines), top+h)] {
		composer.DrawRichLine(s, x+1, y+i, width, l, pal.Text, pal.Bg, 0, pal)
	}
	if d.insert {
		s.SetCursor(x+1+min(col, width-1), y+row-top, true)
	}
	if len(lines) > h {
		badge := fmt.Sprintf("L%d-%d/%d", top+1, min(len(lines), top+h), len(lines))
		s.DrawText(x+max(0, w-len(badge)), y-1, len(badge), badge, pal.Cyan, pal.Surface, 0)
	}
}

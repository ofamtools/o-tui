package editor

import (
	"fmt"
	"slices"
	"strings"

	"github.com/mattn/go-runewidth"
	"ofam.dev/o-edit/modal"
	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/screen"
	"ofam.dev/o-tui/searchbox"
)

const tabWidth = 4

type glyph struct {
	r           rune
	row, x, wid int
}

func layoutLine(line string, w int) []glyph {
	out := make([]glyph, 0, len(line)+1)
	row, x := 0, 0
	for _, r := range line + " " {
		wid := runewidth.RuneWidth(r)
		switch {
		case r == '\t':
			wid = tabWidth - x%tabWidth
		case wid < 1 || r < ' ':
			wid = 1
		}
		if w > 0 && x+wid > w && x > 0 {
			row, x = row+1, 0
		}
		out = append(out, glyph{r, row, x, wid})
		x += wid
	}
	return out
}

func rowsOf(line string, w int) int {
	if w <= 0 || len(line) < w && !strings.Contains(line, "\t") {
		return 1
	}
	all := layoutLine(line, w)
	return all[len(all)-1].row + 1
}

// textLens shows the file as syntax-tinted text with Vim modal keys.
type textLens struct {
	file    *file
	wrap    bool
	numbers bool
	left    int // first visible horizontal cell when wrapping is off
}

func (t *textLens) view() View                    { return ViewText }
func (t *textLens) look(wrap, numbers bool)       { t.wrap, t.numbers = wrap, numbers }
func (t *textLens) settle(Filter)                 {}
func (t *textLens) column(int)                    {}
func (t *textLens) wheel(delta int)               { t.file.editor().Scroll(delta * 3) }
func (t *textLens) choose(row int)                { t.file.editor().Go(modal.Pos{Line: row}) }
func (t *textLens) place() int                    { return t.file.editor().Offset(t.file.editor().Cursor()) }
func (t *textLens) command(cmdArg) []Event        { return nil }
func (t *textLens) answer(string, string) []Event { return nil }

func (t *textLens) open(at int) string {
	t.file.editor().Go(t.file.editor().At(at))
	return ""
}

func (t *textLens) click(in clickTarget) {
	if in.kind == "line" {
		t.file.editor().Go(modal.Pos{Line: in.index, Col: in.sub})
	}
}

func (t *textLens) facts(out *Facts) {
	ed := t.file.editor()
	out.TakesKeys, out.Editing = true, ed.Mode() == modal.Insert
	out.Caret, out.TextLen = ed.Cursor().Col, ed.LineLen(ed.Cursor().Line)
	if out.Editing {
		out.EditText = ed.Line(ed.Cursor().Line)
	}
}

func (t *textLens) numbersWidth() int {
	if !t.numbers {
		return 1
	}
	return max(3, len(fmt.Sprint(t.file.editor().Lines()))) + 2
}

func (t *textLens) size(w, h, scrolloff int, _ bool) {
	ed := t.file.editor()
	w = max(1, w-t.numbersWidth()-1)
	if t.wrap {
		t.left = 0
		ed.Settle(h, scrolloff, func(line int) int { return rowsOf(ed.Line(line), w) })
		return
	}
	ed.Settle(h, scrolloff, nil)
	at := layoutLine(ed.Line(ed.Cursor().Line), 0)[ed.Cursor().Col]
	t.left = max(0, min(t.left, at.x), at.x+at.wid-w)
}

func (t *textLens) where() string {
	ed := t.file.editor()
	at := ed.Cursor()
	out := fmt.Sprintf("line %d of %d · column %d", at.Line+1, ed.Lines(), at.Col+1)
	if doc := t.file.jsonNow(); doc != nil && t.file.parsed() {
		out += " · " + doc.At(ed.Offset(at)).Path()
	}
	if wrong := t.file.wrong(); wrong != "" && t.file.parsed() {
		out += " · " + wrong
	}
	if ed.Typed() != "" {
		out += " · " + ed.Typed()
	}
	return out
}

func (t *textLens) hint() string {
	if t.file.typing() {
		return "esc normal · ctrl+s save"
	}
	out := "i type · v select · u undo · ctrl+s save"
	if len(t.file.views()) > 1 {
		out += " · tab next view"
	}
	return out
}

func (t *textLens) draw(scr *screen.Screen, pal screen.Palette, live bool, r screen.Rect, _ string) {
	ed := t.file.editor()
	gutter := t.numbersWidth()
	w := max(1, r.W-gutter-1)
	wrap := 0
	if t.wrap {
		wrap = w
	}
	cursor := ed.Cursor()
	skip := 0
	if cursor.Line == ed.Top() && wrap > 0 {
		skip = max(0, layoutLine(ed.Line(cursor.Line), wrap)[cursor.Col].row-r.H+1)
	}
	scr.AddHit(screen.HitZone{Rect: r, Scope: "page", Kind: "text"})
	y := r.Y - skip
	for line := ed.Top(); line < ed.Lines() && y < r.Y+r.H; line++ {
		y += t.drawLine(scr, pal, live, r, y, line, gutter, wrap, w)
	}
	for ; y < r.Y+r.H; y++ {
		scr.DrawText(r.X+gutter-2, y, 1, "~", pal.Border, pal.Bg, 0)
	}
	scr.DrawScrollBadge(r.X+r.W, r.Y-1, ed.Top(), min(r.H, ed.Lines()-ed.Top()), ed.Lines(), pal, pal.Bg)
}

func (t *textLens) drawLine(scr *screen.Screen, pal screen.Palette, live bool, r screen.Rect, y, line, gutter, wrap, w int) int {
	ed := t.file.editor()
	in := func(y int) bool { return y >= r.Y && y < r.Y+r.H }
	text := ed.Line(line)
	all := layoutLine(text, wrap)
	rows := all[len(all)-1].row + 1
	cursor := ed.Cursor()
	here := cursor.Line == line
	if t.numbers && in(y) {
		fg := pal.Muted
		if here {
			fg = pal.Amber
		}
		scr.DrawText(r.X, y, gutter-1, fmt.Sprintf("%*d", gutter-2, line+1), fg, pal.Bg, 0)
	}
	ink := t.colors(text, pal)
	from, to, selecting := ed.Selection()
	matches := ed.Matches(line)
	for col, g := range all {
		x := g.x
		if wrap == 0 {
			if x -= t.left; x < 0 || x >= w {
				continue
			}
		}
		if !in(y + g.row) {
			continue
		}
		last := col == len(all)-1
		at := modal.Pos{Line: line, Col: col}
		fg, bg, attrs := pal.Text, pal.Bg, vt.Attr(0)
		if !last {
			fg = ink[col]
		}
		if !last && slices.ContainsFunc(matches, func(m [2]int) bool { return col >= m[0] && col < m[1] }) {
			fg, bg, attrs = searchbox.HighlightStyle(fg, bg, attrs, pal)
		}
		if selecting && !at.Before(from) && (at.Before(to) || ed.Mode() == modal.VisualLines && line <= to.Line) {
			bg = pal.FocusBg
		}
		if here && col == cursor.Col && live {
			if ed.Mode() == modal.Insert {
				bg, attrs = pal.FocusBg, attrs|vt.AttrUnderline
				fg = pal.Focus
			} else {
				fg, bg = pal.Bg, pal.Focus
			}
		}
		sx := r.X + gutter + x
		scr.AddHit(screen.HitZone{Rect: screen.Rect{X: sx, Y: y + g.row, W: g.wid, H: 1}, Scope: "page", Kind: "line", Index: line, Sub: col})
		ch := string(g.r)
		if g.r < ' ' || g.r == 0x7f || g.r == '\ufeff' {
			ch = " "
			if g.r != '\t' {
				ch, fg = "·", pal.Muted
			}
		}
		scr.FillRect(screen.Rect{X: sx, Y: y + g.row, W: min(g.wid, w-x), H: 1}, ' ', fg, bg, attrs)
		scr.DrawText(sx, y+g.row, min(g.wid, w-x), ch, fg, bg, attrs)
	}
	return rows
}

func (t *textLens) colors(line string, pal screen.Palette) []vt.Color {
	runes := []rune(line)
	out := make([]vt.Color, len(runes))
	paint := func(from, to int, c vt.Color) {
		for i := from; i < to; i++ {
			out[i] = c
		}
	}
	paint(0, len(runes), pal.Text)
	switch t.file.form() {
	case FormMarkdown:
		bare := strings.TrimLeft(line, " ")
		switch {
		case strings.HasPrefix(bare, "#"):
			paint(0, len(runes), pal.Cyan)
		case strings.HasPrefix(bare, ">"):
			paint(0, len(runes), pal.TextDim)
		case strings.HasPrefix(bare, "```"):
			paint(0, len(runes), pal.Muted)
		}
	case FormTable:
		if t.file.tableNow() == nil {
			break
		}
		sep, col, quoted := rune(t.file.tableNow().Separator()), 0, false
		wheel := []vt.Color{pal.Text, pal.Cyan, pal.Emerald, pal.Amber, pal.Violet, pal.Blue}
		for i, r := range runes {
			if r == '"' {
				quoted = !quoted
			}
			if out[i] = wheel[col%len(wheel)]; r == sep && !quoted {
				out[i] = pal.Muted
				col++
			}
		}
	case FormJSON:
		for i := 0; i < len(runes); {
			switch r := runes[i]; {
			case r == '"':
				end := i + 1
				for end < len(runes) && runes[end] != '"' {
					if runes[end] == '\\' {
						end++
					}
					end++
				}
				end = min(end+1, len(runes))
				color := pal.Emerald
				if rest := strings.TrimLeft(string(runes[end:min(len(runes), end+8)]), " "); strings.HasPrefix(rest, ":") {
					color = pal.Blue
				}
				paint(i, end, color)
				i = end
			case strings.ContainsRune("{}[],:", r):
				out[i] = pal.Muted
				i++
			default:
				end := i + 1
				for end < len(runes) && !strings.ContainsRune("{}[],:\"", runes[end]) {
					end++
				}
				color := pal.Amber
				if r == 't' || r == 'f' || r == 'n' {
					color = pal.Violet
				}
				paint(i, end, color)
				i = end
			}
		}
	}
	return out
}

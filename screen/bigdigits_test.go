package screen

import (
	"strings"
	"testing"

	"ofam.dev/o-term/vt"
)

func renderBigRows(t *testing.T, scr *Screen, x, y, w int) []string {
	t.Helper()
	rows := make([]string, BigDigitsHeight)
	for row := range BigDigitsHeight {
		var b strings.Builder
		for col := range w {
			ch := scr.CellAt(x+col, y+row).Rune
			if ch == 0 {
				ch = ' '
			}
			b.WriteRune(ch)
		}
		rows[row] = b.String()
	}
	return rows
}

func TestBigDigitGlyphTableValid(t *testing.T) {
	if BigDigitsHeight != 3 {
		t.Fatalf("BigDigitsHeight = %d, want 3", BigDigitsHeight)
	}
	for r, g := range bigDigitGlyphs {
		if g.width <= 0 {
			t.Errorf("glyph %q has non-positive width %d", r, g.width)
		}
		if len(g.bits) != 5*g.width {
			t.Errorf("glyph %q bits len = %d, want %d", r, len(g.bits), 5*g.width)
		}
		for i := range len(g.bits) {
			if g.bits[i] != '0' && g.bits[i] != '1' {
				t.Errorf("glyph %q has invalid bit %q at %d", r, g.bits[i], i)
			}
		}
	}
}

func TestBigDigitsWidth(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"", 0},
		{"???", 0},
		{"0", 3},
		{"41", 7},
		{"845", 11},
		{"92%", 11},
		{"1.3k", 13},
		{"2.4M", 13},
		{"12:34", 17},
		{"1,234", 18},
		{"+5/-3", 19},
		{"1?2", 7},
	}
	for _, tc := range cases {
		if got := BigDigitsWidth(tc.in); got != tc.want {
			t.Errorf("BigDigitsWidth(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

func TestDrawBigDigitsHalfBlockCells(t *testing.T) {
	scr := NewScreen(40, 10)
	fg := vt.RGB(100, 200, 255)
	bg := vt.RGB(15, 20, 30)

	cases := []struct {
		text string
		want [3]string
	}{
		{
			text: "0",
			want: [3]string{
				"█▀█",
				"█ █",
				"▀▀▀",
			},
		},
		{
			text: "41",
			want: [3]string{
				"█ █ ▄█ ",
				"▀▀█  █ ",
				"  ▀ ▀▀▀",
			},
		},
		{
			text: "92%",
			want: [3]string{
				"█▀█ ▀▀█ ▀ █",
				"▀▀█ █▀▀ ▄▀ ",
				"▀▀▀ ▀▀▀ ▀ ▀",
			},
		},
		{
			text: "1.3k",
			want: [3]string{
				"▄█    ▀▀█ █  ",
				" █    ▀▀█ █▄▀",
				"▀▀▀ ▀ ▀▀▀ ▀ ▀",
			},
		},
		{
			text: "2.4M",
			want: [3]string{
				"▀▀█   █ █ █▄█",
				"█▀▀   ▀▀█ █▀█",
				"▀▀▀ ▀   ▀ ▀ ▀",
			},
		},
		{
			text: "+/-:",
			want: [3]string{
				" ▄    █     ▄",
				"▀█▀ ▄▀  ▀▀▀ ▄",
				"    ▀        ",
			},
		},
	}

	for _, tc := range cases {
		scr.BeginFrame(bg)
		w := BigDigitsWidth(tc.text)
		endX := scr.DrawBigDigits(2, 1, 30, tc.text, fg, bg)
		if endX != 2+w {
			t.Fatalf("DrawBigDigits(%q) endX = %d, want %d", tc.text, endX, 2+w)
		}
		got := renderBigRows(t, scr, 2, 1, w)
		for row := range BigDigitsHeight {
			if got[row] != tc.want[row] {
				t.Errorf("DrawBigDigits(%q) row %d = %q, want %q", tc.text, row, got[row], tc.want[row])
			}
		}
		// Verify colors were applied to drawn cells and neighboring cells remain untouched.
		cell := scr.CellAt(2, 1)
		if cell.FG != fg || cell.BG != bg {
			t.Errorf("DrawBigDigits(%q) cell(2,1) colors = (%v,%v), want (%v,%v)", tc.text, cell.FG, cell.BG, fg, bg)
		}
		sentinel := scr.CellAt(2+w, 1)
		if sentinel.Rune != ' ' || sentinel.FG != vt.ColorDefault {
			t.Errorf("DrawBigDigits(%q) spilled past endX=%d: cell=%+v", tc.text, endX, sentinel)
		}
	}
}

func TestDrawBigDigitsMaxWClipping(t *testing.T) {
	scr := NewScreen(30, 8)
	fg := vt.RGB(255, 255, 255)
	bg := vt.RGB(10, 10, 10)
	mark := vt.RGB(250, 50, 50)

	scr.BeginFrame(bg)
	// Paint a sentinel column at x=12 so any overflow past x+maxW (2+10=12) is caught.
	for row := range 8 {
		scr.SetCell(12, row, vt.Cell{Rune: 'X', FG: mark, BG: bg, Width: 1})
	}

	// "845" needs width 11; maxW=10 fits "84" (width 7) cleanly without overflowing.
	endX := scr.DrawBigDigits(2, 1, 10, "845", fg, bg)
	if endX != 9 {
		t.Fatalf("endX = %d, want 9 (after \"84\")", endX)
	}
	got := renderBigRows(t, scr, 2, 1, 7)
	want := [3]string{
		"█▀█ █ █",
		"█▀█ ▀▀█",
		"▀▀▀   ▀",
	}
	for row := range BigDigitsHeight {
		if got[row] != want[row] {
			t.Errorf("clipped row %d = %q, want %q", row, got[row], want[row])
		}
	}
	for row := range 8 {
		if c := scr.CellAt(12, row); c.Rune != 'X' || c.FG != mark {
			t.Errorf("overflowed into sentinel col 12 at row %d: %+v", row, c)
		}
	}
	// Columns 9..11 must remain blank default-FG (no stray trailing gap or partial glyph).
	for col := 9; col < 12; col++ {
		if c := scr.CellAt(col, 1); c.FG != vt.ColorDefault {
			t.Errorf("unexpected write at col %d: %+v", col, c)
		}
	}

	// maxW too narrow for even one digit draws nothing and returns x.
	scr.BeginFrame(bg)
	if end := scr.DrawBigDigits(4, 1, 2, "845", fg, bg); end != 4 {
		t.Fatalf("narrow maxW=2 endX = %d, want 4", end)
	}
	if c := scr.CellAt(4, 1); c.FG != vt.ColorDefault {
		t.Errorf("narrow maxW=2 wrote cell: %+v", c)
	}
}

func TestDrawBigDigitsBoundsSafety(t *testing.T) {
	scr := NewScreen(10, 4)
	fg := vt.RGB(200, 200, 200)
	bg := vt.RGB(0, 0, 0)

	// Right-edge screen clipping (x=5 on width 10 -> only 5 cells left, fits 1 digit).
	scr.BeginFrame(bg)
	endX := scr.DrawBigDigits(5, 0, 20, "41", fg, bg)
	if endX != 8 {
		t.Fatalf("right-edge endX = %d, want 8", endX)
	}
	if scr.CellAt(8, 0).FG != vt.ColorDefault {
		t.Errorf("wrote past right-edge glyph at col 8")
	}

	// Vertical clipping: partially off bottom (y=2 on height 4 -> rows 2 and 3 drawn, row 4 ignored).
	scr.BeginFrame(bg)
	if end := scr.DrawBigDigits(0, 2, 10, "0", fg, bg); end != 3 {
		t.Fatalf("partial bottom endX = %d, want 3", end)
	}
	if scr.CellAt(0, 2).Rune != '█' || scr.CellAt(0, 3).Rune != '█' {
		t.Errorf("partial bottom failed to draw visible rows")
	}

	// Partially off top (y=-1 -> rows 0 and 1 drawn from glyph rows 1 and 2).
	scr.BeginFrame(bg)
	if end := scr.DrawBigDigits(0, -1, 10, "0", fg, bg); end != 3 {
		t.Fatalf("partial top endX = %d, want 3", end)
	}
	if scr.CellAt(0, 0).Rune != '█' || scr.CellAt(0, 1).Rune != '▀' {
		t.Errorf("partial top got (%q, %q), want ('█', '▀')", scr.CellAt(0, 0).Rune, scr.CellAt(0, 1).Rune)
	}

	// Completely off-screen and non-positive maxW return x without panicking.
	for _, tc := range []struct{ x, y, maxW int }{
		{0, -3, 10},
		{0, 4, 10},
		{10, 0, 10},
		{2, 0, 0},
		{2, 0, -5},
	} {
		scr.BeginFrame(bg)
		if end := scr.DrawBigDigits(tc.x, tc.y, tc.maxW, "845", fg, bg); end != tc.x {
			t.Errorf("off-screen (%d,%d,maxW=%d) endX = %d, want %d", tc.x, tc.y, tc.maxW, end, tc.x)
		}
	}

	// Negative x clips left cells cleanly while rendering visible portion.
	scr.BeginFrame(bg)
	if end := scr.DrawBigDigits(-2, 0, 10, "0", fg, bg); end != 1 {
		t.Fatalf("negative x endX = %d, want 1", end)
	}
	if scr.CellAt(0, 0).Rune != '█' || scr.CellAt(0, 2).Rune != '▀' {
		t.Errorf("negative x visible col 0 got (%q,%q), want ('█','▀')", scr.CellAt(0, 0).Rune, scr.CellAt(0, 2).Rune)
	}
}

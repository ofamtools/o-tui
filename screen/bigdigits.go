package screen

import "ofam.dev/o-term/vt"

// BigDigitsHeight is the fixed terminal row height of figures drawn by DrawBigDigits
// (3 cell rows representing a 5-row half-block pixel grid).
const BigDigitsHeight = 3

type bigGlyph struct {
	width int
	bits  string // 5 pixel rows * width chars of '0' or '1'
}

// bigDigitGlyphs maps supported runes to 5-pixel-tall bitmaps rendered as 3-row half blocks.
// Digits 0-9, '%', and '-' match the crisp 3x5 half-block figure set.
var bigDigitGlyphs = map[rune]bigGlyph{
	'0': {width: 3, bits: "111101101101111"},
	'1': {width: 3, bits: "010110010010111"},
	'2': {width: 3, bits: "111001111100111"},
	'3': {width: 3, bits: "111001111001111"},
	'4': {width: 3, bits: "101101111001001"},
	'5': {width: 3, bits: "111100111001111"},
	'6': {width: 3, bits: "111100111101111"},
	'7': {width: 3, bits: "111001010010010"},
	'8': {width: 3, bits: "111101111101111"},
	'9': {width: 3, bits: "111101111001111"},
	'%': {width: 3, bits: "101001010100101"},
	'-': {width: 3, bits: "000000111000000"},
	'+': {width: 3, bits: "000010111010000"},
	'/': {width: 3, bits: "001001010100100"},
	'.': {width: 1, bits: "00001"},
	',': {width: 2, bits: "0000000110"},
	':': {width: 1, bits: "01010"},
	'k': {width: 3, bits: "100100101110101"},
	'K': {width: 3, bits: "101101110101101"},
	'M': {width: 3, bits: "101111111101101"},
	'm': {width: 3, bits: "101111111101101"},
	' ': {width: 1, bits: "00000"},
}

// BigDigitsWidth returns the exact terminal cell width of s rendered in 3-row
// half-block big digits (0 if s is empty or contains no supported glyphs).
func BigDigitsWidth(s string) int {
	w := 0
	drawn := 0
	for _, r := range s {
		g, ok := bigDigitGlyphs[r]
		if !ok {
			continue
		}
		if drawn > 0 {
			w++
		}
		w += g.width
		drawn++
	}
	return w
}

// DrawBigDigits draws 3-line-tall half-block figures starting at (x, y), clipped
// safely to maxW and screen bounds. It returns the x column immediately after the
// last drawn glyph (or x if nothing was drawn).
func (s *Screen) DrawBigDigits(x, y, maxW int, text string, fg, bg vt.Color) int {
	if maxW <= 0 || text == "" {
		return x
	}
	sw, sh := s.Size()
	if y >= sh || y+BigDigitsHeight <= 0 || x >= sw {
		return x
	}
	limit := min(x+maxW, sw)
	cx := x
	drawn := 0
	for _, r := range text {
		g, ok := bigDigitGlyphs[r]
		if !ok {
			continue
		}
		gap := 0
		if drawn > 0 {
			gap = 1
		}
		if cx+gap+g.width > limit {
			break
		}
		if gap > 0 {
			for row := range BigDigitsHeight {
				s.SetCell(cx, y+row, vt.Cell{Rune: ' ', FG: fg, BG: bg, Width: 1})
			}
			cx += gap
		}
		for row := range BigDigitsHeight {
			for col := range g.width {
				up := g.bits[row*2*g.width+col] == '1'
				down := row < 2 && g.bits[(row*2+1)*g.width+col] == '1'
				ch := ' '
				switch {
				case up && down:
					ch = '█'
				case up:
					ch = '▀'
				case down:
					ch = '▄'
				}
				s.SetCell(cx+col, y+row, vt.Cell{Rune: ch, FG: fg, BG: bg, Width: 1})
			}
		}
		cx += g.width
		drawn++
	}
	return cx
}

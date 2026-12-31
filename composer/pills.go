package composer

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/mattn/go-runewidth"
	"ofam.dev/o-edit/textedit"
	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/pill"
	"ofam.dev/o-tui/screen"
)

// Token describes one inline pill span inside an editable text buffer (such as an @/path
// file attachment or an app-defined inline reference). Start and End are rune offsets.
type Token struct {
	Start int    // starting rune index
	End   int    // exclusive ending rune index
	Raw   string // verbatim token stored in the buffer
	Path  string // optional filesystem path (for file attachment tokens)
	Label string // compact display label, e.g. "[📎 file.ext]"
	Tone  string // optional semantic tone override
}

// TokenFinder locates inline pill tokens inside text.
type TokenFinder func(text string) []Token

// TextSegment is a single styled run within a RichLine.
type TextSegment struct {
	Text   string
	IsPill bool
	Raw    string
	Tone   string
}

// RichLine is one wrapped display row mixing plain text and compact inline pills.
type RichLine struct {
	Segments []TextSegment
}

// Pills resolves inline pill tokens in editable text. The zero value renders text as-is.
type Pills struct {
	finders []TokenFinder
}

// NewPills creates a Pills resolver composed from one or more TokenFinders.
func NewPills(finders ...TokenFinder) Pills {
	var clean []TokenFinder
	for _, fn := range finders {
		if fn != nil {
			clean = append(clean, fn)
		}
	}
	return Pills{finders: clean}
}

// DefaultPills returns a Pills resolver with standard @/path file attachment pills enabled.
func DefaultPills() Pills {
	return NewPills(FindFileTokens)
}

// WithFinder returns a copy of p with fn appended.
func (p Pills) WithFinder(fn TokenFinder) Pills {
	if fn == nil {
		return p
	}
	next := make([]TokenFinder, 0, len(p.finders)+1)
	next = append(next, p.finders...)
	next = append(next, fn)
	return Pills{finders: next}
}

// FindFileTokens locates all whitespace-delimited @/<abs_path> or @~/<path> tokens in text
// and returns them as bracketed inline pill Tokens.
func FindFileTokens(text string) []Token {
	files := pill.FindFileTokens(text)
	if len(files) == 0 {
		return nil
	}
	out := make([]Token, 0, len(files))
	for _, f := range files {
		start := utf8.RuneCountInString(text[:f.Start])
		raw := text[f.Start:f.End]
		out = append(out, Token{
			Start: start,
			End:   start + utf8.RuneCountInString(raw),
			Raw:   raw,
			Path:  f.Path,
			Label: "[" + f.Label + "]",
		})
	}
	return out
}

// Tokens collects non-overlapping inline tokens across all configured finders in rune order.
func (p Pills) Tokens(text string) []Token {
	if len(p.finders) == 0 || text == "" {
		return nil
	}
	var out []Token
	for _, fn := range p.finders {
		out = append(out, fn(text)...)
	}
	if len(out) <= 1 {
		return out
	}
	slices.SortFunc(out, func(a, b Token) int {
		if c := cmp.Compare(a.Start, b.Start); c != 0 {
			return c
		}
		return cmp.Compare(a.End, b.End)
	})
	// Drop overlapping tokens, keeping earliest start.
	dedup := out[:0]
	lastEnd := -1
	for _, tok := range out {
		if tok.Start < lastEnd || tok.End <= tok.Start {
			continue
		}
		dedup = append(dedup, tok)
		lastEnd = tok.End
	}
	return dedup
}

// Plain replaces inline pill tokens in text with their display labels.
func (p Pills) Plain(text string) string {
	tokens := p.Tokens(text)
	if len(tokens) == 0 {
		return text
	}
	runes := []rune(text)
	var b strings.Builder
	pos := 0
	for _, tok := range tokens {
		if tok.Start > len(runes) || tok.End > len(runes) {
			break
		}
		b.WriteString(string(runes[pos:tok.Start]))
		b.WriteString(tok.Label)
		pos = tok.End
	}
	b.WriteString(string(runes[pos:]))
	return b.String()
}

// WrapRichInput wraps editable text to width columns, projecting inline pill tokens as
// compact pills while keeping the underlying text buffer unchanged.
func WrapRichInput(text string, cursor, width int, pills Pills) ([]RichLine, int, int) {
	tokens := pills.Tokens(text)
	if len(tokens) == 0 {
		rawLines, curRow, curCol := screen.WrapInput(text, cursor, width)
		out := make([]RichLine, len(rawLines))
		for i, l := range rawLines {
			if l != "" {
				out[i] = RichLine{Segments: []TextSegment{{Text: l}}}
			}
		}
		return out, curRow, curCol
	}

	if width < 4 {
		width = 4
	}
	runes := []rune(text)
	cursor = max(0, min(cursor, len(runes)))

	lines := []RichLine{{}}
	curW := 0
	curRow, curCol := 0, 0
	placed := false
	tokIdx := 0

	appendPlainRune := func(r rune) {
		line := &lines[len(lines)-1]
		if n := len(line.Segments); n > 0 && !line.Segments[n-1].IsPill {
			line.Segments[n-1].Text += string(r)
		} else {
			line.Segments = append(line.Segments, TextSegment{Text: string(r)})
		}
	}

	for i := 0; i < len(runes); {
		if tokIdx < len(tokens) && i == tokens[tokIdx].Start {
			tok := tokens[tokIdx]
			tokIdx++
			pw := runewidth.StringWidth(tok.Label)
			if curW > 0 && curW+pw > width {
				lines = append(lines, RichLine{})
				curW = 0
			}
			if !placed && cursor == tok.Start {
				curRow, curCol, placed = len(lines)-1, curW, true
			}
			lines[len(lines)-1].Segments = append(lines[len(lines)-1].Segments, TextSegment{
				Text:   tok.Label,
				IsPill: true,
				Raw:    tok.Raw,
				Tone:   tok.Tone,
			})
			curW += pw
			if !placed && cursor > tok.Start && cursor < tok.End {
				curRow, curCol, placed = len(lines)-1, curW, true
			}
			i = tok.End
			continue
		}

		if !placed && i == cursor {
			curRow, curCol, placed = len(lines)-1, curW, true
		}
		r := runes[i]
		i++
		if r == '\r' {
			continue
		}
		if r == '\n' {
			lines = append(lines, RichLine{})
			curW = 0
			continue
		}
		rw := textedit.RuneCellWidth(r)
		if curW > 0 && rw > 0 && curW+rw > width {
			lines = append(lines, RichLine{})
			curW = 0
		}
		appendPlainRune(r)
		curW += rw
	}
	if !placed {
		curRow = len(lines) - 1
		curCol = curW
	}
	return lines, curRow, curCol
}

func segmentPillColors(seg TextSegment, pal screen.Palette) (fg, bg vt.Color) {
	if seg.Tone != "" {
		return pal.Bg, pal.SemanticColor(seg.Tone)
	}
	return pill.AccentColors(pal)
}

// DrawRichLine renders a single RichLine, styling inline pills with a semantic non-Focus badge.
func DrawRichLine(sc *screen.Screen, x, y, w int, line RichLine, fg, bg vt.Color, attrs vt.Attr, pal screen.Palette) int {
	if sc == nil || w <= 0 {
		return x
	}
	cx := x
	limit := x + w
	for _, seg := range line.Segments {
		rem := limit - cx
		if rem <= 0 {
			break
		}
		if seg.IsPill {
			pillFG, pillBG := segmentPillColors(seg, pal)
			if runewidth.StringWidth(seg.Text) > rem {
				cx = sc.DrawTruncated(cx, y, rem, seg.Text, pillFG, pillBG, vt.AttrBold)
			} else {
				cx = sc.DrawText(cx, y, rem, seg.Text, pillFG, pillBG, vt.AttrBold)
			}
			continue
		}
		cx = sc.DrawText(cx, y, rem, seg.Text, fg, bg, attrs)
	}
	return cx
}

func richLineFromSingleLine(text string, pills Pills) RichLine {
	tokens := pills.Tokens(text)
	if len(tokens) == 0 {
		return RichLine{Segments: []TextSegment{{Text: text}}}
	}
	runes := []rune(text)
	var segs []TextSegment
	pos := 0
	for _, tok := range tokens {
		if tok.Start > pos {
			segs = append(segs, TextSegment{Text: string(runes[pos:tok.Start])})
		}
		segs = append(segs, TextSegment{Text: tok.Label, IsPill: true, Raw: tok.Raw, Tone: tok.Tone})
		pos = tok.End
	}
	if pos < len(runes) {
		segs = append(segs, TextSegment{Text: string(runes[pos:])})
	}
	return RichLine{Segments: segs}
}

func richLineWidth(line RichLine) int {
	total := 0
	for _, seg := range line.Segments {
		total += runewidth.StringWidth(seg.Text)
	}
	return total
}

func drawRichLineTruncated(sc *screen.Screen, x, y, w int, line RichLine, fg, bg vt.Color, attrs vt.Attr, pal screen.Palette) int {
	if sc == nil || w <= 0 {
		return x
	}
	if richLineWidth(line) <= w {
		return DrawRichLine(sc, x, y, w, line, fg, bg, attrs, pal)
	}
	if w == 1 {
		return sc.DrawText(x, y, 1, "…", fg, bg, attrs)
	}
	cx := x
	limit := x + w - 1 // reserve 1 cell for trailing ellipsis
	for _, seg := range line.Segments {
		rem := limit - cx
		if rem <= 0 {
			break
		}
		sw := runewidth.StringWidth(seg.Text)
		if sw <= rem {
			if seg.IsPill {
				pillFG, pillBG := segmentPillColors(seg, pal)
				cx = sc.DrawText(cx, y, rem, seg.Text, pillFG, pillBG, vt.AttrBold)
			} else {
				cx = sc.DrawText(cx, y, rem, seg.Text, fg, bg, attrs)
			}
			continue
		}
		clip := runewidth.Truncate(seg.Text, rem, "")
		if seg.IsPill {
			pillFG, pillBG := segmentPillColors(seg, pal)
			cx = sc.DrawText(cx, y, rem, clip, pillFG, pillBG, vt.AttrBold)
		} else {
			cx = sc.DrawText(cx, y, rem, clip, fg, bg, attrs)
		}
		break
	}
	return sc.DrawText(cx, y, max(0, x+w-cx), "…", fg, bg, attrs)
}

// DrawCompactRichPreview renders a collapsed first-line preview with optional "(+NL)" badge,
// displaying inline tokens as compact pills.
func DrawCompactRichPreview(sc *screen.Screen, x, y, w int, first string, extra int, fg, badgeFG, bg vt.Color, attrs vt.Attr, pal screen.Palette, pills Pills) {
	if sc == nil || w <= 0 {
		return
	}
	if len(pills.Tokens(first)) == 0 {
		drawCompactPreview(sc, x, y, w, first, extra, fg, badgeFG, bg, attrs)
		return
	}
	line := richLineFromSingleLine(first, pills)
	if extra <= 0 {
		drawRichLineTruncated(sc, x, y, w, line, fg, bg, attrs, pal)
		return
	}
	drawRichOverflow(sc, x, y, w, line, extra, fg, badgeFG, bg, attrs, pal)
}

// DrawCompactRichLine renders a single compact line (with "(+NL)" when text spans multiple lines)
// and styles inline tokens as compact pills.
func DrawCompactRichLine(sc *screen.Screen, x, y, w int, text string, fg, badgeFG, bg vt.Color, attrs vt.Attr, pal screen.Palette, pills Pills) {
	first, extra := compactPreview(text)
	DrawCompactRichPreview(sc, x, y, w, first, extra, fg, badgeFG, bg, attrs, pal, pills)
}

// DrawCompactRichOverflow renders an already-wrapped RichLine with a trailing "… (+NL)" overflow badge.
func DrawCompactRichOverflow(sc *screen.Screen, x, y, w int, line RichLine, extra int, fg, badgeFG, bg vt.Color, attrs vt.Attr, pal screen.Palette) {
	if sc == nil || w <= 0 {
		return
	}
	if extra <= 0 {
		drawRichLineTruncated(sc, x, y, w, line, fg, bg, attrs, pal)
		return
	}
	drawRichOverflow(sc, x, y, w, line, extra, fg, badgeFG, bg, attrs, pal)
}

func drawRichOverflow(sc *screen.Screen, x, y, w int, line RichLine, extra int, fg, badgeFG, bg vt.Color, attrs vt.Attr, pal screen.Palette) {
	badge := fmt.Sprintf(" (+%dL)", extra)
	badgeW := runewidth.StringWidth(badge)
	if w <= badgeW {
		sc.DrawTruncated(x, y, w, strings.TrimSpace(badge), badgeFG, bg, 0)
		return
	}
	headMax := w - badgeW - 1
	nx := x
	if headMax > 0 && richLineWidth(line) > 0 {
		if richLineWidth(line) > headMax {
			nx = drawRichLineTruncated(sc, x, y, headMax+1, line, fg, bg, attrs, pal)
		} else {
			nx = DrawRichLine(sc, x, y, headMax, line, fg, bg, attrs, pal)
			nx = sc.DrawText(nx, y, max(0, x+w-badgeW-nx), "…", fg, bg, attrs)
		}
	} else {
		nx = sc.DrawText(x, y, max(0, w-badgeW), "…", fg, bg, attrs)
	}
	sc.DrawText(nx, y, max(0, x+w-nx), badge, badgeFG, bg, 0)
}

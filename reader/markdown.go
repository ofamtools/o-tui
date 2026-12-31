package reader

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/mattn/go-runewidth"
	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/markdown"
	"ofam.dev/o-tui/screen"
)

// Line is one laid-out visual line produced by DefaultLayout.
type Line struct {
	Text   string
	Spans  []markdown.Span
	Tone   string
	Bold   bool
	Italic bool
	Raised bool
	Rule   bool
}

// BuiltinContent is the default Content implementation returned by DefaultLayout.
type BuiltinContent struct {
	format string
	lines  []Line
}

func (c BuiltinContent) Format() string { return c.format }
func (c BuiltinContent) Len() int       { return len(c.lines) }
func (c BuiltinContent) Line(i int) Line {
	if i < 0 || i >= len(c.lines) {
		return Line{}
	}
	return c.lines[i]
}

// Draw paints line i into [x, x+w) on scr.
func (c BuiltinContent) Draw(scr *screen.Screen, i, x, y, w int, fg, bg vt.Color, pal screen.Palette) {
	if scr == nil || i < 0 || i >= len(c.lines) || w <= 0 {
		return
	}
	l := c.lines[i]
	if l.Raised {
		bg = pal.Bg
		scr.FillRect(screen.Rect{X: x, Y: y, W: w, H: 1}, ' ', fg, bg, 0)
	}
	if l.Rule {
		scr.DrawHLine(x, y, w, pal.Border, bg)
		return
	}
	baseFG := fg
	if l.Tone != "" {
		baseFG = pal.SemanticColor(l.Tone)
	}
	var baseAttrs vt.Attr
	if l.Bold {
		baseAttrs |= vt.AttrBold
	}
	if l.Italic {
		baseAttrs |= vt.AttrItalic
	}
	if len(l.Spans) == 0 {
		scr.DrawTruncated(x, y, w, l.Text, baseFG, bg, baseAttrs)
		return
	}
	cx := x
	right := x + w
	for _, sp := range l.Spans {
		if cx >= right {
			break
		}
		sfg, sbg, sattr := spanLook(sp.Look, baseFG, bg, baseAttrs, pal)
		if sp.URI != "" {
			cx = scr.DrawLink(cx, y, right-cx, sp.Text, vt.Link{URI: sp.URI}, sfg, sbg, sattr)
		} else {
			cx = scr.DrawText(cx, y, right-cx, sp.Text, sfg, sbg, sattr)
		}
	}
}

func spanLook(look string, baseFG, baseBG vt.Color, baseAttrs vt.Attr, pal screen.Palette) (vt.Color, vt.Color, vt.Attr) {
	switch look {
	case "bold":
		return baseFG, baseBG, baseAttrs | vt.AttrBold
	case "italic":
		return baseFG, baseBG, baseAttrs | vt.AttrItalic
	case "bold-italic":
		return baseFG, baseBG, baseAttrs | vt.AttrBold | vt.AttrItalic
	case "code":
		return pal.Cyan, pal.SurfaceHi, baseAttrs
	case "link":
		return pal.Blue, baseBG, baseAttrs | vt.AttrUnderline
	case "":
		return baseFG, baseBG, baseAttrs
	default:
		return pal.SemanticColor(look), baseBG, baseAttrs
	}
}

// DetectFormat infers a format label from doc.Format or doc.Path ("markdown" or "text").
func DetectFormat(doc Document) string {
	if f := strings.ToLower(strings.TrimSpace(doc.Format)); f != "" {
		return f
	}
	switch strings.ToLower(filepath.Ext(doc.Path)) {
	case ".md", ".markdown", ".mdx":
		return "markdown"
	default:
		return "text"
	}
}

// DefaultLayout renders doc using ofam.dev/o-tui/markdown when formatted as Markdown,
// or wrapped plain lines when plain is true or the document is plain text.
func DefaultLayout(doc Document, width int, plain bool) Content {
	format := DetectFormat(doc)
	text := printable(strings.ReplaceAll(doc.Text, "\r\n", "\n"))
	width = max(width, 8)
	if strings.TrimSpace(text) == "" {
		return BuiltinContent{
			format: format,
			lines:  []Line{{Text: "The file is empty", Tone: "muted", Italic: true}},
		}
	}
	if plain || format != "markdown" {
		return BuiltinContent{
			format: format,
			lines:  layoutPlain(text, width),
		}
	}
	return BuiltinContent{
		format: format,
		lines:  layoutMarkdown(markdown.Parse(text), width),
	}
}

func printable(text string) string {
	return strings.Map(func(r rune) rune {
		if (r < ' ' && r != '\n' && r != '\t') || r == 0x7f || (r >= 0x80 && r < 0xa0) {
			return -1
		}
		return r
	}, text)
}

func layoutPlain(text string, width int) []Line {
	var out []Line
	for raw := range strings.SplitSeq(text, "\n") {
		if raw == "" {
			out = append(out, Line{})
			continue
		}
		wrapped, _, _ := screen.WrapCells(raw, 0, width)
		for _, wl := range wrapped {
			out = append(out, Line{Text: wl})
		}
	}
	return out
}

func layoutMarkdown(blocks []markdown.Block, width int) []Line {
	var out []Line
	for _, b := range blocks {
		switch b := b.(type) {
		case markdown.Blank:
			out = append(out, Line{})
		case markdown.Divider:
			out = append(out, Line{Rule: true})
		case markdown.Heading:
			tone := "cyan"
			if b.Level == 1 {
				tone = "accent"
			} else if b.Level >= 3 {
				tone = "blue"
			}
			prefix := strings.Repeat("#", max(1, b.Level)) + " "
			spans := append([]markdown.Span{{Text: prefix, Look: "muted"}}, b.Spans...)
			out = append(out, wrapSpanned(spans, width, tone, true, false, false)...)
		case markdown.Paragraph:
			joined := strings.Join(b.Lines, " ")
			out = append(out, wrapSpanned(markdown.Inline(joined), width, "", false, false, false)...)
		case markdown.Blockquote:
			for _, ql := range b.Lines {
				spans := append([]markdown.Span{{Text: "│ ", Look: "muted"}}, markdown.Inline(ql)...)
				out = append(out, wrapSpanned(spans, width, "muted", false, true, false)...)
			}
		case markdown.Callout:
			tone := calloutTone(b.CalloutKind)
			head := strings.ToUpper(b.CalloutKind)
			if b.Title != "" {
				head += " · " + b.Title
			}
			out = append(out, Line{Text: "▌ " + head, Tone: tone, Bold: true, Raised: true})
			for _, cl := range b.Lines {
				spans := append([]markdown.Span{{Text: "▌ ", Look: tone}}, markdown.Inline(cl)...)
				out = append(out, wrapSpanned(spans, width, "", false, false, true)...)
			}
		case markdown.CodeBlock:
			if b.Lang != "" {
				out = append(out, Line{Text: "── " + b.Lang, Tone: "muted", Raised: true})
			}
			for _, cl := range b.Lines {
				wrapped, _, _ := screen.WrapCells("  "+cl, 0, width)
				for _, wl := range wrapped {
					out = append(out, Line{Text: wl, Tone: "cyan", Raised: true})
				}
			}
		case markdown.Checklist:
			for _, it := range b.Items {
				box := "☐ "
				tone := ""
				if it.Checked {
					box = "☑ "
					tone = "emerald"
				}
				pad := strings.Repeat("  ", it.Indent)
				spans := append([]markdown.Span{{Text: pad + box, Look: tone}}, it.Spans...)
				out = append(out, wrapSpanned(spans, width, "", false, false, false)...)
			}
		case markdown.List:
			for _, it := range b.Items {
				pad := strings.Repeat("  ", it.Indent)
				bullet := "• "
				if it.Ordered {
					bullet = fmt.Sprintf("%d. ", it.Number)
				}
				spans := append([]markdown.Span{{Text: pad + bullet, Look: "cyan"}}, it.Spans...)
				out = append(out, wrapSpanned(spans, width, "", false, false, false)...)
			}
		case markdown.Table:
			out = append(out, layoutTable(b, width)...)
		case markdown.FileBlock:
			for _, fl := range layoutPlain(b.Raw, width) {
				fl.Raised = true
				out = append(out, fl)
			}
		case markdown.XMLBlock:
			out = append(out, Line{Text: "<" + b.Tag + ">", Tone: "muted"})
			out = append(out, layoutMarkdown(b.Blocks, max(8, width-2))...)
		}
	}
	return out
}

func calloutTone(kind string) string {
	switch strings.ToUpper(kind) {
	case "TIP":
		return "emerald"
	case "IMPORTANT":
		return "violet"
	case "WARNING":
		return "amber"
	case "CAUTION":
		return "rose"
	default:
		return "cyan"
	}
}

func wrapSpanned(spans []markdown.Span, width int, tone string, bold, italic, raised bool) []Line {
	plain := markdown.PlainText(spans)
	wrapped := screen.Wrap(plain, width)
	if len(wrapped) == 0 {
		return []Line{{Tone: tone, Bold: bold, Italic: italic, Raised: raised}}
	}
	spread := markdown.SpreadSpans(spans, wrapped)
	out := make([]Line, len(wrapped))
	for i, wl := range wrapped {
		out[i] = Line{
			Text:   wl,
			Spans:  spread[i],
			Tone:   tone,
			Bold:   bold,
			Italic: italic,
			Raised: raised,
		}
	}
	return out
}

func layoutTable(tbl markdown.Table, width int) []Line {
	cols := len(tbl.Headers)
	for _, r := range tbl.Rows {
		cols = max(cols, len(r))
	}
	if cols == 0 {
		return nil
	}
	widths := make([]int, cols)
	measure := func(row [][]markdown.Span) {
		for i, cell := range row {
			if i < cols {
				widths[i] = max(widths[i], runewidth.StringWidth(markdown.PlainText(cell)))
			}
		}
	}
	if tbl.HasHeader {
		measure(tbl.Headers)
	}
	for _, r := range tbl.Rows {
		measure(r)
	}
	// Shrink widest columns proportionally if table exceeds width.
	sepW := (cols - 1) * 3
	avail := max(cols, width-sepW)
	total := 0
	for _, cw := range widths {
		total += cw
	}
	for total > avail {
		widest := 0
		for i := range widths {
			if widths[i] > widths[widest] {
				widest = i
			}
		}
		if widths[widest] <= 1 {
			break
		}
		widths[widest]--
		total--
	}

	formatRow := func(row [][]markdown.Span) string {
		parts := make([]string, cols)
		for i := range cols {
			var s string
			if i < len(row) {
				s = markdown.PlainText(row[i])
			}
			if runewidth.StringWidth(s) > widths[i] {
				s = runewidth.Truncate(s, widths[i], "…")
			}
			pad := max(0, widths[i]-runewidth.StringWidth(s))
			parts[i] = s + strings.Repeat(" ", pad)
		}
		return strings.Join(parts, " │ ")
	}

	var out []Line
	if tbl.HasHeader {
		out = append(out, Line{Text: formatRow(tbl.Headers), Tone: "cyan", Bold: true})
		sepParts := make([]string, cols)
		for i, cw := range widths {
			sepParts[i] = strings.Repeat("─", max(1, cw))
		}
		out = append(out, Line{Text: strings.Join(sepParts, "─┼─"), Tone: "muted"})
	}
	for _, r := range tbl.Rows {
		out = append(out, Line{Text: formatRow(r)})
	}
	return out
}

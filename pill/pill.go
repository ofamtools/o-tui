// Package pill renders reusable terminal pills, chips, strips, wrapped pill grids,
// and zero-width inline pill spans with clickable screen.HitZone emission and
// strict pal.Focus exclusivity.
package pill

import (
	"strings"
	"unicode/utf8"

	"github.com/mattn/go-runewidth"
	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/screen"
)

// Variant selects the visual presentation of a Pill.
type Variant int

const (
	// VariantBadge draws a padded filled chip (" label ").
	VariantBadge Variant = iota
	// VariantInline draws a compact inline token pill (optionally bracketed, no outer space padding).
	VariantInline
	// VariantCompact draws a single-cell icon/glyph chip (colored fg on row bg, or filled when focused/emphasized).
	VariantCompact
	// VariantBlock draws a 3-cell padded filled glyph block (" X ").
	VariantBlock
	// VariantButton draws an interactive button chip (semantic fg on Surface unfocused; Bg on Focus when focused).
	VariantButton
)

// Pill describes one renderable pill or chip.
type Pill struct {
	Label      string
	Icon       string
	Tone       string         // semantic color token ("cyan", "amber", "#RRGGBB", etc.)
	FG, BG     vt.Color       // optional explicit color overrides (ignored while Focused)
	Focused    bool           // active keyboard focus; exclusively uses pal.Focus
	Emphasized bool           // high-contrast filled non-focus state (e.g. alert/warning)
	Muted      bool           // dimmed inactive state
	MaxWidth   int            // optional label truncation width in cells (0 = unlimited)
	Hit        screen.HitZone // optional clickable hit zone (registered when Hit.Kind != "")
}

// Style configures how Draw, DrawStrip, and DrawWrapped paint pills.
type Style struct {
	Variant       Variant
	Bold          bool
	Underline     bool
	Brackets      bool     // wrap inline text in [...]
	PadX          int      // >0 explicit padding spaces per side; <0 zero padding; 0 uses variant default
	RowBG         vt.Color // ambient background color for gaps and un-filled chips
	Gap           int      // cells between pills (>0 explicit, <0 zero, 0 uses variant default)
	LineGap       int      // blank rows between wrapped lines
	AllowTruncate bool     // allow truncating a pill that exceeds remaining width
	OverflowFmt   string   // suffix format when items overflow (default " +%d")
	ScrollLeft    string   // left-scroll indicator when windowed (default "‹" or "‹ ")
}

// AccentColors returns a high-contrast semantic pill foreground and background pair
// that never collides with pal.Focus or pal.FocusBg.
func AccentColors(pal screen.Palette) (fg, bg vt.Color) {
	bg = NonFocusColor(pal.Cyan, pal.Emerald, pal)
	return pal.Bg, bg
}

// NonFocusColor returns preferred when it is set and distinct from pal.Focus and pal.FocusBg;
// otherwise it falls back to fallback or another safe palette color.
func NonFocusColor(preferred, fallback vt.Color, pal screen.Palette) vt.Color {
	if !preferred.IsDefault() && preferred != pal.Focus && preferred != pal.FocusBg {
		return preferred
	}
	for _, cand := range []vt.Color{fallback, pal.Emerald, pal.Cyan, pal.Amber, pal.Blue, pal.Violet, pal.TextDim} {
		if !cand.IsDefault() && cand != pal.Focus && cand != pal.FocusBg {
			return cand
		}
	}
	return vt.Indexed(8)
}

// SingleCellGlyph normalizes raw to a single-cell rune (or '•' if wide, ' ' if empty).
func SingleCellGlyph(raw string) rune {
	r, size := utf8.DecodeRuneInString(strings.TrimSpace(raw))
	if size == 0 {
		return ' '
	}
	if runewidth.RuneWidth(r) != 1 {
		return '•'
	}
	return r
}

func effectivePadX(st Style) int {
	if st.PadX > 0 {
		return st.PadX
	}
	if st.PadX < 0 {
		return 0
	}
	switch st.Variant {
	case VariantBadge, VariantBlock, VariantButton:
		return 1
	default:
		return 0
	}
}

func effectiveGap(st Style) int {
	if st.Gap > 0 {
		return st.Gap
	}
	if st.Gap < 0 {
		return 0
	}
	if st.Variant == VariantCompact {
		return 0
	}
	return 1
}

// FormatText builds the visible text string of p under st, applying MaxWidth truncation,
// icon prefixing, brackets, and horizontal padding.
func FormatText(p Pill, st Style) string {
	var body string
	switch st.Variant {
	case VariantCompact, VariantBlock:
		glyph := p.Icon
		if glyph == "" {
			glyph = p.Label
		}
		body = string(SingleCellGlyph(glyph))
	default:
		label := p.Label
		if p.MaxWidth > 0 && runewidth.StringWidth(label) > p.MaxWidth {
			label = runewidth.Truncate(label, p.MaxWidth, "…")
		}
		switch {
		case p.Icon != "" && label != "":
			body = p.Icon + " " + label
		case p.Icon != "":
			body = p.Icon
		default:
			body = label
		}
		if st.Brackets && body != "" {
			body = "[" + body + "]"
		}
	}
	if body == "" {
		return ""
	}
	pad := effectivePadX(st)
	if pad > 0 {
		sp := strings.Repeat(" ", pad)
		return sp + body + sp
	}
	return body
}

// Measure returns the terminal cell width of p rendered under st.
func Measure(p Pill, st Style) int {
	return runewidth.StringWidth(FormatText(p, st))
}

// ResolveColors computes the foreground, background, and text attributes for p under st and pal.
// pal.Focus is used exclusively when p.Focused is true.
func ResolveColors(p Pill, st Style, pal screen.Palette) (fg, bg vt.Color, attrs vt.Attr) {
	if st.Bold {
		attrs |= vt.AttrBold
	}
	if st.Underline {
		attrs |= vt.AttrUnderline
	}
	if p.Focused {
		return pal.Bg, pal.Focus, attrs | vt.AttrBold
	}

	var semantic vt.Color
	switch {
	case p.Muted:
		semantic = pal.Muted
	case !p.BG.IsDefault() && (st.Variant == VariantBadge || st.Variant == VariantBlock || st.Variant == VariantCompact):
		semantic = NonFocusColor(p.BG, pal.Accent, pal)
	case p.Tone != "":
		semantic = pal.SemanticColor(p.Tone)
	default:
		semantic = NonFocusColor(pal.Accent, pal.Cyan, pal)
	}

	switch st.Variant {
	case VariantCompact:
		if p.Emphasized && !p.Muted {
			return pal.Bg, semantic, attrs | vt.AttrBold
		}
		return semantic, st.RowBG, attrs | vt.AttrBold
	case VariantBlock:
		return pal.Bg, semantic, attrs | vt.AttrBold
	case VariantButton:
		fg = semantic
		if !p.FG.IsDefault() && !p.Muted {
			fg = NonFocusColor(p.FG, semantic, pal)
		}
		bg = pal.Surface
		if !p.BG.IsDefault() && !p.Muted {
			bg = NonFocusColor(p.BG, pal.Surface, pal)
		}
		return fg, bg, attrs
	case VariantInline:
		if p.Emphasized && !p.Muted {
			fg = pal.Bg
			bg = semantic
			if !p.FG.IsDefault() {
				fg = NonFocusColor(p.FG, pal.Bg, pal)
			}
			if !p.BG.IsDefault() {
				bg = NonFocusColor(p.BG, semantic, pal)
			}
			return fg, bg, attrs | vt.AttrBold
		}
		fg = semantic
		if !p.FG.IsDefault() && !p.Muted {
			fg = NonFocusColor(p.FG, semantic, pal)
		}
		bg = pal.SurfaceHi
		if !p.BG.IsDefault() && !p.Muted {
			bg = NonFocusColor(p.BG, pal.SurfaceHi, pal)
		}
		return fg, bg, attrs
	default: // VariantBadge
		fg = pal.Bg
		if !p.FG.IsDefault() && !p.Muted {
			fg = NonFocusColor(p.FG, pal.Bg, pal)
		}
		bg = semantic
		return fg, bg, attrs
	}
}

// Draw paints a single pill at (x, y) within [x, maxX), registers p.Hit when p.Hit.Kind != "",
// and returns the column immediately after the painted pill (or x if nothing was drawn).
func Draw(s *screen.Screen, x, y, maxX int, p Pill, st Style, pal screen.Palette) int {
	if s == nil || x >= maxX {
		return x
	}
	text := FormatText(p, st)
	if text == "" {
		return x
	}
	rem := maxX - x
	w := runewidth.StringWidth(text)
	fg, bg, attrs := ResolveColors(p, st, pal)

	var endX int
	if w <= rem {
		endX = s.DrawText(x, y, rem, text, fg, bg, attrs)
	} else if st.AllowTruncate || st.Variant == VariantInline {
		endX = s.DrawTruncated(x, y, rem, text, fg, bg, attrs)
	} else {
		return x
	}

	if endX > x && p.Hit.Kind != "" {
		zone := p.Hit
		zone.Rect = screen.Rect{X: x, Y: y, W: endX - x, H: 1}
		s.AddHit(zone)
	}
	return endX
}

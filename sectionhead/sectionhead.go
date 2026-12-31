// Package sectionhead renders reusable, theme-aware section headers with vertical
// and horizontal breathing room, semantic tones, and strict pal.Focus exclusivity.
package sectionhead

import (
	"strings"

	"github.com/mattn/go-runewidth"
	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/screen"
)

// Variant selects the spacing and decoration style of a section header.
type Variant string

const (
	// VariantRoomy is the default spacious section header with vertical breathing
	// rows above and below and horizontal padding on both edges.
	VariantRoomy Variant = "roomy"
	// VariantCompact is a single-row section header with subtle horizontal edge
	// padding for dense lists or short viewports.
	VariantCompact Variant = "compact"
	// VariantRule adds a top breathing row, horizontal edge padding, and a subtle
	// horizontal hairline bridging the left label and right metadata.
	VariantRule Variant = "rule"
)

const (
	defaultRoomyPadTop    = 1
	defaultRoomyPadBottom = 1
	defaultRoomyPadX      = 2

	defaultCompactPadTop    = 0
	defaultCompactPadBottom = 0
	defaultCompactPadX      = 1

	defaultRulePadTop    = 1
	defaultRulePadBottom = 0
	defaultRulePadX      = 2
)

// Header describes a theme-aware section header value object.
type Header struct {
	Glyph        string   // optional leading glyph (e.g. "▸" or "◆")
	Title        string   // bold primary header label
	Subtitle     string   // optional muted secondary text (e.g. "minor.turn · ◆ Record")
	Right        string   // optional right-aligned metadata/count text (e.g. "THIS RECORD · 4")
	Variant      Variant  // "" / VariantRoomy (default), VariantCompact, or VariantRule
	Tone         string   // semantic palette tone for glyph/title (default "cyan")
	SubtitleTone string   // semantic palette tone for Subtitle (default "muted")
	RightTone    string   // semantic palette tone for Right (default "muted")
	RuleTone     string   // optional semantic palette tone for VariantRule hairline (default "border")
	BG           vt.Color // container background (defaults to pal.Bg / pal.Surface when default)
	BandBG       vt.Color // optional tinted background for the header text row only
	PadX         int      // horizontal edge padding (>0 override, <0 forces 0, 0 inherits variant default)
	PadTop       int      // top blank rows (>0 override, <0 forces 0, 0 inherits variant default)
	PadBottom    int      // bottom blank rows (>0 override, <0 forces 0, 0 inherits variant default)
	OmitTop      bool     // when true, suppresses top breathing rows (padTop = 0)
}

// ParseVariant normalizes a string variant name to a known Variant, defaulting to VariantRoomy.
func ParseVariant(s string) Variant {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case string(VariantCompact):
		return VariantCompact
	case string(VariantRule):
		return VariantRule
	default:
		return VariantRoomy
	}
}

// Metrics resolves the effective (padTop, padBottom, padX) spacing for h after
// applying variant defaults, explicit positive/negative overrides, and OmitTop.
func Metrics(h Header) (padTop, padBottom, padX int) {
	switch ParseVariant(string(h.Variant)) {
	case VariantCompact:
		padTop, padBottom, padX = defaultCompactPadTop, defaultCompactPadBottom, defaultCompactPadX
	case VariantRule:
		padTop, padBottom, padX = defaultRulePadTop, defaultRulePadBottom, defaultRulePadX
	default:
		padTop, padBottom, padX = defaultRoomyPadTop, defaultRoomyPadBottom, defaultRoomyPadX
	}
	padTop = resolvePad(h.PadTop, padTop)
	padBottom = resolvePad(h.PadBottom, padBottom)
	padX = resolvePad(h.PadX, padX)
	if h.OmitTop {
		padTop = 0
	}
	return padTop, padBottom, padX
}

// Height returns the exact total number of terminal rows consumed by h (padTop + 1 + padBottom).
func Height(h Header) int {
	padTop, padBottom, _ := Metrics(h)
	return padTop + 1 + padBottom
}

// Draw paints h inside r (clipped to min(r.H, Height(h)) rows), fills the region
// cleanly with BG, paints the text row at r.Y+padTop with horizontal whitespace on
// both left and right edges, never uses pal.Focus, and returns r.Y + rowsDrawn.
func Draw(scr *screen.Screen, pal screen.Palette, r screen.Rect, h Header) int {
	if scr == nil || r.W <= 0 || r.H <= 0 {
		return r.Y
	}

	variant := ParseVariant(string(h.Variant))
	padTop, padBottom, padX := Metrics(h)
	totalH := padTop + 1 + padBottom
	rowsDrawn := min(r.H, totalH)

	bg := resolveBG(h.BG, pal)
	rowBG := bg
	if !h.BandBG.IsDefault() {
		rowBG = nonFocusColor(h.BandBG, bg, pal)
	}

	titleFG := resolveTone(h.Tone, pal.Cyan, pal)
	subFG := resolveTone(h.SubtitleTone, pal.Muted, pal)
	rightFG := resolveTone(h.RightTone, pal.Muted, pal)
	ruleDefault := pal.Border
	if ruleDefault.IsDefault() || ruleDefault == rowBG {
		ruleDefault = pal.Muted
	}
	ruleFG := resolveTone(h.RuleTone, ruleDefault, pal)

	scr.FillRect(screen.Rect{X: r.X, Y: r.Y, W: r.W, H: rowsDrawn}, ' ', subFG, bg, 0)

	textY := r.Y + padTop
	if textY >= r.Y+rowsDrawn {
		return r.Y + rowsDrawn
	}
	if !h.BandBG.IsDefault() {
		scr.FillRect(screen.Rect{X: r.X, Y: textY, W: r.W, H: 1}, ' ', titleFG, rowBG, 0)
	}

	effPadX := max(0, min(padX, (r.W-1)/2))
	innerLeft := r.X + effPadX
	innerRight := r.X + r.W - effPadX
	innerW := innerRight - innerLeft
	if innerW <= 0 {
		return r.Y + rowsDrawn
	}

	primary := formatPrimary(h.Glyph, h.Title)
	subtitle := strings.TrimSpace(h.Subtitle)
	right := strings.TrimSpace(h.Right)

	primaryW := runewidth.StringWidth(primary)
	subW := runewidth.StringWidth(subtitle)
	rightW := runewidth.StringWidth(right)

	leftEndX := innerLeft
	rightStartX := innerRight

	switch {
	case right == "":
		if primary != "" {
			leftEndX = scr.DrawText(innerLeft, textY, innerW, truncate(primary, innerW), titleFG, rowBG, vt.AttrBold)
		}
		if subtitle != "" {
			rem := innerRight - leftEndX
			leadGap := 0
			if leftEndX > innerLeft {
				leadGap = 2
				if rem <= 2 {
					leadGap = 1
				}
			}
			if avail := rem - leadGap; avail >= 2 || (avail == 1 && subW == 1) {
				leftEndX = scr.DrawText(leftEndX+leadGap, textY, avail, truncate(subtitle, avail), subFG, rowBG, 0)
			}
		}

	case primary == "":
		rightText := truncate(right, innerW)
		actualW := runewidth.StringWidth(rightText)
		rightStartX = innerRight - actualW
		scr.DrawText(rightStartX, textY, actualW, rightText, rightFG, rowBG, 0)

	case primaryW+1+rightW <= innerW:
		leftEndX = scr.DrawText(innerLeft, textY, primaryW, primary, titleFG, rowBG, vt.AttrBold)
		rightStartX = innerRight - rightW
		if subtitle != "" {
			gap := rightStartX - leftEndX
			leadGap := 2
			if gap <= 4 {
				leadGap = 1
			}
			tailGap := 1
			if variant == VariantRule && gap-leadGap-3 >= 4 {
				tailGap = 3
			} else if gap-leadGap-2 >= subW {
				tailGap = 2
			}
			if avail := gap - leadGap - tailGap; avail >= 2 || (avail == 1 && subW == 1) {
				leftEndX = scr.DrawText(leftEndX+leadGap, textY, avail, truncate(subtitle, avail), subFG, rowBG, 0)
			}
		}
		scr.DrawText(rightStartX, textY, rightW, right, rightFG, rowBG, 0)

	case innerW <= 3:
		leftEndX = scr.DrawText(innerLeft, textY, innerW, truncate(primary, innerW), titleFG, rowBG, vt.AttrBold)

	default:
		// Narrow width: preserve Title first and Right without overlap.
		avail := innerW - 1 // mandatory 1-cell gap between left and right
		var leftW, rightBudget int
		switch {
		case rightW <= avail/3:
			rightBudget = rightW
			leftW = avail - rightBudget
		case primaryW <= avail-(avail/3):
			leftW = primaryW
			rightBudget = avail - leftW
		default:
			rightBudget = max(1, avail/3)
			leftW = avail - rightBudget
		}
		leftEndX = scr.DrawText(innerLeft, textY, leftW, truncate(primary, leftW), titleFG, rowBG, vt.AttrBold)
		rightText := truncate(right, rightBudget)
		actualW := runewidth.StringWidth(rightText)
		rightStartX = innerRight - actualW
		scr.DrawText(rightStartX, textY, actualW, rightText, rightFG, rowBG, 0)
	}

	if variant == VariantRule {
		ruleStart := leftEndX
		if leftEndX > innerLeft {
			ruleStart++
		}
		ruleEnd := rightStartX
		if rightStartX < innerRight {
			ruleEnd--
		}
		for x := ruleStart; x < ruleEnd; x++ {
			scr.SetCell(x, textY, vt.Cell{Rune: '─', FG: ruleFG, BG: rowBG, Width: 1})
		}
	}

	return r.Y + rowsDrawn
}

func resolvePad(override, def int) int {
	if override > 0 {
		return override
	}
	if override < 0 {
		return 0
	}
	return def
}

func formatPrimary(glyph, title string) string {
	g := strings.TrimSpace(glyph)
	t := strings.TrimSpace(title)
	switch {
	case g != "" && t != "":
		return g + " " + t
	case g != "":
		return g
	default:
		return t
	}
}

func truncate(s string, maxW int) string {
	if maxW <= 0 {
		return ""
	}
	if runewidth.StringWidth(s) <= maxW {
		return s
	}
	if maxW == 1 {
		return "…"
	}
	return runewidth.Truncate(s, maxW, "…")
}

func resolveBG(bg vt.Color, pal screen.Palette) vt.Color {
	if bg.IsDefault() {
		bg = pal.Bg
		if bg.IsDefault() {
			bg = pal.Surface
		}
	}
	if !bg.IsDefault() && (bg == pal.Focus || bg == pal.FocusBg) {
		for _, cand := range []vt.Color{pal.Bg, pal.Surface, pal.SurfaceHi, vt.ColorDefault} {
			if cand != pal.Focus && cand != pal.FocusBg {
				return cand
			}
		}
		return vt.ColorDefault
	}
	return bg
}

func resolveTone(tone string, defaultColor vt.Color, pal screen.Palette) vt.Color {
	norm := strings.ToLower(strings.TrimSpace(tone))
	if norm == "" {
		return nonFocusColor(defaultColor, pal.Cyan, pal)
	}
	var c vt.Color
	switch norm {
	case "accent":
		c = pal.Accent
	case "text":
		c = pal.Text
	case "textdim", "text_dim", "dim":
		c = pal.TextDim
	case "muted":
		c = pal.Muted
	case "border":
		c = pal.Border
	case "surface":
		c = pal.Surface
	case "surfacehi", "surface_hi":
		c = pal.SurfaceHi
	default:
		c = pal.SemanticColor(norm)
	}
	return nonFocusColor(c, defaultColor, pal)
}

func nonFocusColor(preferred, fallback vt.Color, pal screen.Palette) vt.Color {
	if !preferred.IsDefault() && preferred != pal.Focus && preferred != pal.FocusBg {
		return preferred
	}
	for _, cand := range []vt.Color{fallback, pal.Cyan, pal.TextDim, pal.Muted, pal.Emerald, pal.Amber, pal.Blue, pal.Violet, pal.SurfaceHi} {
		if !cand.IsDefault() && cand != pal.Focus && cand != pal.FocusBg {
			return cand
		}
	}
	return vt.Indexed(8)
}

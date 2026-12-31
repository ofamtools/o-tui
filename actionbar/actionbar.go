// Package actionbar renders mouse-friendly contextual action bars with two interactive
// presentations — expanded clickable buttons (ModeButtons) and compact hoverable action dots
// paired with a ··· contextual menu trigger and designated hover readout area (ModeDots) —
// plus an optional compact context-usage meter pill.
//
// Hover highlights use non-Focus semantic contrast so pal.Focus stays exclusive to keyboard focus.
package actionbar

import (
	"fmt"
	"strings"

	"github.com/mattn/go-runewidth"
	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/pill"
	"ofam.dev/o-tui/screen"
)

// Mode selects how the mouse action bar presents contextual actions.
type Mode string

const (
	ModeOff     Mode = "off"
	ModeButtons Mode = "buttons"
	ModeDots    Mode = "dots"
)

// Hit zone kinds emitted by Draw when callers omit explicit Hit.Kind values.
const (
	HitKindAction     = "actionbar_action"
	HitKindMenu       = "actionbar_menu"
	HitKindModeToggle = "actionbar_mode"
	HitKindContext    = "actionbar_context"
)

// Item describes one contextual action rendered as either a button or a compact hoverable dot.
type Item struct {
	ID          string
	Label       string
	Description string
	Key         string
	Glyph       string
	Tone        string
	Hit         screen.HitZone
}

// HoverInfo describes what the pointer is currently hovering over for the designated readout area.
type HoverInfo struct {
	Glyph       string
	Label       string
	Description string
	Key         string
	Tone        string
}

// ContextMeter configures an optional right-aligned context-window fill gauge pill.
type ContextMeter struct {
	Label    string // prefix label (default "ctx")
	UsedText string // optional compact token ratio (e.g. "84k/200k")
	Percent  int    // 0..100
	WarnPct  int    // amber threshold (default 60)
	CritPct  int    // rose threshold (default 85)
	BarWidth int    // mini slanted bar segments (default 4)
	Hovered  bool
	Hit      screen.HitZone
}

// Style configures the actionbar presentation without hardcoded policy constants.
type Style struct {
	Scope             string
	RowBG             vt.Color
	MenuLabel         string // default "···"
	MenuHit           screen.HitZone
	MenuHovered       bool
	ModeToggleLabel   string
	ModeToggleHit     screen.HitZone
	ModeToggleHovered bool
	IdleHoverPrompt   string
	MaxDots           int // default 24
	MaxButtons        int // default 10
}

// ParseMode normalizes a setting string into ModeOff, ModeButtons, or ModeDots.
func ParseMode(raw string) Mode {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "buttons", "button", "full":
		return ModeButtons
	case "dots", "dot", "compact":
		return ModeDots
	default:
		return ModeOff
	}
}

// Draw paints the mouse action bar inside area (1-row horizontal strip), returning the ending X column.
func Draw(s *screen.Screen, area screen.Rect, mode Mode, items []Item, hoveredID string, hover HoverInfo, meter *ContextMeter, st Style, pal screen.Palette) int {
	if s == nil || area.W <= 0 || area.H <= 0 || mode == ModeOff {
		return area.X
	}
	bg := st.RowBG
	if bg.IsDefault() {
		bg = pal.Surface
	}
	maxDots := st.MaxDots
	if maxDots <= 0 {
		maxDots = 24
	}
	maxButtons := st.MaxButtons
	if maxButtons <= 0 {
		maxButtons = 10
	}
	menuLabel := strings.TrimSpace(st.MenuLabel)
	if menuLabel == "" {
		menuLabel = "···"
	}

	x := area.X
	y := area.Y
	right := area.X + area.W

	// 1. Right-align optional live agent context-usage meter so it stays anchored and scannable.
	if meter != nil && meter.Percent >= 0 {
		mw := MeasureContextMeter(*meter)
		if mw > 0 && right-mw > x+10 {
			right -= mw
			DrawContextMeter(s, right, y, right+mw, *meter, bg, pal)
			right-- // 1-cell breathing gap
		}
	}

	// 2. Leading ··· vast contextual menu trigger button.
	menuHit := st.MenuHit
	if menuHit.Kind == "" {
		menuHit = screen.HitZone{Scope: st.Scope, Kind: HitKindMenu, ID: "menu"}
	}
	x = pill.Draw(s, x, y, right, pill.Pill{
		Label:      menuLabel,
		Tone:       "violet",
		Emphasized: st.MenuHovered,
		Hit:        menuHit,
	}, pill.Style{Variant: pill.VariantButton, Bold: true, RowBG: bg}, pal)
	x++

	// 3. Optional 1-click mode toggle chip (Buttons <-> Dots).
	if st.ModeToggleLabel != "" && x < right-4 {
		modeHit := st.ModeToggleHit
		if modeHit.Kind == "" {
			modeHit = screen.HitZone{Scope: st.Scope, Kind: HitKindModeToggle, ID: string(mode)}
		}
		x = pill.Draw(s, x, y, right, pill.Pill{
			Label:      st.ModeToggleLabel,
			Tone:       "cyan",
			Emphasized: st.ModeToggleHovered,
			Hit:        modeHit,
		}, pill.Style{Variant: pill.VariantInline, RowBG: bg}, pal)
		x++
	}

	// Resolve hover info automatically from items when hoveredID matches an item.
	if hover.Label == "" && hoveredID != "" {
		for _, it := range items {
			if it.ID == hoveredID {
				hover = HoverInfo{
					Glyph:       it.Glyph,
					Label:       it.Label,
					Description: it.Description,
					Key:         it.Key,
					Tone:        it.Tone,
				}
				break
			}
		}
	}

	switch mode {
	case ModeDots:
		return drawDotsMode(s, x, y, right, items, hoveredID, hover, maxDots, bg, st, pal)
	case ModeButtons:
		return drawButtonsMode(s, x, y, right, items, hoveredID, hover, maxButtons, bg, st, pal)
	default:
		return x
	}
}

func drawDotsMode(s *screen.Screen, x, y, right int, items []Item, hoveredID string, hover HoverInfo, maxDots int, bg vt.Color, st Style, pal screen.Palette) int {
	if x >= right {
		return x
	}
	// Reserve room for the designated hover readout area when screen width allows.
	avail := right - x
	dotsLimit := avail
	if avail >= 36 {
		dotsLimit = min(avail/2, maxDots*2)
	}
	dotsRight := min(right, x+dotsLimit)

	drawn := 0
	for i, it := range items {
		if drawn >= maxDots || x >= dotsRight {
			break
		}
		glyph := strings.TrimSpace(it.Glyph)
		if glyph == "" {
			glyph = "●"
		}
		hit := it.Hit
		if hit.Kind == "" {
			hit = screen.HitZone{Scope: st.Scope, Kind: HitKindAction, ID: it.ID, Index: i}
		}
		tone := it.Tone
		if tone == "" {
			tone = "cyan"
		}
		isHovered := hoveredID != "" && it.ID == hoveredID
		end := pill.Draw(s, x, y, dotsRight, pill.Pill{
			Icon:       glyph,
			Tone:       tone,
			Emphasized: isHovered,
			Hit:        hit,
		}, pill.Style{Variant: pill.VariantCompact, RowBG: bg}, pal)
		if end == x {
			break
		}
		x = end
		if x < dotsRight {
			x++ // crisp 1-cell breathing space between dots
		}
		drawn++
	}

	// Designated Hover Readout Area directly beside the action dots.
	if x < right-4 {
		x = drawHoverReadout(s, x, y, right, hover, st.IdleHoverPrompt, bg, pal)
	}
	return x
}

func drawButtonsMode(s *screen.Screen, x, y, right int, items []Item, hoveredID string, hover HoverInfo, maxButtons int, bg vt.Color, st Style, pal screen.Palette) int {
	if x >= right {
		return x
	}
	// When hovering an item and there's generous room, reserve right side for its description readout.
	btnRight := right
	if hover.Label != "" && right-x >= 56 {
		btnRight = x + (right-x)*62/100
	}

	drawn := 0
	for i, it := range items {
		if drawn >= maxButtons || x >= btnRight-3 {
			break
		}
		hit := it.Hit
		if hit.Kind == "" {
			hit = screen.HitZone{Scope: st.Scope, Kind: HitKindAction, ID: it.ID, Index: i}
		}
		tone := it.Tone
		if tone == "" {
			tone = "cyan"
		}
		isHovered := hoveredID != "" && it.ID == hoveredID
		end := pill.Draw(s, x, y, btnRight, pill.Pill{
			Icon:       it.Glyph,
			Label:      it.Label,
			Tone:       tone,
			Emphasized: isHovered,
			Hit:        hit,
		}, pill.Style{Variant: pill.VariantInline, RowBG: bg, Bold: isHovered}, pal)
		if end == x {
			break
		}
		x = end + 1
		drawn++
	}

	if hover.Label != "" && x < right-6 {
		x = drawHoverReadout(s, x, y, right, hover, "", bg, pal)
	}
	return x
}

func drawHoverReadout(s *screen.Screen, x, y, right int, hover HoverInfo, idlePrompt string, bg vt.Color, pal screen.Palette) int {
	if x >= right-2 {
		return x
	}
	x = s.DrawText(x, y, right-x, "│ ", pal.Border, bg, 0)
	if hover.Label == "" {
		if idlePrompt != "" && x < right {
			return s.DrawTruncated(x, y, right-x, idlePrompt, pal.Muted, bg, vt.AttrItalic)
		}
		return x
	}
	fg := pill.NonFocusColor(pal.SemanticColor(hover.Tone), pal.Cyan, pal)
	if hover.Glyph != "" && x < right {
		x = s.DrawText(x, y, right-x, hover.Glyph+" ", fg, bg, vt.AttrBold)
	}
	if x < right {
		x = s.DrawTruncated(x, y, right-x, hover.Label, fg, bg, vt.AttrBold)
	}
	if hover.Description != "" && x < right-4 {
		x = s.DrawTruncated(x, y, right-x, " — "+hover.Description, pal.TextDim, bg, 0)
	}
	if hover.Key != "" && x < right-3 {
		x = s.DrawTruncated(x, y, right-x, " ["+hover.Key+"]", pal.Amber, bg, vt.AttrBold)
	}
	return x
}

// ContextMeterTone picks emerald / amber / rose for pct using caller thresholds.
func ContextMeterTone(pct, warnPct, critPct int) string {
	if warnPct <= 0 {
		warnPct = 60
	}
	if critPct <= 0 {
		critPct = 85
	}
	switch {
	case pct >= critPct:
		return "rose"
	case pct >= warnPct:
		return "amber"
	default:
		return "emerald"
	}
}

func formatContextMeterText(m ContextMeter) string {
	label := strings.TrimSpace(m.Label)
	if label == "" {
		label = "ctx"
	}
	pct := max(0, min(100, m.Percent))
	bw := m.BarWidth
	if bw <= 0 {
		bw = 4
	}
	filled := (pct * bw) / 100
	if pct > 0 && filled == 0 {
		filled = 1
	}
	bar := strings.Repeat("▰", filled) + strings.Repeat("▱", bw-filled)
	if m.UsedText != "" {
		return fmt.Sprintf("%s %d%% %s %s", label, pct, bar, m.UsedText)
	}
	return fmt.Sprintf("%s %d%% %s", label, pct, bar)
}

// MeasureContextMeter returns the terminal cell width of m when rendered via DrawContextMeter.
func MeasureContextMeter(m ContextMeter) int {
	if m.Percent < 0 {
		return 0
	}
	return runewidth.StringWidth(" " + formatContextMeterText(m) + " ")
}

// DrawContextMeter paints a color-coded, clickable, hoverable agent context-usage gauge pill.
func DrawContextMeter(s *screen.Screen, x, y, maxX int, m ContextMeter, bg vt.Color, pal screen.Palette) int {
	if s == nil || m.Percent < 0 || x >= maxX {
		return x
	}
	tone := ContextMeterTone(m.Percent, m.WarnPct, m.CritPct)
	hit := m.Hit
	if hit.Kind == "" {
		hit = screen.HitZone{Kind: HitKindContext, ID: "context"}
	}
	return pill.Draw(s, x, y, maxX, pill.Pill{
		Label:      formatContextMeterText(m),
		Tone:       tone,
		Emphasized: m.Hovered || m.Percent >= max(1, m.CritPct),
		Hit:        hit,
	}, pill.Style{Variant: pill.VariantInline, RowBG: bg, Bold: true}, pal)
}

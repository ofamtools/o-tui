// Package notice renders reusable top flash banners for forms, dropdowns, and pickers.
package notice

import (
	"strings"

	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/screen"
)

// Tone names supported by flash notices.
const (
	ToneRose    = "rose"
	ToneAmber   = "amber"
	ToneCyan    = "cyan"
	ToneEmerald = "emerald"
)

// Text formats msg with a tone-matched icon prefix, or returns "" when empty.
func Text(msg, tone string) string {
	msg = strings.TrimSpace(msg)
	if msg == "" {
		return ""
	}
	switch tone {
	case ToneRose:
		return " ⚠ " + msg + " "
	case ToneCyan:
		return " ◈ " + msg + " "
	case ToneEmerald:
		return " ✓ " + msg + " "
	default:
		return " ✦ " + msg + " "
	}
}

// Height reports how many terminal rows a notice banner occupies (0 or 1).
func Height(msg string) int {
	if strings.TrimSpace(msg) != "" {
		return 1
	}
	return 0
}

// Draw paints a 1-row high-contrast flash banner at (x, y) and returns the next Y coordinate.
func Draw(sc *screen.Screen, x, y, w int, msg, tone string, pal screen.Palette) int {
	label := Text(msg, tone)
	if label == "" || w <= 0 || sc == nil {
		return y
	}
	bg := pal.Amber
	switch tone {
	case ToneRose:
		bg = pal.Rose
	case ToneCyan:
		bg = pal.Cyan
	case ToneEmerald:
		bg = pal.Emerald
	}
	sc.FillRect(screen.Rect{X: x, Y: y, W: w, H: 1}, ' ', pal.Bg, bg, vt.AttrBold)
	sc.DrawTruncated(x, y, w, label, pal.Bg, bg, vt.AttrBold)
	return y + 1
}

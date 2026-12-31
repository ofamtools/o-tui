package composer

import (
	"fmt"
	"strings"

	"ofam.dev/o-edit/textedit"
	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/pill"
	"ofam.dev/o-tui/screen"
)

// ExpandMode controls when the composer expands beyond 1 compact line.
const (
	ExpandInsert = "insert" // stay 1 line in normal mode; expand only while Typing (default)
	ExpandFocus  = "focus"  // stay 1 line when unfocused; expand when focused (normal or insert)
	ExpandAlways = "always" // expand whenever content spans multiple lines (still 1 line if single-line/empty)
)

const defaultMaxVisibleLines = 6

// FooterPill describes one labeled status/selector pill rendered along the composer's bottom strip.
type FooterPill struct {
	Prefix   string         // leading key/label prefix drawn in the pill's color (e.g. "m Profile ")
	Value    string         // displayed value inside the badge
	Fallback string         // displayed when Value is empty
	Limit    int            // max runes for Value before truncation (0 = unlimited)
	Tone     string         // semantic color name (used when Color is default)
	Color    vt.Color       // explicit non-Focus color override
	Hit      screen.HitZone // optional clickable hit zone
}

// Info supplies display configuration, mode flags, inline pills, and footer pills for drawing Box.
type Info struct {
	Typing               bool
	Focused              bool   // normal-mode focus (used by ExpandFocus)
	Compact              bool   // force 1 line of text (e.g. while an overlay is open)
	ExpandMode           string // "insert" (default), "focus", or "always"
	DisableCompactFields bool   // opt-out: always expand regardless of ExpandMode
	DisableVisualLines   bool   // opt-out: readline operates on logical lines instead of visual lines
	Pills                Pills  // inline pill resolver (use DefaultPills() for @/path file pills)
	Placeholder          string // placeholder shown when empty
	Hint                 string // header hint text
	NormalBadge          string // mode badge text in normal mode (default "NORMAL")
	InsertBadge          string // mode badge text in insert mode (default "INSERT · FOCUSED")
	FooterPills          []FooterPill
	HideFooter           bool // omit the bottom pill row (box height becomes visLines + 3)
	MaxVisibleLines      int  // cap visible editor rows when expanded (default 6)
}

func shouldExpand(info Info) bool {
	if info.Compact {
		return false
	}
	if info.DisableCompactFields {
		return true
	}
	switch strings.ToLower(strings.TrimSpace(info.ExpandMode)) {
	case ExpandAlways:
		return true
	case ExpandFocus:
		return info.Focused || info.Typing
	default:
		return info.Typing
	}
}

func chromeRows(info Info) int {
	if info.HideFooter {
		return 3 // border top + header + border bottom
	}
	return 4 // border top + header + footer pills + border bottom
}

func maxVisLines(info Info) int {
	if info.MaxVisibleLines > 0 {
		return info.MaxVisibleLines
	}
	return defaultMaxVisibleLines
}

// Height is the box height in terminal rows for contentW columns under default settings.
func (b *Box) Height(contentW int, compact bool) int {
	_, _, _, vis := b.layout(contentW, compact)
	return vis + 4
}

// HeightFor is the box height in terminal rows for contentW columns under info's expansion rules.
func (b *Box) HeightFor(contentW int, info Info) int {
	_, _, _, vis, _ := b.layoutFor(contentW, info)
	return vis + chromeRows(info)
}

func (b *Box) layout(contentW int, compact bool) (wrapped []RichLine, curRow, curCol, visLines int) {
	textW := max(contentW-4, 16)
	b.buf.SetWrapWidth(textW)
	b.buf.SetWrapMode(textedit.WrapInput)
	b.buf.SetVisualLines(true)
	wrapped, curRow, curCol = WrapRichInput(b.buf.String(), b.buf.Cursor(), textW, DefaultPills())
	visLines = min(defaultMaxVisibleLines, max(1, len(wrapped)))
	if compact {
		visLines = 1
	}
	return wrapped, curRow, curCol, visLines
}

func (b *Box) layoutFor(contentW int, info Info) (wrapped []RichLine, curRow, curCol, visLines int, expanded bool) {
	textW := max(contentW-4, 16)
	b.buf.SetWrapWidth(textW)
	b.buf.SetWrapMode(textedit.WrapInput)
	b.buf.SetVisualLines(!info.DisableVisualLines)
	wrapped, curRow, curCol = WrapRichInput(b.buf.String(), b.buf.Cursor(), textW, info.Pills)
	expanded = shouldExpand(info)
	if !expanded {
		return wrapped, curRow, curCol, 1, false
	}
	visLines = min(maxVisLines(info), max(1, len(wrapped)))
	return wrapped, curRow, curCol, visLines, true
}

func compactPreview(text string) (first string, extra int) {
	norm := strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(norm, "\n")
	if len(lines) <= 1 {
		return norm, 0
	}
	return lines[0], len(lines) - 1
}

func drawCompactPreview(sc *screen.Screen, x, y, w int, first string, extra int, fg, badgeFG, bg vt.Color, attrs vt.Attr) {
	if sc == nil || w <= 0 {
		return
	}
	if extra <= 0 {
		sc.DrawTruncated(x, y, w, first, fg, bg, attrs)
		return
	}
	badge := fmt.Sprintf(" (+%dL)", extra)
	badgeRunes := len([]rune(badge))
	if w <= badgeRunes {
		sc.DrawTruncated(x, y, w, strings.TrimSpace(badge), badgeFG, bg, 0)
		return
	}
	firstMax := w - badgeRunes - 1
	head := "…"
	if firstMax > 0 && first != "" {
		runes := []rune(first)
		if len(runes) > firstMax {
			head = string(runes[:firstMax]) + "…"
		} else {
			head = first + "…"
		}
	}
	nx := sc.DrawText(x, y, w-badgeRunes, head, fg, bg, attrs)
	sc.DrawText(nx, y, max(0, x+w-nx), badge, badgeFG, bg, 0)
}

// Draw paints the composer at the top of area on sc using pal and returns the rows used.
func (b *Box) Draw(sc *screen.Screen, area screen.Rect, pal screen.Palette, info Info) int {
	if sc == nil || area.W < 4 {
		return 0
	}
	compText := b.buf.String()
	textW := max(area.W-4, 16)
	wrapped, curRow, curCol, visLines, expanded := b.layoutFor(area.W, info)

	compH := visLines + chromeRows(info)
	compRect := screen.Rect{X: area.X, Y: area.Y, W: area.W, H: compH}
	borderCol := pal.Border
	modeBadgeBG := pal.SurfaceHi
	modeBadgeFG := pal.Cyan
	modeLabel := info.NormalBadge
	if modeLabel == "" {
		modeLabel = "NORMAL"
	}
	if info.Typing {
		borderCol = pal.Focus
		modeBadgeBG = pal.Focus
		modeBadgeFG = pal.Bg
		modeLabel = info.InsertBadge
		if modeLabel == "" {
			modeLabel = "INSERT · FOCUSED"
		}
	}
	sc.DrawBox(compRect, borderCol, pal.Surface, true)
	hx := sc.DrawBadge(area.X+2, area.Y+1, area.X+area.W-2, modeLabel, modeBadgeFG, modeBadgeBG, true) + 1
	baseHint := info.Hint
	if baseHint == "" {
		baseHint = "enter send · shift+enter newline · ctrl+p history · ctrl+_ undo"
	}
	hintText := baseHint
	if compText != "" {
		hintText = fmt.Sprintf("%d chars · draft auto-saved · %s", len([]rune(compText)), baseHint)
	}
	sc.DrawTruncated(hx, area.Y+1, area.X+area.W-2-hx, hintText, pal.Muted, pal.Surface, 0)

	scrollRow := 0
	if curRow >= visLines {
		scrollRow = curRow - visLines + 1
	}
	if compText == "" {
		placeholder := info.Placeholder
		if placeholder == "" {
			placeholder = "compose prompt — i insert · enter sends"
		}
		sc.DrawTruncated(area.X+2, area.Y+2, textW, placeholder, pal.Muted, pal.Surface, vt.AttrItalic)
		if info.Typing {
			sc.SetCursor(area.X+2, area.Y+2, true)
		}
	} else if !expanded {
		DrawCompactRichLine(sc, area.X+2, area.Y+2, textW, compText, pal.Text, pal.Muted, pal.Surface, 0, pal, info.Pills)
		if info.Typing {
			sc.SetCursor(area.X+2+min(curCol, textW-1), area.Y+2, true)
		}
	} else {
		for row := 0; row < visLines; row++ {
			idx := scrollRow + row
			if idx >= len(wrapped) {
				break
			}
			if !info.Typing && row == visLines-1 && len(wrapped) > scrollRow+visLines {
				DrawCompactRichOverflow(sc, area.X+2, area.Y+2+row, textW, wrapped[idx], len(wrapped)-(scrollRow+visLines), pal.Text, pal.Muted, pal.Surface, 0, pal)
				continue
			}
			DrawRichLine(sc, area.X+2, area.Y+2+row, textW, wrapped[idx], pal.Text, pal.Surface, 0, pal)
		}
		if info.Typing {
			screenRow := area.Y + 2 + (curRow - scrollRow)
			screenCol := area.X + 2 + min(curCol, textW-1)
			sc.SetCursor(screenCol, screenRow, true)
		}
	}

	if !info.HideFooter && len(info.FooterPills) > 0 {
		pillsY := area.Y + 2 + visLines
		px, maxX := area.X+2, area.X+area.W-2
		for _, it := range info.FooterPills {
			if px >= maxX-2 {
				break
			}
			col := it.Color
			if col.IsDefault() {
				col = pal.SemanticColor(it.Tone)
			}
			col = pill.NonFocusColor(col, pal.Cyan, pal)
			if it.Prefix != "" {
				px = sc.DrawText(px, pillsY, max(0, maxX-px), it.Prefix, col, pal.Surface, vt.AttrBold)
				if px >= maxX {
					break
				}
			}
			val := truncateFooterValue(it.Value, it.Fallback, it.Limit)
			p := pill.Pill{
				Label: val,
				BG:    col,
				Hit:   it.Hit,
			}
			nx := pill.Draw(sc, px, pillsY, maxX, p, pill.Style{Variant: pill.VariantBadge, Bold: true}, pal)
			if nx > px {
				px = nx + 1
			}
		}
	}
	return compH
}

func truncateFooterValue(s, fallback string, limit int) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return fallback
	}
	if limit > 0 {
		return screen.Truncate(s, limit)
	}
	return s
}

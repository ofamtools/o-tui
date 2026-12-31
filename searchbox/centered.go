package searchbox

import (
	"strings"
	"unicode/utf8"

	"github.com/mattn/go-runewidth"
	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/screen"
)

const (
	defaultCenteredHeight      = 3
	defaultCenteredWidthPct    = 60
	defaultCenteredMinWidth    = 30
	defaultCenteredMaxWidth    = 68
	defaultCenteredNarrowBreak = 54
	defaultCenteredNarrowFloor = 22
)

// CenteredOpts configures DrawCentered for a centered 3-row rounded search bar.
type CenteredOpts struct {
	Query         string
	Caret         int  // rune offset inside Query when Focused; defaults to end of Query unless HasCaret is set
	HasCaret      bool // distinguishes explicit Caret == 0 from unset Caret
	Placeholder   string
	Icon          string // leading search icon (default "🔍")
	MatchBadge    string // optional right-interior count pill (e.g. "496" or "12 matches")
	MatchTone     string // optional semantic palette token for MatchBadge FG (e.g. "rose")
	ModePill      string // optional clickable filter-mode pill painted to the right of the box
	ModeTone      string // optional semantic palette token for ModePill BG (default "cyan")
	ActionPill    string // optional clickable action button beside the box (e.g. "+ New")
	ActionTone    string // optional semantic palette token for ActionPill BG (default "emerald")
	ActionHitKind string
	ActionHitID   string
	Focused       bool
	Filtered      bool
	Scope         string // hit-zone scope (e.g. "modal" or "page"; default "page")
	SearchHitKind string // hit-zone kind for the box (default "search")
	SearchHitID   string // hit-zone ID for the box (default "focus")
	ClearHitKind  string // hit-zone kind for the clear × button (default "search_clear")
	ClearHitID    string // hit-zone ID for the clear × button (default "clear")
	ModeHitKind   string // hit-zone kind for ModePill (default "filter_mode")
	ModeHitID     string // hit-zone ID for ModePill (default "cycle")
	WidthPct      int    // target width percentage of area.W (default 60)
	MinWidth      int    // minimum preferred width when area permits (default 30)
	MaxWidth      int    // maximum box width (default 68)
	BG            vt.Color
}

// CenteredLayout reports the rendered bounding rectangles of DrawCentered.
type CenteredLayout struct {
	Box        screen.Rect
	Height     int
	EndY       int
	ModeRect   screen.Rect
	ActionRect screen.Rect
}

// DrawCentered paints a centered 3-row rounded Google-style search bar inside area
// with optional match count badge, clear × button, filter mode pill, and side action button.
// pal.Focus is reserved exclusively for focused chrome and never used for unfocused or semantic elements.
func DrawCentered(scr *screen.Screen, pal screen.Palette, area screen.Rect, opts CenteredOpts) CenteredLayout {
	if scr == nil || area.W < 6 || area.H < defaultCenteredHeight {
		return CenteredLayout{EndY: area.Y}
	}

	widthPct := opts.WidthPct
	if widthPct <= 0 {
		widthPct = defaultCenteredWidthPct
	}
	minW := opts.MinWidth
	if minW <= 0 {
		minW = defaultCenteredMinWidth
	}
	maxW := opts.MaxWidth
	if maxW <= 0 {
		maxW = defaultCenteredMaxWidth
	}
	if maxW < minW {
		maxW = minW
	}

	bw := min(area.W, max(minW, min(maxW, (area.W*widthPct)/100)))
	if area.W < defaultCenteredNarrowBreak && opts.WidthPct <= 0 && opts.MinWidth <= 0 && opts.MaxWidth <= 0 {
		bw = min(area.W, max(defaultCenteredNarrowFloor, area.W-2))
	}
	bw = max(6, min(area.W, bw))
	bx := area.X + (area.W-bw)/2
	box := screen.Rect{X: bx, Y: area.Y, W: bw, H: defaultCenteredHeight}

	fillBG := opts.BG
	if fillBG.IsDefault() {
		fillBG = pal.Bg
	}

	scope := opts.Scope
	if scope == "" {
		scope = "page"
	}
	searchHitKind := opts.SearchHitKind
	if searchHitKind == "" {
		searchHitKind = "search"
	}
	searchHitID := opts.SearchHitID
	if searchHitID == "" {
		searchHitID = "focus"
	}
	clearHitKind := opts.ClearHitKind
	if clearHitKind == "" {
		clearHitKind = "search_clear"
	}
	clearHitID := opts.ClearHitID
	if clearHitID == "" {
		clearHitID = "clear"
	}
	modeHitKind := opts.ModeHitKind
	if modeHitKind == "" {
		modeHitKind = "filter_mode"
	}
	modeHitID := opts.ModeHitID
	if modeHitID == "" {
		modeHitID = "cycle"
	}
	actionHitKind := opts.ActionHitKind
	if actionHitKind == "" {
		actionHitKind = "action"
	}
	actionHitID := opts.ActionHitID
	if actionHitID == "" {
		actionHitID = "action"
	}

	activeFilter := opts.Filtered || strings.TrimSpace(opts.Query) != ""
	borderFG := centeredNonFocus(pal.Border, pal.Muted, pal)
	if opts.Focused {
		borderFG = pal.Focus
	} else if activeFilter {
		borderFG = centeredNonFocus(pal.Cyan, pal.Accent, pal)
	}

	scr.DrawCardBoxHit(box, borderFG, fillBG, true, screen.HitZone{
		Scope: scope,
		Kind:  searchHitKind,
		ID:    searchHitID,
	})

	cy := area.Y + 1
	lx := bx + 2
	rx := bx + bw - 2
	if bw < 10 {
		lx = bx + 1
		rx = bx + bw - 1
	}

	icon := opts.Icon
	if icon == "" {
		icon = "🔍"
	}
	iconW := runewidth.StringWidth(icon)
	tx := lx
	if iconW > 0 && rx-lx >= iconW+3 {
		iconFG := centeredNonFocus(pal.Muted, pal.TextDim, pal)
		if opts.Focused {
			iconFG = pal.Focus
		} else if activeFilter {
			iconFG = centeredNonFocus(pal.Cyan, pal.Accent, pal)
		}
		scr.DrawTruncated(lx, cy, iconW, icon, iconFG, fillBG, 0)
		tx = lx + iconW + 1
	}

	// Clickable clear `×` button when Query is non-empty.
	if opts.Query != "" && rx-tx >= 8 {
		rx -= 3
		clearFG := centeredNonFocus(pal.Rose, pal.Crimson, pal)
		scr.DrawTextHit(rx, cy, 3, " × ", clearFG, fillBG, vt.AttrBold, screen.HitZone{
			Scope: scope,
			Kind:  clearHitKind,
			ID:    clearHitID,
		})
		rx--
	}

	// Optional match count pill inside the right edge of the box.
	if opts.MatchBadge != "" {
		badgeW := runewidth.StringWidth(opts.MatchBadge) + 2
		if rx-tx >= badgeW+6 {
			rx -= badgeW
			badgeFG := centeredNonFocus(pal.Muted, pal.TextDim, pal)
			if opts.MatchTone != "" {
				badgeFG = centeredNonFocus(pal.SemanticColor(opts.MatchTone), pal.TextDim, pal)
			} else if activeFilter {
				badgeFG = centeredNonFocus(pal.TextDim, pal.Text, pal)
			}
			badgeBG := centeredNonFocus(pal.SurfaceHi, pal.Surface, pal)
			scr.DrawBadge(rx, cy, rx+badgeW, opts.MatchBadge, badgeFG, badgeBG, false)
			rx--
		}
	}

	// Query text or placeholder inside the remaining interior field.
	if fieldW := rx - tx; fieldW > 0 {
		if opts.Query == "" {
			if opts.Placeholder != "" {
				phFG := centeredNonFocus(pal.Muted, pal.TextDim, pal)
				scr.DrawTruncated(tx, cy, fieldW, opts.Placeholder, phFG, fillBG, vt.AttrItalic)
			}
			if opts.Focused {
				scr.SetCursor(tx, cy, true)
			}
		} else {
			runes := utf8.RuneCountInString(opts.Query)
			caret := runes
			if opts.HasCaret || opts.Caret > 0 {
				caret = max(0, min(opts.Caret, runes))
			}
			vis, visCur := screen.WindowLine(opts.Query, caret, fieldW)
			if fieldW == 1 {
				vis, visCur = opts.Query, 0
			}
			textFG := centeredNonFocus(pal.Text, pal.TextDim, pal)
			if opts.Focused {
				textFG = centeredNonFocus(pal.Amber, pal.Text, pal)
			}
			scr.DrawTruncated(tx, cy, fieldW, vis, textFG, fillBG, vt.AttrBold)
			if opts.Focused {
				scr.SetCursor(tx+min(visCur, max(0, fieldW-1)), cy, true)
			}
		}
	}

	layout := CenteredLayout{
		Box:    box,
		Height: defaultCenteredHeight,
		EndY:   area.Y + defaultCenteredHeight,
	}

	// Right-side pills (optional ModePill and ActionPill) when area has room.
	areaRight := area.X + area.W
	needed := 0
	if opts.ModePill != "" {
		needed += runewidth.StringWidth(opts.ModePill) + 2
	}
	if opts.ActionPill != "" {
		if needed > 0 {
			needed++
		}
		needed += runewidth.StringWidth(opts.ActionPill) + 2
	}
	sideX := bx + bw + 2
	if needed > 0 && sideX+needed > areaRight && bx+bw+1+needed <= areaRight {
		sideX = bx + bw + 1
	}

	pillFG := centeredNonFocus(pal.Bg, pal.Surface, pal)
	if opts.ModePill != "" {
		modeW := runewidth.StringWidth(opts.ModePill) + 2
		if sideX+modeW <= areaRight {
			modeBG := centeredNonFocus(pal.Cyan, pal.Accent, pal)
			if opts.ModeTone != "" {
				modeBG = centeredNonFocus(pal.SemanticColor(opts.ModeTone), pal.Cyan, pal)
			}
			endX := scr.DrawBadgeHit(sideX, cy, sideX+modeW, opts.ModePill, pillFG, modeBG, true, screen.HitZone{
				Scope: scope,
				Kind:  modeHitKind,
				ID:    modeHitID,
			})
			if endX > sideX {
				layout.ModeRect = screen.Rect{X: sideX, Y: cy, W: endX - sideX, H: 1}
				sideX = endX + 1
			}
		}
	}

	if opts.ActionPill != "" {
		actionW := runewidth.StringWidth(opts.ActionPill) + 2
		if sideX+actionW <= areaRight {
			actionBG := centeredNonFocus(pal.Emerald, pal.Cyan, pal)
			if opts.ActionTone != "" {
				actionBG = centeredNonFocus(pal.SemanticColor(opts.ActionTone), pal.Emerald, pal)
			}
			endX := scr.DrawBadgeHit(sideX, cy, sideX+actionW, opts.ActionPill, pillFG, actionBG, true, screen.HitZone{
				Scope: scope,
				Kind:  actionHitKind,
				ID:    actionHitID,
			})
			if endX > sideX {
				layout.ActionRect = screen.Rect{X: sideX, Y: cy, W: endX - sideX, H: 1}
			}
		}
	}

	return layout
}

func centeredNonFocus(preferred, fallback vt.Color, pal screen.Palette) vt.Color {
	if !preferred.IsDefault() && preferred != pal.Focus && preferred != pal.FocusBg {
		return preferred
	}
	for _, cand := range []vt.Color{fallback, pal.Cyan, pal.Amber, pal.Emerald, pal.TextDim, pal.Muted, pal.SurfaceHi} {
		if !cand.IsDefault() && cand != pal.Focus && cand != pal.FocusBg {
			return cand
		}
	}
	return vt.Indexed(8)
}

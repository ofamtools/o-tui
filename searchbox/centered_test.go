package searchbox

import (
	"testing"

	"ofam.dev/o-tui/screen"
)

func TestDrawCenteredLayoutCenteringAndHitZones(t *testing.T) {
	sc := screen.NewScreen(100, 10)
	pal := screen.DefaultPalette()
	sc.BeginFrame(pal.Bg)

	area := screen.Rect{X: 4, Y: 2, W: 92, H: 5}
	layout := DrawCentered(sc, pal, area, CenteredOpts{
		Query:         "lantern",
		Placeholder:   "Search items…",
		MatchBadge:    "12 matches",
		ModePill:      "fuzzy",
		ActionPill:    "+ New",
		ActionHitKind: "new_item",
		ActionHitID:   "create",
		Focused:       true,
		Filtered:      true,
		Scope:         "modal",
	})

	if layout.Height != 3 || layout.EndY != area.Y+3 {
		t.Fatalf("unexpected height/EndY: %+v", layout)
	}
	if layout.Box.H != 3 || layout.Box.Y != area.Y {
		t.Fatalf("unexpected box Y/H: %+v", layout.Box)
	}
	// 60% of 92 = 55, centered inside [4, 96).
	if layout.Box.W != 55 {
		t.Fatalf("box width = %d, want 55", layout.Box.W)
	}
	wantX := area.X + (area.W-layout.Box.W)/2
	if layout.Box.X != wantX {
		t.Fatalf("box X = %d, want %d", layout.Box.X, wantX)
	}
	if layout.Box.X < area.X || layout.Box.X+layout.Box.W > area.X+area.W {
		t.Fatalf("box %+v overflows area %+v", layout.Box, area)
	}

	// Rounded corners must use pal.Focus while focused.
	topLeft := sc.CellAt(layout.Box.X, layout.Box.Y)
	topRight := sc.CellAt(layout.Box.X+layout.Box.W-1, layout.Box.Y)
	botLeft := sc.CellAt(layout.Box.X, layout.Box.Y+2)
	botRight := sc.CellAt(layout.Box.X+layout.Box.W-1, layout.Box.Y+2)
	if topLeft.Rune != '╭' || topRight.Rune != '╮' || botLeft.Rune != '╰' || botRight.Rune != '╯' {
		t.Fatalf("expected rounded corners, got %q %q %q %q", topLeft.Rune, topRight.Rune, botLeft.Rune, botRight.Rune)
	}
	if topLeft.FG != pal.Focus || topRight.FG != pal.Focus || botLeft.FG != pal.Focus || botRight.FG != pal.Focus {
		t.Fatalf("focused border must use pal.Focus, got %v", topLeft.FG)
	}

	// Hardware cursor must be enabled inside the box on the center row.
	cx, cy, vis := sc.Cursor()
	if !vis || cy != layout.Box.Y+1 || cx <= layout.Box.X || cx >= layout.Box.X+layout.Box.W-1 {
		t.Fatalf("cursor (%d,%d,vis=%v) outside interior of %+v", cx, cy, vis, layout.Box)
	}

	// Hit zones: box ("search"), clear ("search_clear"), mode ("filter_mode"), action ("new_item").
	if z, ok := sc.HitAt(layout.Box.X+1, layout.Box.Y); !ok || z.Scope != "modal" || z.Kind != "search" {
		t.Fatalf("box border hit = (%+v, %v), want modal/search", z, ok)
	}
	clearZone, ok := sc.FindHit("modal", "search_clear", "clear", 0)
	if !ok {
		t.Fatal("expected clickable search_clear hit zone when Query != \"\"")
	}
	if z, ok := sc.HitAt(clearZone.Rect.X+1, clearZone.Rect.Y); !ok || z.Kind != "search_clear" {
		t.Fatalf("clicking × should prioritize search_clear over search box, got (%+v, %v)", z, ok)
	}

	if layout.ModeRect.W <= 0 {
		t.Fatalf("expected ModePill to render in wide area, got %+v", layout.ModeRect)
	}
	if z, ok := sc.HitAt(layout.ModeRect.X+1, layout.ModeRect.Y); !ok || z.Scope != "modal" || z.Kind != "filter_mode" {
		t.Fatalf("mode pill hit = (%+v, %v), want modal/filter_mode", z, ok)
	}

	if layout.ActionRect.W <= 0 {
		t.Fatalf("expected ActionPill to render in wide area, got %+v", layout.ActionRect)
	}
	if layout.ActionRect.X+layout.ActionRect.W > area.X+area.W {
		t.Fatalf("ActionRect %+v overflows area %+v", layout.ActionRect, area)
	}
	if z, ok := sc.HitAt(layout.ActionRect.X+1, layout.ActionRect.Y); !ok || z.Scope != "modal" || z.Kind != "new_item" || z.ID != "create" {
		t.Fatalf("action pill hit = (%+v, %v), want modal/new_item/create", z, ok)
	}

	// Semantic pills and clear button must NEVER use pal.Focus or pal.FocusBg even when Focused.
	for _, r := range []screen.Rect{clearZone.Rect, layout.ModeRect, layout.ActionRect} {
		for x := r.X; x < r.X+r.W; x++ {
			c := sc.CellAt(x, r.Y)
			if c.FG == pal.Focus || c.BG == pal.Focus || c.BG == pal.FocusBg {
				t.Fatalf("semantic element at (%d,%d) used forbidden Focus color: %+v", x, r.Y, c)
			}
		}
	}
}

func TestDrawCenteredFocusDisciplineIdleAndFilteredUnfocused(t *testing.T) {
	pal := screen.DefaultPalette()

	// 1. Idle (unfocused, unfiltered): border uses pal.Border, zero pal.Focus cells anywhere.
	sc := screen.NewScreen(90, 6)
	sc.BeginFrame(pal.Bg)
	area := screen.Rect{X: 0, Y: 0, W: 90, H: 4}
	idle := DrawCentered(sc, pal, area, CenteredOpts{
		Placeholder: "Search…",
		MatchBadge:  "496",
		ModePill:    "fuzzy",
		ActionPill:  "+ New",
		Focused:     false,
		Filtered:    false,
	})
	if got := sc.CellAt(idle.Box.X, idle.Box.Y).FG; got != pal.Border {
		t.Fatalf("idle border FG = %v, want pal.Border", got)
	}
	if _, ok := sc.FindHit("page", "search_clear", "clear", 0); ok {
		t.Fatal("idle empty query must not register search_clear hit zone")
	}
	assertNoFocusCells(t, sc, area, pal, "idle")

	// 2. Filtered & unfocused: border uses pal.Cyan, zero pal.Focus cells anywhere.
	sc.BeginFrame(pal.Bg)
	filtered := DrawCentered(sc, pal, area, CenteredOpts{
		Query:      "abc",
		MatchBadge: "3 matches",
		ModePill:   "regex",
		ActionPill: "+ New",
		Focused:    false,
		Filtered:   true,
	})
	if got := sc.CellAt(filtered.Box.X, filtered.Box.Y).FG; got != pal.Cyan {
		t.Fatalf("filtered unfocused border FG = %v, want pal.Cyan", got)
	}
	assertNoFocusCells(t, sc, area, pal, "filtered unfocused")
}

func TestDrawCenteredWideAndNarrowClamping(t *testing.T) {
	pal := screen.DefaultPalette()

	// Very wide area: box clamps to MaxWidth (68 default) and stays centered.
	wideScr := screen.NewScreen(200, 6)
	wideScr.BeginFrame(pal.Bg)
	wideArea := screen.Rect{X: 0, Y: 0, W: 200, H: 4}
	wide := DrawCentered(wideScr, pal, wideArea, CenteredOpts{
		Query:      "test",
		MatchBadge: "9",
		ActionPill: "+ New",
	})
	if wide.Box.W != 68 {
		t.Fatalf("wide box W = %d, want clamped 68", wide.Box.W)
	}
	if wide.Box.X != (200-68)/2 {
		t.Fatalf("wide box X = %d, want %d", wide.Box.X, (200-68)/2)
	}

	// Narrow areas: never overflow area, even down to tiny widths.
	for _, w := range []int{50, 32, 24, 16, 10, 6} {
		sc := screen.NewScreen(w+4, 6)
		sc.BeginFrame(pal.Bg)
		area := screen.Rect{X: 2, Y: 1, W: w, H: 3}
		l := DrawCentered(sc, pal, area, CenteredOpts{
			Query:       "long query text that exceeds narrow widths",
			Placeholder: "Search…",
			MatchBadge:  "120 matches",
			ModePill:    "fuzzy",
			ActionPill:  "+ New",
			Focused:     true,
		})
		if l.Height != 3 || l.EndY != area.Y+3 {
			t.Fatalf("w=%d: unexpected height/EndY %+v", w, l)
		}
		if l.Box.X < area.X || l.Box.X+l.Box.W > area.X+area.W {
			t.Fatalf("w=%d: box %+v overflows area %+v", w, l.Box, area)
		}
		if l.ActionRect.W > 0 && l.ActionRect.X+l.ActionRect.W > area.X+area.W {
			t.Fatalf("w=%d: action %+v overflows area %+v", w, l.ActionRect, area)
		}
		// Right border cell must stay intact as '│'.
		if r := sc.CellAt(l.Box.X+l.Box.W-1, l.Box.Y+1).Rune; r != '│' {
			t.Fatalf("w=%d: right border overwritten with %q", w, r)
		}
	}

	// Too small (H < 3 or W < 6): renders nothing cleanly.
	tiny := screen.NewScreen(20, 5)
	tiny.BeginFrame(pal.Bg)
	if l := DrawCentered(tiny, pal, screen.Rect{X: 0, Y: 1, W: 20, H: 2}, CenteredOpts{}); l.Height != 0 || l.EndY != 1 {
		t.Fatalf("H<3 should not render, got %+v", l)
	}
	if l := DrawCentered(tiny, pal, screen.Rect{X: 0, Y: 1, W: 5, H: 3}, CenteredOpts{}); l.Height != 0 || l.EndY != 1 {
		t.Fatalf("W<6 should not render, got %+v", l)
	}
}

func assertNoFocusCells(t *testing.T, sc *screen.Screen, area screen.Rect, pal screen.Palette, label string) {
	t.Helper()
	for y := area.Y; y < area.Y+area.H; y++ {
		for x := area.X; x < area.X+area.W; x++ {
			c := sc.CellAt(x, y)
			if c.FG == pal.Focus || c.BG == pal.Focus || c.BG == pal.FocusBg {
				t.Fatalf("%s: cell (%d,%d) used forbidden Focus color: %+v", label, x, y, c)
			}
		}
	}
}

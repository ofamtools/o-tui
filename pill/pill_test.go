package pill

import (
	"slices"
	"strings"
	"testing"

	"github.com/mattn/go-runewidth"
	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/screen"
)

func rowText(s *screen.Screen, y, w int) string {
	var b strings.Builder
	for x := range w {
		if r := s.CellAt(x, y).Rune; r != 0 {
			b.WriteRune(r)
		}
	}
	return strings.TrimRight(b.String(), " ")
}

func TestDrawVariantsFocusAndHitZone(t *testing.T) {
	pal := screen.DefaultPalette()
	sc := screen.NewScreen(60, 6)
	sc.BeginFrame(pal.Bg)

	p := Pill{
		Label: "Deploy",
		Icon:  "◆",
		Tone:  "cyan",
		Hit:   screen.HitZone{Scope: "page", Kind: "chip", ID: "deploy", Index: 2},
	}
	st := Style{Variant: VariantBadge, Bold: true}
	if got := Measure(p, st); got != runewidth.StringWidth(" ◆ Deploy ") {
		t.Fatalf("Measure = %d, want %d", got, runewidth.StringWidth(" ◆ Deploy "))
	}
	end := Draw(sc, 2, 0, 50, p, st, pal)
	if end != 2+Measure(p, st) {
		t.Fatalf("endX = %d, want %d", end, 2+Measure(p, st))
	}
	hit, ok := sc.HitAt(4, 0)
	if !ok || hit.Kind != "chip" || hit.ID != "deploy" || hit.Index != 2 {
		t.Fatalf("hit = %+v (ok=%v)", hit, ok)
	}
	// Unfocused badge must never use pal.Focus.
	cell := sc.CellAt(4, 0)
	if cell.BG == pal.Focus || cell.FG == pal.Focus || cell.BG == pal.FocusBg {
		t.Fatalf("unfocused pill used focus color: %+v", cell)
	}

	// Focused pill uses pal.Focus exclusively.
	p.Focused = true
	Draw(sc, 2, 1, 50, p, Style{Variant: VariantButton}, pal)
	fcell := sc.CellAt(4, 1)
	if fcell.BG != pal.Focus || fcell.FG != pal.Bg || fcell.Attrs&vt.AttrBold == 0 {
		t.Fatalf("focused pill cell = %+v, want Bg on Focus bold", fcell)
	}

	// Truncation with MaxWidth.
	longPill := Pill{Label: "VeryLongLabelHere", MaxWidth: 8, Tone: "amber"}
	if got := FormatText(longPill, Style{Variant: VariantInline, Brackets: true}); got != "[VeryLon…]" {
		t.Fatalf("truncated inline = %q, want %q", got, "[VeryLon…]")
	}

	// Compact & Block variants.
	Draw(sc, 0, 2, 10, Pill{Icon: "⊞", Tone: "emerald", Emphasized: true}, Style{Variant: VariantCompact, RowBG: pal.Bg}, pal)
	if c := sc.CellAt(0, 2); c.Rune != '⊞' || c.BG != pal.Emerald || c.FG != pal.Bg {
		t.Fatalf("emphasized compact cell = %+v", c)
	}
	endB := Draw(sc, 0, 3, 10, Pill{Icon: "⌥", Tone: "pink"}, Style{Variant: VariantBlock}, pal)
	if endB != 3 || rowText(sc, 3, 10) != " ⌥" {
		t.Fatalf("block end=%d row=%q", endB, rowText(sc, 3, 10))
	}
}

func TestDrawStripWindowingAndOverflow(t *testing.T) {
	pal := screen.DefaultPalette()
	pills := []Pill{
		{Label: "One", Tone: "cyan", Hit: screen.HitZone{Scope: "page", Kind: "item", ID: "1", Index: 0}},
		{Label: "Two", Tone: "amber", Hit: screen.HitZone{Scope: "page", Kind: "item", ID: "2", Index: 1}},
		{Label: "Three", Tone: "emerald", Hit: screen.HitZone{Scope: "page", Kind: "item", ID: "3", Index: 2}},
		{Label: "Four", Tone: "violet", Hit: screen.HitZone{Scope: "page", Kind: "item", ID: "4", Index: 3}},
	}
	st := Style{Variant: VariantBadge, RowBG: pal.Bg}

	sc := screen.NewScreen(40, 2)
	sc.BeginFrame(pal.Bg)
	_, drawn := DrawStrip(sc, 0, 0, 18, pills, st, StripOptions{MaxItems: 2, FocusIdx: 2}, pal)
	if drawn != 2 {
		t.Fatalf("drawn = %d, want 2", drawn)
	}
	row := rowText(sc, 0, 40)
	if !strings.Contains(row, "‹ ") || !strings.Contains(row, "Three") || !strings.Contains(row, "+1") {
		t.Fatalf("windowed strip row = %q, want scroll left + Three + overflow +1", row)
	}
	// Verify focused pill ("Three") got pal.Focus background.
	foundFocus := false
	for x := range 40 {
		if sc.CellAt(x, 0).BG == pal.Focus {
			foundFocus = true
			break
		}
	}
	if !foundFocus {
		t.Fatalf("focused pill in strip did not receive pal.Focus: %q", row)
	}
}

func TestDrawWrappedGrid(t *testing.T) {
	pal := screen.DefaultPalette()
	pills := []Pill{
		{Label: "g a", Tone: "cyan", Hit: screen.HitZone{Scope: "page", Kind: "key", ID: "g a", Index: 0}},
		{Label: "g b", Tone: "cyan", Hit: screen.HitZone{Scope: "page", Kind: "key", ID: "g b", Index: 1}},
		{Label: "g c", Tone: "cyan", Hit: screen.HitZone{Scope: "page", Kind: "key", ID: "g c", Index: 2}},
		{Label: "g d", Tone: "cyan", Hit: screen.HitZone{Scope: "page", Kind: "key", ID: "g d", Index: 3}},
	}
	st := Style{Variant: VariantBadge, RowBG: pal.Surface}
	if need := MeasureWrapped(pills, 12, st); need != 2 {
		t.Fatalf("MeasureWrapped = %d, want 2", need)
	}

	sc := screen.NewScreen(20, 4)
	sc.BeginFrame(pal.Surface)
	rows, drawn := DrawWrapped(sc, screen.Rect{X: 1, Y: 1, W: 12, H: 3}, pills, st, pal)
	if rows != 2 || drawn != 4 {
		t.Fatalf("DrawWrapped rows=%d drawn=%d, want 2, 4", rows, drawn)
	}
	// Hit zones on both rows.
	if z, ok := sc.HitAt(2, 1); !ok || z.ID != "g a" {
		t.Fatalf("row 1 hit = %+v (%v)", z, ok)
	}
	if z, ok := sc.HitAt(2, 2); !ok || z.ID != "g c" {
		t.Fatalf("row 2 hit = %+v (%v)", z, ok)
	}
}

func TestInlineCarryAndHitZones(t *testing.T) {
	pal := screen.DefaultPalette()
	marked := "a " + EncodeInline(0, false, "◆ Fix login") + " b"
	if !HasInline(marked) {
		t.Fatal("HasInline should be true")
	}
	if StripInline(marked) != "a ◆ Fix login b" {
		t.Fatalf("StripInline = %q", StripInline(marked))
	}
	if runewidth.StringWidth(marked) != runewidth.StringWidth("a ◆ Fix login b") {
		t.Fatalf("inline markers must have zero display width")
	}

	lines, _, _ := screen.WrapCells(marked, 0, 10)
	lines = CarryInline(lines)
	sc := screen.NewScreen(20, len(lines))
	look := InlineLook{
		FG: pal.Text,
		BG: pal.Bg,
		Resolve: func(index int, alt bool, label string, p screen.Palette) (vt.Color, vt.Color, vt.Attr, screen.HitZone) {
			return p.Cyan, p.SurfaceHi, vt.AttrBold | vt.AttrUnderline, screen.HitZone{Scope: "page", Kind: "ref", ID: "id-0"}
		},
	}
	for y, l := range lines {
		DrawInline(sc, 0, y, 10, l, look, pal)
	}
	for y := range len(lines) {
		hit := slices.ContainsFunc(sc.HitsAt(3, y), func(z screen.HitZone) bool { return z.Kind == "ref" && z.ID == "id-0" })
		if !hit {
			t.Errorf("expected ref hit on wrapped line %d (%q)", y, rowText(sc, y, 20))
		}
	}
}

func TestFindFileTokensAndShortName(t *testing.T) {
	raw := "email a@b.com @/tmp/20261224-165439-a1b2c3d4-diagram.png and @~/notes/clipboard-20261224-165439-a1b2c3d4.png"
	toks := FindFileTokens(raw)
	if len(toks) != 2 {
		t.Fatalf("len(toks) = %d, want 2: %+v", len(toks), toks)
	}
	if toks[0].Label != "📎 diagram.png" {
		t.Fatalf("toks[0].Label = %q, want %q", toks[0].Label, "📎 diagram.png")
	}
	if toks[1].Label != "📎 clipboard-a1b2c3d4.png" {
		t.Fatalf("toks[1].Label = %q, want %q", toks[1].Label, "📎 clipboard-a1b2c3d4.png")
	}
}

func TestAccentColorsNeverUseFocus(t *testing.T) {
	pal := screen.DefaultPalette()
	pal.Cyan = pal.Focus
	fg, bg := AccentColors(pal)
	if fg == pal.Focus || bg == pal.Focus || bg == pal.FocusBg {
		t.Fatalf("AccentColors collided with Focus: fg=%v bg=%v", fg, bg)
	}
}

func TestDrawWrappedOverflowAndSingleCellGlyph(t *testing.T) {
	pal := screen.DefaultPalette()
	if SingleCellGlyph("  ") != ' ' {
		t.Fatalf("empty glyph = %q", SingleCellGlyph("  "))
	}
	if SingleCellGlyph("🚀") != '•' {
		t.Fatalf("wide emoji glyph = %q, want •", SingleCellGlyph("🚀"))
	}
	pills := []Pill{
		{Label: "alpha", Tone: "cyan"},
		{Label: "beta", Tone: "amber"},
		{Label: "gamma", Tone: "emerald"},
		{Label: "delta", Tone: "violet"},
	}
	sc := screen.NewScreen(20, 2)
	sc.BeginFrame(pal.Surface)
	rows, drawn := DrawWrapped(sc, screen.Rect{X: 0, Y: 0, W: 17, H: 1}, pills, Style{Variant: VariantBadge, RowBG: pal.Surface}, pal)
	if rows != 1 || drawn >= len(pills) {
		t.Fatalf("constrained DrawWrapped rows=%d drawn=%d", rows, drawn)
	}
	if r := rowText(sc, 0, 20); !strings.Contains(r, "+2") {
		t.Fatalf("expected +2 overflow indicator in single-row wrapped grid, got %q", r)
	}
}

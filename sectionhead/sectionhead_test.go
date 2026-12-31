package sectionhead

import (
	"strings"
	"testing"

	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/screen"
)

func rowString(scr *screen.Screen, x0, y, w int) string {
	var b strings.Builder
	for x := x0; x < x0+w; x++ {
		c := scr.CellAt(x, y)
		if c.Width == 0 {
			continue
		}
		if c.Rune == 0 {
			b.WriteByte(' ')
		} else {
			b.WriteRune(c.Rune)
		}
	}
	return b.String()
}

func assertNoFocusColor(t *testing.T, scr *screen.Screen, pal screen.Palette, r screen.Rect) {
	t.Helper()
	for y := r.Y; y < r.Y+r.H; y++ {
		for x := r.X; x < r.X+r.W; x++ {
			c := scr.CellAt(x, y)
			if c.FG == pal.Focus || c.FG == pal.FocusBg || c.BG == pal.Focus || c.BG == pal.FocusBg {
				t.Fatalf("cell (%d,%d) used focus color: %+v (Focus=%v FocusBg=%v)", x, y, c, pal.Focus, pal.FocusBg)
			}
		}
	}
}

func TestParseVariantAndMetrics(t *testing.T) {
	tests := []struct {
		in   string
		want Variant
	}{
		{"", VariantRoomy},
		{"roomy", VariantRoomy},
		{" ROOMY ", VariantRoomy},
		{"compact", VariantCompact},
		{"Compact", VariantCompact},
		{"rule", VariantRule},
		{"RULE", VariantRule},
		{"unknown", VariantRoomy},
	}
	for _, tc := range tests {
		if got := ParseVariant(tc.in); got != tc.want {
			t.Errorf("ParseVariant(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	if pt, pb, px := Metrics(Header{}); pt != 1 || pb != 1 || px != 2 {
		t.Fatalf("default Metrics = (%d,%d,%d), want (1,1,2)", pt, pb, px)
	}
	if h := Height(Header{}); h != 3 {
		t.Fatalf("default Height = %d, want 3", h)
	}
	if pt, pb, px := Metrics(Header{Variant: VariantCompact}); pt != 0 || pb != 0 || px != 1 {
		t.Fatalf("compact Metrics = (%d,%d,%d), want (0,0,1)", pt, pb, px)
	}
	if h := Height(Header{Variant: VariantCompact}); h != 1 {
		t.Fatalf("compact Height = %d, want 1", h)
	}
	if pt, pb, px := Metrics(Header{Variant: VariantRule}); pt != 1 || pb != 0 || px != 2 {
		t.Fatalf("rule Metrics = (%d,%d,%d), want (1,0,2)", pt, pb, px)
	}
	if h := Height(Header{Variant: VariantRule}); h != 2 {
		t.Fatalf("rule Height = %d, want 2", h)
	}

	// Explicit overrides: >0 overrides, -1 forces 0, OmitTop forces padTop=0.
	if pt, pb, px := Metrics(Header{PadTop: 2, PadBottom: -1, PadX: 4}); pt != 2 || pb != 0 || px != 4 {
		t.Fatalf("override Metrics = (%d,%d,%d), want (2,0,4)", pt, pb, px)
	}
	if pt, pb, px := Metrics(Header{PadTop: 2, OmitTop: true, PadX: -1}); pt != 0 || pb != 1 || px != 0 {
		t.Fatalf("OmitTop Metrics = (%d,%d,%d), want (0,1,0)", pt, pb, px)
	}
}

func TestDrawRoomyDefaultPadding(t *testing.T) {
	pal := screen.DefaultPalette()
	scr := screen.NewScreen(60, 10)
	scr.BeginFrame(pal.Bg)

	h := Header{
		Glyph:    "▸",
		Title:    "ACTIONS",
		Subtitle: "minor.turn · ◆ Record",
		Right:    "THIS RECORD · 4",
		BG:       pal.Surface,
	}
	r := screen.Rect{X: 2, Y: 1, W: 56, H: 6}
	nextY := Draw(scr, pal, r, h)
	if wantY := r.Y + Height(h); nextY != wantY {
		t.Fatalf("nextY = %d, want %d (Height=%d)", nextY, wantY, Height(h))
	}

	// Row above (r.Y) and row below (r.Y+2) must be completely blank with container BG.
	topRow := rowString(scr, r.X, r.Y, r.W)
	botRow := rowString(scr, r.X, r.Y+2, r.W)
	if strings.TrimSpace(topRow) != "" {
		t.Fatalf("top breathing row not blank: %q", topRow)
	}
	if strings.TrimSpace(botRow) != "" {
		t.Fatalf("bottom breathing row not blank: %q", botRow)
	}
	if c := scr.CellAt(r.X, r.Y); c.BG != pal.Surface {
		t.Fatalf("top row BG = %v, want %v", c.BG, pal.Surface)
	}
	if c := scr.CellAt(r.X, r.Y+2); c.BG != pal.Surface {
		t.Fatalf("bottom row BG = %v, want %v", c.BG, pal.Surface)
	}

	// Text row (r.Y+1) must have 2 blank cells on BOTH left and right edges.
	textRow := rowString(scr, r.X, r.Y+1, r.W)
	if !strings.HasPrefix(textRow, "  ▸ ACTIONS  minor.turn · ◆ Record") {
		t.Fatalf("textRow prefix mismatch: %q", textRow)
	}
	if !strings.HasSuffix(textRow, "THIS RECORD · 4  ") {
		t.Fatalf("textRow suffix mismatch (missing right PadX=2): %q", textRow)
	}

	// Verify glyph/title cell styling: bold + default Cyan tone.
	titleCell := scr.CellAt(r.X+2, r.Y+1)
	if titleCell.Rune != '▸' || titleCell.FG != pal.Cyan || titleCell.Attrs&vt.AttrBold == 0 {
		t.Fatalf("title cell = %+v, want bold Cyan '▸'", titleCell)
	}

	assertNoFocusColor(t, scr, pal, r)
}

func TestDrawCompactVariant(t *testing.T) {
	pal := screen.DefaultPalette()
	scr := screen.NewScreen(44, 5)
	scr.BeginFrame(pal.Bg)

	h := Header{
		Glyph:   "◆",
		Title:   "FIELDS",
		Right:   "8",
		Variant: VariantCompact,
		Tone:    "emerald",
		BG:      pal.Surface,
	}
	r := screen.Rect{X: 0, Y: 2, W: 44, H: 3}
	nextY := Draw(scr, pal, r, h)
	if nextY != r.Y+1 || Height(h) != 1 {
		t.Fatalf("compact nextY=%d Height=%d, want nextY=%d Height=1", nextY, Height(h), r.Y+1)
	}

	row := rowString(scr, r.X, r.Y, r.W)
	if !strings.HasPrefix(row, " ◆ FIELDS") {
		t.Fatalf("compact left padding/title mismatch: %q", row)
	}
	if !strings.HasSuffix(row, " 8 ") {
		t.Fatalf("compact right padding/right label mismatch: %q", row)
	}
	if c := scr.CellAt(1, r.Y); c.FG != pal.Emerald || c.Attrs&vt.AttrBold == 0 {
		t.Fatalf("compact emerald cell = %+v", c)
	}
	// Row below must remain untouched (still pal.Bg from BeginFrame).
	if c := scr.CellAt(0, r.Y+1); c.BG != pal.Bg {
		t.Fatalf("compact overwrote row below: BG=%v want=%v", c.BG, pal.Bg)
	}
	assertNoFocusColor(t, scr, pal, r)
}

func TestDrawRuleVariantHairlineWithoutCollision(t *testing.T) {
	pal := screen.DefaultPalette()
	scr := screen.NewScreen(60, 5)
	scr.BeginFrame(pal.Bg)

	h := Header{
		Glyph:    "▸",
		Title:    "NAVIGATION",
		Subtitle: "global",
		Right:    "12",
		Variant:  VariantRule,
		Tone:     "amber",
		BG:       pal.Surface,
	}
	r := screen.Rect{X: 0, Y: 0, W: 60, H: 4}
	nextY := Draw(scr, pal, r, h)
	if nextY != 2 || Height(h) != 2 {
		t.Fatalf("rule nextY=%d Height=%d, want 2", nextY, Height(h))
	}
	if strings.TrimSpace(rowString(scr, 0, 0, 60)) != "" {
		t.Fatalf("rule top row not blank: %q", rowString(scr, 0, 0, 60))
	}

	textRow := rowString(scr, 0, 1, 60)
	if !strings.HasPrefix(textRow, "  ▸ NAVIGATION  global ─") {
		t.Fatalf("rule prefix mismatch: %q", textRow)
	}
	if !strings.HasSuffix(textRow, "─ 12  ") {
		t.Fatalf("rule suffix mismatch: %q", textRow)
	}
	if !strings.Contains(textRow, " ───") {
		t.Fatalf("expected hairline fill in rule row: %q", textRow)
	}
	assertNoFocusColor(t, scr, pal, r)
}

func TestDrawBandBGAndOmitTop(t *testing.T) {
	pal := screen.DefaultPalette()
	scr := screen.NewScreen(40, 6)
	scr.BeginFrame(pal.Bg)

	h := Header{
		Title:   "SUMMARY",
		Right:   "3",
		BG:      pal.Surface,
		BandBG:  pal.SurfaceHi,
		OmitTop: false,
	}
	r := screen.Rect{X: 0, Y: 0, W: 40, H: 4}
	nextY := Draw(scr, pal, r, h)
	if nextY != 3 {
		t.Fatalf("nextY = %d, want 3", nextY)
	}
	if scr.CellAt(0, 0).BG != pal.Surface {
		t.Fatalf("top row BG = %v, want Surface", scr.CellAt(0, 0).BG)
	}
	if scr.CellAt(0, 1).BG != pal.SurfaceHi || scr.CellAt(2, 1).BG != pal.SurfaceHi {
		t.Fatalf("text row BG did not use BandBG SurfaceHi: edge=%v text=%v", scr.CellAt(0, 1).BG, scr.CellAt(2, 1).BG)
	}
	if scr.CellAt(0, 2).BG != pal.Surface {
		t.Fatalf("bottom row BG = %v, want Surface", scr.CellAt(0, 2).BG)
	}

	h.OmitTop = true
	scr.BeginFrame(pal.Bg)
	nextY = Draw(scr, pal, r, h)
	if nextY != 2 || Height(h) != 2 {
		t.Fatalf("OmitTop nextY=%d Height=%d, want 2", nextY, Height(h))
	}
	if !strings.HasPrefix(rowString(scr, 0, 0, 40), "  SUMMARY") {
		t.Fatalf("OmitTop should draw text on row 0, got %q", rowString(scr, 0, 0, 40))
	}
}

func TestNarrowWidthTruncationAndExactHeightClip(t *testing.T) {
	pal := screen.DefaultPalette()

	for _, w := range []int{1, 2, 4, 6, 10, 14, 18, 24} {
		scr := screen.NewScreen(40, 6)
		scr.BeginFrame(pal.Bg)
		h := Header{
			Glyph:    "▸",
			Title:    "VERY LONG SECTION HEADER TITLE",
			Subtitle: "secondary detail",
			Right:    "THIS RECORD · 42",
			Variant:  VariantRule,
			BG:       pal.Surface,
		}
		r := screen.Rect{X: 2, Y: 1, W: w, H: 4}
		nextY := Draw(scr, pal, r, h)
		if nextY != r.Y+Height(h) {
			t.Fatalf("w=%d nextY=%d want=%d", w, nextY, r.Y+Height(h))
		}
		// Ensure nothing painted outside [r.X, r.X+r.W).
		if scr.CellAt(r.X-1, r.Y+1).BG != pal.Bg || scr.CellAt(r.X+r.W, r.Y+1).BG != pal.Bg {
			t.Fatalf("w=%d painted outside rect bounds", w)
		}
		// For widths >= 10, both Title start and Right end must be visible with at least 1 space separation.
		row := rowString(scr, r.X, r.Y+1, r.W)
		if w >= 10 {
			trimmed := strings.TrimSpace(row)
			if !strings.HasPrefix(trimmed, "▸") {
				t.Fatalf("w=%d lost title prefix: %q", w, row)
			}
			if !strings.Contains(trimmed, " ") {
				t.Fatalf("w=%d title and right collided without gap: %q", w, row)
			}
		}
		assertNoFocusColor(t, scr, pal, r)
	}

	// Clipped height: r.H < Height(h) must return r.Y + r.H and never paint past r.Y+r.H.
	scr := screen.NewScreen(30, 5)
	scr.BeginFrame(pal.Bg)
	h := Header{Title: "CLIPPED", BG: pal.Surface} // Height = 3
	nextY := Draw(scr, pal, screen.Rect{X: 0, Y: 1, W: 30, H: 2}, h)
	if nextY != 3 {
		t.Fatalf("clipped nextY = %d, want 3", nextY)
	}
	if scr.CellAt(0, 3).BG != pal.Bg {
		t.Fatalf("clipped draw painted past r.H at row 3")
	}
}

func TestThemeTonesNeverTouchFocus(t *testing.T) {
	pal := screen.DefaultPalette()
	// Also construct an adversarial palette where Cyan and Accent alias Focus.
	hostile := pal
	hostile.Cyan = hostile.Focus
	hostile.Accent = hostile.Focus
	hostile.Border = hostile.FocusBg

	tones := []string{
		"", "cyan", "accent", "emerald", "amber", "violet", "rose",
		"text", "muted", "textdim", "border", "focus", "#FF2E97", "#361433",
	}

	for _, p := range []screen.Palette{pal, hostile} {
		for _, tone := range tones {
			scr := screen.NewScreen(40, 4)
			scr.BeginFrame(p.Bg)
			r := screen.Rect{X: 0, Y: 0, W: 40, H: 4}
			Draw(scr, p, r, Header{
				Glyph:        "◆",
				Title:        "TONE " + tone,
				Subtitle:     "sub",
				Right:        "meta",
				Variant:      VariantRule,
				Tone:         tone,
				SubtitleTone: tone,
				RightTone:    tone,
				RuleTone:     tone,
				BG:           p.Focus,
				BandBG:       p.FocusBg,
			})
			assertNoFocusColor(t, scr, p, r)
		}
	}
}

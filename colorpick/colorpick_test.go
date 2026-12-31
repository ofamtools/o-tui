package colorpick

import (
	"strings"
	"testing"

	"ofam.dev/o-tui/screen"
)

func TestSemanticAndHexPicking(t *testing.T) {
	p := New(Options{Title: "Category Color", Current: "cyan", HexMode: false})
	p.Settle(72, 22)
	p.Command("right")
	ev := p.Command("confirm")
	picked, ok := ev.(Picked)
	if !ok || picked.Value != "sky" {
		t.Fatalf("expected sky after moving right from cyan, got %#v", ev)
	}

	// Hex mode custom #RGB expansion and drawing sanity check.
	hp := New(Options{Title: "Accent", Current: "#38BDF8", HexMode: true})
	hp.Settle(80, 24)
	hp.Command("hex_input")
	hp.Edit("kill-start")
	for _, r := range "#0af" {
		hp.Type(r)
	}
	if ev := hp.Command("confirm_hex"); ev != (Picked{Value: "#00AAFF"}) {
		t.Fatalf("expected custom #00AAFF, got %#v", ev)
	}

	// Invalid hex reports error without closing.
	hp.Edit("kill-start")
	for _, r := range "#zz" {
		hp.Type(r)
	}
	if ev := hp.Command("confirm_hex"); ev != nil || hp.HexError() == "" {
		t.Fatalf("expected validation error on invalid hex, got ev=%#v err=%q", ev, hp.HexError())
	}

	sc := screen.NewScreen(80, 24)
	hp.Draw(sc, screen.Rect{W: 80, H: 24}, screen.DefaultPalette(), DrawOptions{Live: true})
}

func TestColorPickerDeclarativeGridPreviewAndClickHits(t *testing.T) {
	p := New(Options{Title: "Category Color", Current: "cyan", HexMode: false})
	p.Settle(80, 24)

	beforeCur, beforeTop, beforeCols := p.Cursor().At, p.TopRow(), p.Columns()
	sc := screen.NewScreen(80, 24)
	p.Draw(sc, screen.Rect{W: 80, H: 24}, screen.DefaultPalette(), DrawOptions{Live: true})
	if p.Cursor().At != beforeCur || p.TopRow() != beforeTop || p.Columns() != beforeCols {
		t.Fatal("Draw mutated colorpick state")
	}

	var b strings.Builder
	for y := range 24 {
		for x := range 80 {
			if r := sc.CellAt(x, y).Rune; r != 0 {
				b.WriteRune(r)
			}
		}
		b.WriteByte('\n')
	}
	text := b.String()
	for _, want := range []string{"Color Picker", "SEMANTIC", "cyan", "sky", "Sample Title"} {
		if !strings.Contains(text, want) {
			t.Errorf("expected rendered colorpick to contain %q\n%s", want, text)
		}
	}

	var swatchHits []screen.HitZone
	seen := map[screen.HitZone]bool{}
	for y := range 24 {
		for x := range 80 {
			for _, z := range sc.HitsAt(x, y) {
				if z.Scope == "modal" && z.Kind == "swatch" && !seen[z] {
					seen[z] = true
					swatchHits = append(swatchHits, z)
				}
			}
		}
	}
	if len(swatchHits) < 5 {
		t.Fatalf("expected >=5 modal swatch hit zones, got %d", len(swatchHits))
	}
	if ev := p.Click("swatch", swatchHits[2].Index, true); ev != (Picked{Value: swatchHits[2].ID}) {
		t.Fatalf("expected double-click on swatch %q to confirm it, got %#v", swatchHits[2].ID, ev)
	}
}

func TestColorPickerFilteringAndCancel(t *testing.T) {
	p := New(Options{Title: "Badge", HexMode: true})
	p.Settle(80, 24)
	p.Command("filter")
	for _, r := range "emerald" {
		p.Type(r)
	}
	p.Command("normal")
	sw, ok := p.Selected()
	if !ok || sw.Name != "emerald" {
		t.Fatalf("expected emerald after filtering, got %+v ok=%v", sw, ok)
	}
	if ev := p.Command("close"); ev != (Cancelled{}) {
		t.Fatalf("expected Cancelled on close, got %#v", ev)
	}
	if keys := DefaultKeys(true); len(keys) <= len(DefaultKeys(false)) {
		t.Fatalf("expected hexMode DefaultKeys to include hex input keys")
	}
}

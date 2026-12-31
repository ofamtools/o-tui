package themepick

import (
	"strings"
	"testing"

	"ofam.dev/o-tui/screen"
)

func sampleThemes() []Theme {
	return []Theme{
		{
			ID: "obsidian", Title: "Obsidian Violet",
			Tokens: map[string]string{
				"bg": "#11111B", "surface": "#181825", "accent": "#A78BFA",
				"focus": "#FF2E97", "focusBg": "#361433", "text": "#E2E8F0", "muted": "#64748B",
			},
		},
		{
			ID: "emerald", Title: "Emerald Terminal",
			Tokens: map[string]string{
				"bg": "#0B1312", "surface": "#121E1C", "accent": "#34D399",
				"focus": "#FF2E97", "focusBg": "#341430", "text": "#ECFDF5", "muted": "#6B7280",
			},
		},
	}
}

func TestThemePickerFilterAndPreviewDraw(t *testing.T) {
	p := New(Options{Title: "Pick Color Theme", Themes: sampleThemes(), Current: "obsidian"})
	p.Settle(90, 24, 0, false)

	// Draw both wide (2-pane) and narrow (stacked) layouts without panicking.
	sc := screen.NewScreen(90, 24)
	p.Draw(sc, screen.Rect{W: 90, H: 24}, screen.DefaultPalette(), DrawOptions{Live: true})
	p.Draw(sc, screen.Rect{W: 44, H: 18}, screen.DefaultPalette(), DrawOptions{Live: true})

	p.Command("insert")
	for _, r := range "emerald" {
		p.Type(r)
	}
	p.Command("normal")
	if ev := p.Command("confirm"); ev != (Picked{ID: "emerald"}) {
		t.Fatalf("expected emerald pick, got %#v", ev)
	}
}

func TestThemePickerDeclarativeChromePreviewAndClickHits(t *testing.T) {
	p := New(Options{Title: "Pick Color Theme", Themes: sampleThemes(), Current: "obsidian"})
	p.Settle(90, 24, 0, false)

	sc := screen.NewScreen(90, 24)
	p.Draw(sc, screen.Rect{W: 90, H: 24}, screen.DefaultPalette(), DrawOptions{Live: true})

	text := screenText(sc)
	for _, want := range []string{"THEMES", "Obsidian Violet", "Emerald Terminal", "ACTIVE", "Preview active theme live"} {
		if !strings.Contains(text, want) {
			t.Errorf("expected rendered theme picker to contain %q\n%s", want, text)
		}
	}

	var themeHits []screen.HitZone
	seen := map[screen.HitZone]bool{}
	for y := range 24 {
		for x := range 90 {
			for _, z := range sc.HitsAt(x, y) {
				if z.Scope == "modal" && z.Kind == "theme" && !seen[z] {
					seen[z] = true
					themeHits = append(themeHits, z)
				}
			}
		}
	}
	if len(themeHits) != 2 {
		t.Fatalf("expected 2 modal theme hit zones, got %d (%#v)", len(themeHits), themeHits)
	}

	// Narrow stacked layout renders both the list and stacked preview below it.
	narrow := screen.NewScreen(44, 18)
	p.Draw(narrow, screen.Rect{W: 44, H: 18}, screen.DefaultPalette(), DrawOptions{Live: true})
	narrowText := screenText(narrow)
	for _, want := range []string{"THEMES", "Obsidian Violet", "ACTIVE", "Bg"} {
		if !strings.Contains(narrowText, want) {
			t.Errorf("expected narrow stacked theme picker to contain %q\n%s", want, narrowText)
		}
	}

	// Single-click selects the first entry (Emerald Terminal, sorted alphabetically).
	p.Click("theme", themeHits[0].ID, false)
	if ev := p.Click("theme", themeHits[0].ID, true); ev != (Picked{ID: "emerald"}) {
		t.Fatalf("expected double-click on first theme hit to pick emerald, got %#v", ev)
	}
}

func TestStackedListKeepsCursorVisibleAndDrawIsPure(t *testing.T) {
	var themes []Theme
	for i := range 20 {
		themes = append(themes, Theme{ID: string(rune('a' + i)), Title: "Theme " + string(rune('A'+i))})
	}
	p := New(Options{Themes: themes, AllowEmpty: true})
	p.Settle(44, 18, 0, false)
	p.Command("last")
	c := p.Cursor()
	if want := listHeight(44, 18-bodyChrome, 21) - 1; c.At != 20 || c.ViewBottom != 20 || c.ViewBottom-c.ViewTop+1 != want {
		t.Fatalf("cursor %d in view %d..%d, want %d rows ending at cursor", c.At, c.ViewTop, c.ViewBottom, want)
	}
	before := p.Cursor()
	p.Draw(screen.NewScreen(90, 24), screen.Rect{W: 90, H: 24}, screen.DefaultPalette(), DrawOptions{})
	if after := p.Cursor(); after != before {
		t.Fatalf("Draw mutated picker state: before=%+v after=%+v", before, after)
	}
	if ev := p.Command("close"); ev != (Cancelled{}) {
		t.Fatalf("expected Cancelled on close, got %#v", ev)
	}
	if len(DefaultKeys()) == 0 {
		t.Fatal("expected non-empty DefaultKeys")
	}
}

func screenText(sc *screen.Screen) string {
	w, h := sc.Size()
	var buf strings.Builder
	for y := range h {
		for x := range w {
			if r := sc.CellAt(x, y).Rune; r != 0 {
				buf.WriteRune(r)
			}
		}
		buf.WriteByte('\n')
	}
	return buf.String()
}

package actionbar

import (
	"strings"
	"testing"

	"ofam.dev/o-tui/screen"
)

func rowStr(s *screen.Screen, y, w int) string {
	var b strings.Builder
	for x := range w {
		r := s.CellAt(x, y).Rune
		if r == 0 {
			r = ' '
		}
		b.WriteRune(r)
	}
	return b.String()
}

func TestDrawDotsModeWithHoverReadoutAndContextMeter(t *testing.T) {
	pal := screen.DefaultPalette()
	sc := screen.NewScreen(120, 2)
	sc.BeginFrame(pal.Bg)

	items := []Item{
		{ID: "record.create", Label: "New", Description: "Create a new record", Key: "n", Glyph: "+", Tone: "emerald"},
		{ID: "record.open", Label: "Open", Description: "Inspect focused record", Key: "enter", Glyph: "▸", Tone: "cyan"},
		{ID: "record.toggle_star", Label: "Star", Description: "Toggle starred state", Key: "s", Glyph: "★", Tone: "amber"},
	}
	meter := &ContextMeter{
		Label:    "ctx",
		UsedText: "84k/200k",
		Percent:  42,
		Hit:      screen.HitZone{Scope: "shell", Kind: HitKindContext, ID: "pane-1"},
	}
	Draw(sc, screen.Rect{X: 0, Y: 0, W: 120, H: 1}, ModeDots, items, "record.open", HoverInfo{}, meter, Style{
		Scope:           "shell",
		ModeToggleLabel: "●",
		IdleHoverPrompt: "hover a dot",
	}, pal)

	line := rowStr(sc, 0, 120)
	if !strings.Contains(line, "···") {
		t.Fatalf("missing ··· menu trigger in dots mode: %q", line)
	}
	if !strings.Contains(line, "Open — Inspect focused record [enter]") {
		t.Fatalf("missing hover readout in dots mode: %q", line)
	}
	if !strings.Contains(line, "ctx 42%") || !strings.Contains(line, "84k/200k") {
		t.Fatalf("missing context usage meter: %q", line)
	}
	if _, ok := sc.FindHit("shell", HitKindMenu, "menu", 0); !ok {
		t.Fatalf("expected menu hit zone")
	}
	if _, ok := sc.FindHit("shell", HitKindAction, "record.open", 1); !ok {
		t.Fatalf("expected dot action hit zone")
	}
	if _, ok := sc.FindHit("shell", HitKindContext, "pane-1", 0); !ok {
		t.Fatalf("expected context meter hit zone")
	}
}

func TestDrawButtonsModeAndContextTones(t *testing.T) {
	pal := screen.DefaultPalette()
	sc := screen.NewScreen(120, 2)
	sc.BeginFrame(pal.Bg)

	items := []Item{
		{ID: "record.create", Label: "New", Description: "Create item", Glyph: "+", Tone: "emerald"},
		{ID: "record.edit", Label: "Edit", Description: "Edit item", Glyph: "✎", Tone: "amber"},
	}
	Draw(sc, screen.Rect{X: 0, Y: 0, W: 120, H: 1}, ModeButtons, items, "record.edit", HoverInfo{}, nil, Style{
		Scope:           "shell",
		ModeToggleLabel: "▤",
	}, pal)

	line := rowStr(sc, 0, 120)
	if !strings.Contains(line, "+ New") || !strings.Contains(line, "✎ Edit") {
		t.Fatalf("expected expanded buttons in ModeButtons: %q", line)
	}
	if !strings.Contains(line, "Edit — Edit item") {
		t.Fatalf("expected hover description in ModeButtons: %q", line)
	}

	if ContextMeterTone(30, 60, 85) != "emerald" {
		t.Fatalf("30%% should be emerald")
	}
	if ContextMeterTone(70, 60, 85) != "amber" {
		t.Fatalf("70%% should be amber")
	}
	if ContextMeterTone(92, 60, 85) != "rose" {
		t.Fatalf("92%% should be rose")
	}
}

package contextmenu

import (
	"fmt"
	"strings"
	"testing"

	"ofam.dev/o-tui/screen"
)

func screenText(s *screen.Screen, w, h int) string {
	var b strings.Builder
	for y := range h {
		for x := range w {
			r := s.CellAt(x, y).Rune
			if r == 0 {
				r = ' '
			}
			b.WriteRune(r)
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func TestContextMenuSixColumnTilesAndLiveHoverInspector(t *testing.T) {
	items := make([]Item, 18)
	for i := range items {
		group, cue, gtone := "Focused Record", "THIS RECORD", "amber"
		if i >= 6 && i < 12 {
			group, cue, gtone = "Dashboard", "THIS PAGE", "blue"
		} else if i >= 12 {
			group, cue, gtone = "Global", "GLOBAL", "emerald"
		}
		items[i] = Item{
			ID:          fmt.Sprintf("act.%d", i),
			Label:       fmt.Sprintf("Action %d", i),
			Description: fmt.Sprintf("Detailed explanation for action %d on this record", i),
			Glyph:       "◆",
			Key:         string(rune('a' + i)),
			Group:       group,
			GroupCue:    cue,
			GroupTone:   gtone,
			Tone:        "cyan",
		}
	}
	m := New(Config{
		Title:         "Row Actions",
		TargetLabel:   "Fix race condition",
		TargetBadge:   "agent_task",
		TargetTone:    "teal",
		Mode:          ModeTiles,
		TileCols:      6,
		TileWidth:     2,
		InspectorSide: InspectorRight,
		AnchorX:       30,
		AnchorY:       4,
		Items:         items,
	})

	pal := screen.DefaultPalette()
	sc := screen.NewScreen(120, 30)
	sc.BeginFrame(pal.Bg)

	// Hover tile #7 and verify Inspector live-updates to explain Action 7.
	if !m.SetHovered(7) {
		t.Fatalf("expected SetHovered(7) to report change")
	}
	rect := Draw(sc, screen.Rect{X: 0, Y: 1, W: 120, H: 28}, m, "modal", pal)
	if rect.W < 40 || rect.H < 10 {
		t.Fatalf("unexpected menu rect: %+v", rect)
	}
	txt := screenText(sc, 120, 30)
	if !strings.Contains(txt, "Action 7") || !strings.Contains(txt, "Detailed explanation for action 7") {
		t.Fatalf("expected Inspector to explain hovered Action 7:\n%s", txt)
	}
	if !strings.Contains(txt, "Fix race condition") {
		t.Fatalf("expected target row label in Inspector:\n%s", txt)
	}
	if _, ok := sc.FindHit("modal", HitKindItem, "act.7", 7); !ok {
		t.Fatalf("expected hit zone for tile act.7")
	}
	if _, ok := sc.FindHit("modal", HitKindMode, string(ModeTiles), 0); !ok {
		t.Fatalf("expected mode toggle hit zone")
	}

	// Toggle to Buttons mode and verify labeled buttons render cleanly.
	if got := m.ToggleMode(); got != ModeButtons {
		t.Fatalf("ToggleMode = %q, want buttons", got)
	}
	sc.BeginFrame(pal.Bg)
	Draw(sc, screen.Rect{X: 0, Y: 1, W: 120, H: 28}, m, "modal", pal)
	txtBtns := screenText(sc, 120, 30)
	if !strings.Contains(txtBtns, "Action 0") || !strings.Contains(txtBtns, "Buttons") {
		t.Fatalf("expected labeled buttons in ModeButtons:\n%s", txtBtns)
	}
}

func TestTileTextWidthAndKeyboardNavigation(t *testing.T) {
	got := TileText(Item{Glyph: "★", Key: "s", Label: "Star"}, 2)
	if got != "★s" {
		t.Fatalf("TileText = %q, want ★s", got)
	}
	m := New(Config{
		TileCols: 6,
		Items:    make([]Item, 12),
	})
	m.Move(0, 1) // move down 1 row (index 0 -> 6)
	if m.Cursor() != 6 {
		t.Fatalf("after Move(0,1), cursor = %d, want 6", m.Cursor())
	}
	m.Move(1, 0) // index 6 -> 7
	if m.Cursor() != 7 {
		t.Fatalf("after Move(1,0), cursor = %d, want 7", m.Cursor())
	}
}

package notice

import (
	"strings"
	"testing"

	"ofam.dev/o-tui/screen"
)

func TestTextHeightAndDraw(t *testing.T) {
	if got := Text("   ", ToneRose); got != "" {
		t.Fatalf("empty msg text = %q, want empty", got)
	}
	if Height("") != 0 || Height("Editing an empty item") != 1 {
		t.Fatalf("unexpected Height values")
	}
	if got := Text("Editing an empty item", ToneRose); !strings.Contains(got, "⚠") || !strings.Contains(got, "Editing an empty item") {
		t.Fatalf("rose text = %q", got)
	}
	if got := Text("Pre-set from active filter", ToneAmber); !strings.Contains(got, "✦") {
		t.Fatalf("amber text = %q", got)
	}
	if got := Text("Info banner", ToneCyan); !strings.Contains(got, "◈") {
		t.Fatalf("cyan text = %q", got)
	}
	if got := Text("Saved", ToneEmerald); !strings.Contains(got, "✓") {
		t.Fatalf("emerald text = %q", got)
	}

	sc := screen.NewScreen(60, 5)
	pal := screen.DefaultPalette()
	if next := Draw(sc, 1, 1, 50, "", ToneRose, pal); next != 1 {
		t.Fatalf("empty Draw returned y=%d, want 1", next)
	}
	if next := Draw(sc, 1, 1, 50, "Editing an empty item", ToneRose, pal); next != 2 {
		t.Fatalf("rose Draw returned y=%d, want 2", next)
	}
	if cell := sc.CellAt(1, 1); cell.BG != pal.Rose || cell.FG != pal.Bg {
		t.Fatalf("rose banner colors = fg:%v bg:%v", cell.FG, cell.BG)
	}
	var line strings.Builder
	for x := 1; x < 51; x++ {
		if r := sc.CellAt(x, 1).Rune; r != 0 {
			line.WriteRune(r)
		}
	}
	if !strings.Contains(line.String(), "Editing an empty item") {
		t.Fatalf("drawn banner missing text: %q", line.String())
	}
}

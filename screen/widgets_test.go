package screen

import (
	"testing"

	"ofam.dev/o-term/vt"
)

func TestPaletteStatusTableAndComparability(t *testing.T) {
	tbl := NewStatusTable(func(status string) (string, bool) {
		if status == "custom_ok" {
			return "emerald", true
		}
		return "", false
	})
	p1 := DefaultPalette().WithStatusTable(tbl)
	p2 := DefaultPalette().WithStatusTable(tbl)
	if p1 != p2 {
		t.Fatal("palettes sharing a StatusTable must remain comparable and equal")
	}
	if got := p1.StatusColor("custom_ok"); got != p1.Emerald {
		t.Fatalf("StatusColor(custom_ok) = %v, want Emerald (%v)", got, p1.Emerald)
	}
	if got := p1.SemanticColor("custom_ok"); got != p1.Emerald {
		t.Fatalf("SemanticColor(custom_ok) = %v, want Emerald (%v)", got, p1.Emerald)
	}
}

func TestScreenHooksAndWidgets(t *testing.T) {
	sc := NewScreen(40, 10)
	pal := DefaultPalette()
	sc.BeginFrame(pal.Bg)

	var texts, badges []string
	sc.SetOnDrawText(func(_, _, _ int, text string) { texts = append(texts, text) })
	sc.SetOnDrawBadge(func(_, _, _ int, label string) { badges = append(badges, label) })

	sc.DrawTextHit(1, 1, 5, "hello world", pal.Text, pal.Bg, 0, HitZone{Scope: "page", Kind: "link", ID: "l1"})
	if len(texts) != 1 || texts[0] != "hell…" {
		t.Fatalf("expected truncated text hook, got %v", texts)
	}
	if z, ok := sc.HitAt(2, 1); !ok || z.Kind != "link" || z.ID != "l1" {
		t.Fatalf("missing link hit zone: %+v ok=%v", z, ok)
	}

	sc.DrawBadgeHit(1, 2, 20, "OK", pal.Bg, pal.Emerald, true, HitZone{Scope: "page", Kind: "badge", ID: "b1"})
	if len(badges) != 1 || badges[0] != "OK" {
		t.Fatalf("expected badge hook without text hook, got badges=%v texts=%v", badges, texts)
	}
	if len(texts) != 1 {
		t.Fatalf("DrawBadge must not fire onDrawText, got texts=%v", texts)
	}

	sc.DrawProgressBar(1, 4, 10, 50, pal.Cyan, pal.Muted, pal.Bg)
	if sc.CellAt(1, 4).Rune != '━' || sc.CellAt(10, 4).Rune != '─' {
		t.Fatalf("unexpected progress bar runes: start=%q end=%q", sc.CellAt(1, 4).Rune, sc.CellAt(10, 4).Rune)
	}
	sc.DrawSlantedBar(1, 5, 10, 50, pal.Cyan, pal.Muted, pal.Bg)
	if sc.CellAt(1, 5).Rune != '▰' || sc.CellAt(10, 5).Rune != '▱' {
		t.Fatalf("unexpected slanted bar runes: start=%q end=%q", sc.CellAt(1, 5).Rune, sc.CellAt(10, 5).Rune)
	}

	sc.DrawCardBoxHitClipped(Rect{X: 0, Y: 6, W: 10, H: 6}, Rect{X: 0, Y: 6, W: 10, H: 3}, pal.Border, pal.Surface, "page", "card", "c1", 0)
	if sc.CellAt(0, 6).Rune != '╭' || sc.CellAt(0, 9).Rune == '╰' {
		t.Fatalf("card box clipping failed: top=%q belowClip=%q", sc.CellAt(0, 6).Rune, sc.CellAt(0, 9).Rune)
	}
	if z, ok := sc.HitAt(3, 7); !ok || z.ID != "c1" {
		t.Fatalf("clipped card hit zone missing: %+v ok=%v", z, ok)
	}
	_ = vt.AttrBold
}

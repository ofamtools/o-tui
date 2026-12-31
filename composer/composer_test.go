package composer

import (
	"strings"
	"testing"
	"unicode/utf8"

	"ofam.dev/o-tui/screen"
)

func screenRow(sc *screen.Screen, y, w int) string {
	var b strings.Builder
	for x := range w {
		c := sc.CellAt(x, y)
		if c.Width == 0 && c.Rune == 0 {
			continue
		}
		b.WriteRune(max(' ', c.Rune))
	}
	return b.String()
}

func findRuneCol(sc *screen.Screen, y, w int, target rune) int {
	for x := range w {
		if sc.CellAt(x, y).Rune == target {
			return x
		}
	}
	return -1
}

func TestComposerEditHistoryDraftsAndMeta(t *testing.T) {
	b := New()
	b.Load("saved draft", []string{"first", "second"})
	if b.Text() != "saved draft" {
		t.Fatalf("loaded text = %q", b.Text())
	}
	if !b.Edit("previous") || b.Text() != "second" {
		t.Fatalf("previous = %q, want second", b.Text())
	}
	if !b.Edit("previous") || b.Text() != "first" {
		t.Fatalf("2nd previous = %q, want first", b.Text())
	}
	if !b.Edit("next") || b.Text() != "second" {
		t.Fatalf("next = %q, want second", b.Text())
	}
	if !b.Edit("next") || b.Text() != "saved draft" {
		t.Fatalf("2nd next = %q, want saved draft", b.Text())
	}

	b.RecordHistory("third")
	b.RecordHistory("third") // duplicate ignored
	if got := b.History(); len(got) != 3 || got[2] != "third" {
		t.Fatalf("history = %v", got)
	}

	b.SetMeta("target", "t-1")
	b.SetMeta("profile", "prof-1")
	b.SetMeta("workspace", "ws-1")
	b.SaveDraft("t-1")
	if b.Draft("t-1") != "saved draft" {
		t.Fatalf("draft = %q", b.Draft("t-1"))
	}
	kept := b.Keep()
	b.ResetAfterSubmit(true, "target")
	if b.Text() != "" || b.Meta("target") != "" || b.Meta("profile") != "prof-1" || b.Meta("workspace") != "ws-1" {
		t.Fatalf("after reset: text=%q target=%q profile=%q workspace=%q", b.Text(), b.Meta("target"), b.Meta("profile"), b.Meta("workspace"))
	}
	b.ClearMeta("workspace")
	if !b.MetaCleared("workspace") || b.Meta("workspace") != "" {
		t.Fatalf("after ClearMeta: cleared=%v ws=%q", b.MetaCleared("workspace"), b.Meta("workspace"))
	}
	b.Return(kept)
	if b.Meta("workspace") != "ws-1" || b.MetaCleared("workspace") {
		t.Fatalf("after Return: ws=%q cleared=%v", b.Meta("workspace"), b.MetaCleared("workspace"))
	}
}

func TestComposerDrawsFooterPillsAndHits(t *testing.T) {
	b := New()
	pal := screen.DefaultPalette()
	scr := screen.NewScreen(140, 10)
	b.Draw(scr, screen.Rect{X: 1, Y: 1, W: 136, H: 8}, pal, Info{
		FooterPills: []FooterPill{
			{Prefix: "K Item ", Value: "Ship", Fallback: "none", Limit: 16, Tone: "amber", Hit: screen.HitZone{Scope: "page", Kind: "footer", ID: "item"}},
			{Prefix: "m Model ", Value: "Pro", Fallback: "default", Limit: 16, Tone: "violet"},
			{Prefix: "w Dir ", Value: "repo", Fallback: "auto", Limit: 18, Tone: "teal"},
		},
	})
	row := screenRow(scr, 4, 140)
	for _, want := range []string{"K Item", "Ship", "m Model", "Pro", "w Dir", "repo"} {
		if !strings.Contains(row, want) {
			t.Errorf("footer pills row missing %q:\n%s", want, row)
		}
	}
	if _, ok := scr.FindHit("page", "footer", "item", 0); !ok {
		t.Fatal("expected clickable hit zone for footer pill")
	}
}

func TestComposerExpandModesAndCompactPreview(t *testing.T) {
	b := New()
	pal := screen.DefaultPalette()

	if h := b.HeightFor(60, Info{Typing: true}); h != 5 {
		t.Fatalf("empty insert height = %d, want 5", h)
	}
	if h := b.HeightFor(60, Info{Typing: false, ExpandMode: ExpandAlways}); h != 5 {
		t.Fatalf("empty always height = %d, want 5", h)
	}

	b.Insert("first line")
	if !b.Edit("newline") {
		t.Fatal("Edit(newline) should succeed")
	}
	b.Insert("second line")
	b.Edit("newline")
	b.Insert("third line")
	if b.Text() != "first line\nsecond line\nthird line" {
		t.Fatalf("composer text = %q", b.Text())
	}

	// Default ExpandInsert: stays 1 line in normal mode even when Focused=true.
	if h := b.HeightFor(60, Info{Typing: false, Focused: true}); h != 5 {
		t.Fatalf("ExpandInsert normal focused height = %d, want 5", h)
	}
	scr := screen.NewScreen(80, 12)
	h := b.Draw(scr, screen.Rect{X: 2, Y: 1, W: 60, H: 10}, pal, Info{Typing: false, Focused: true})
	if h != 5 {
		t.Fatalf("drawn normal collapsed height = %d, want 5", h)
	}
	if row := screenRow(scr, 3, 80); !strings.Contains(row, "first line… (+2L)") {
		t.Fatalf("collapsed composer row = %q, want `first line… (+2L)`", row)
	}

	if h := b.HeightFor(60, Info{Typing: true}); h != 7 {
		t.Fatalf("ExpandInsert insert height = %d, want 7", h)
	}
	if h := b.HeightFor(60, Info{Typing: false, Focused: false, ExpandMode: ExpandFocus}); h != 5 {
		t.Fatalf("ExpandFocus unfocused height = %d, want 5", h)
	}
	if h := b.HeightFor(60, Info{Typing: false, Focused: true, ExpandMode: ExpandFocus}); h != 7 {
		t.Fatalf("ExpandFocus focused height = %d, want 7", h)
	}
	if h := b.HeightFor(60, Info{Typing: false, Focused: false, ExpandMode: ExpandAlways}); h != 7 {
		t.Fatalf("ExpandAlways unfocused height = %d, want 7", h)
	}
	if h := b.HeightFor(60, Info{Typing: false, DisableCompactFields: true}); h != 7 {
		t.Fatalf("opt-out DisableCompactFields height = %d, want 7", h)
	}
}

func TestComposerFilePillsCustomFinderAndOptOut(t *testing.T) {
	pal := screen.DefaultPalette()
	rawPath := "/Users/alice/files/20261224-165439-a1b2c3d4-diagram.png"
	rawText := "Check @" + rawPath + " and #42 please"

	customRef := func(text string) []Token {
		idx := strings.Index(text, "#42")
		if idx < 0 {
			return nil
		}
		start := utf8.RuneCountInString(text[:idx])
		return []Token{{Start: start, End: start + 3, Raw: "#42", Label: "[◆ Issue 42]", Tone: "amber"}}
	}
	pills := DefaultPills().WithFinder(customRef)
	if plain := pills.Plain(rawText); plain != "Check [📎 diagram.png] and [◆ Issue 42] please" {
		t.Fatalf("Plain = %q", plain)
	}

	b := New()
	b.Set(rawText)
	scr := screen.NewScreen(70, 10)
	b.Draw(scr, screen.Rect{X: 1, Y: 1, W: 64, H: 8}, pal, Info{Typing: true, Pills: pills})
	row := screenRow(scr, 3, 70)
	if !strings.Contains(row, "[📎 diagram.png]") || !strings.Contains(row, "[◆ Issue 42]") {
		t.Fatalf("expected both file and custom pills in row, got %q", row)
	}
	if strings.Contains(row, "/Users/alice/") {
		t.Fatalf("raw path should be shortened to pill, got %q", row)
	}
	pillStart := findRuneCol(scr, 3, 70, '[')
	if pillStart < 0 {
		t.Fatalf("pill bracket not found in row %q", row)
	}
	cell := scr.CellAt(pillStart, 3)
	if cell.BG == pal.Focus || cell.BG == pal.FocusBg || cell.FG == pal.Focus {
		t.Fatalf("inline pill must never use Focus colors, got FG=%v BG=%v", cell.FG, cell.BG)
	}
	if b.Text() != rawText {
		t.Fatalf("buffer mutated during draw: %q", b.Text())
	}

	// Zero Pills disables all pill substitution.
	scr2 := screen.NewScreen(100, 10)
	b.Draw(scr2, screen.Rect{X: 1, Y: 1, W: 96, H: 8}, pal, Info{Typing: true})
	if row2 := screenRow(scr2, 3, 100); strings.Contains(row2, "[📎") || !strings.Contains(row2, "@"+rawPath) {
		t.Fatalf("zero Pills should draw raw text, got %q", row2)
	}
}

func TestComposerVisualLineReadlineOperations(t *testing.T) {
	b := New()
	pal := screen.DefaultPalette()
	// W=24 -> textW=20: line 0 = [0,20), line 1 = [20,25) "KLMNO".
	const sample = "0123456789abcdefghijKLMNO"
	b.Set(sample)
	scr := screen.NewScreen(30, 12)
	b.Draw(scr, screen.Rect{W: 24, H: 10}, pal, Info{Typing: true})

	b.Edit("start")
	if at, _ := b.Caret(); at != 20 {
		t.Fatalf("ctrl+a caret = %d, want 20", at)
	}
	b.Edit("end")
	if at, _ := b.Caret(); at != 25 {
		t.Fatalf("ctrl+e caret = %d, want 25", at)
	}
	b.Edit("kill-start")
	if got := b.Text(); got != "0123456789abcdefghij" {
		t.Fatalf("ctrl+u text = %q", got)
	}

	// Opt-out DisableVisualLines falls back to logical lines.
	b.Set(sample)
	b.Draw(scr, screen.Rect{W: 24, H: 10}, pal, Info{Typing: true, DisableVisualLines: true})
	b.Edit("start")
	if at, _ := b.Caret(); at != 0 {
		t.Fatalf("ctrl+a with DisableVisualLines = %d, want 0", at)
	}
}

package searchbox

import (
	"slices"
	"testing"

	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/screen"
	"ofam.dev/o-tui/value"
)

func TestDrawHighlightedUsesNonFocusSemanticTokenAndRespectsOptOut(t *testing.T) {
	sc := screen.NewScreen(40, 4)
	pal := screen.DefaultPalette()
	sc.BeginFrame(pal.Bg)

	spans := MatchSpans("ctrl+r", "bind ctrl+r mode", "substring")
	DrawHighlighted(sc, 0, 0, 30, "bind ctrl+r mode", pal.Text, pal.Bg, 0, spans, pal, true)

	// Cells 5..10 ("ctrl+r") must be highlighted with Amber + Underline + Bold, NEVER pal.Focus.
	for x := 5; x < 11; x++ {
		cell := sc.CellAt(x, 0)
		if cell.FG == pal.Focus || cell.BG == pal.Focus || cell.BG == pal.FocusBg {
			t.Fatalf("cell %d used forbidden Focus color: %+v", x, cell)
		}
		if cell.FG != pal.Amber || (cell.Attrs&vt.AttrUnderline) == 0 || (cell.Attrs&vt.AttrBold) == 0 {
			t.Fatalf("cell %d expected amber bold+underline highlight, got %+v", x, cell)
		}
	}
	if cell := sc.CellAt(0, 0); cell.FG != pal.Text || (cell.Attrs&vt.AttrUnderline) != 0 {
		t.Fatalf("unmatched cell 0 expected plain pal.Text, got %+v", cell)
	}

	// Opt-out leaves matched cells plain.
	DrawHighlighted(sc, 0, 1, 30, "bind ctrl+r mode", pal.Text, pal.Bg, 0, spans, pal, false)
	for x := 5; x < 11; x++ {
		cell := sc.CellAt(x, 1)
		if cell.FG != pal.Text || (cell.Attrs&vt.AttrUnderline) != 0 {
			t.Fatalf("opt-out row cell %d should not be highlighted, got %+v", x, cell)
		}
	}
}

func TestMarkAreaSkipsExcludedRectsAndMarkMatchesOverlays(t *testing.T) {
	sc := screen.NewScreen(30, 3)
	pal := screen.DefaultPalette()
	sc.BeginFrame(pal.Bg)
	sc.DrawText(0, 0, 30, "alpha beta alpha", pal.Text, pal.Bg, 0)
	sc.DrawText(0, 1, 30, "alpha beta alpha", pal.Text, pal.Bg, 0)

	// Exclude the second "alpha" on row 0.
	MarkArea(sc, screen.Rect{X: 0, Y: 0, W: 30, H: 1}, []screen.Rect{{X: 10, Y: 0, W: 10, H: 1}}, func(line string) []Span {
		return MatchSpans("alpha", line, "substring")
	}, pal)
	if sc.CellAt(0, 0).Attrs&vt.AttrUnderline == 0 {
		t.Fatal("first alpha on row 0 should be highlighted")
	}
	if sc.CellAt(11, 0).Attrs&vt.AttrUnderline != 0 {
		t.Fatal("excluded alpha on row 0 should not be highlighted")
	}

	// MarkMatches on row 1.
	MarkMatches(sc, 0, 1, 30, "alpha beta alpha", MatchSpans("beta", "alpha beta alpha", "substring"), pal)
	if sc.CellAt(6, 1).Attrs&vt.AttrUnderline == 0 || sc.CellAt(0, 1).Attrs&vt.AttrUnderline != 0 {
		t.Fatal("MarkMatches highlighted wrong columns on row 1")
	}
}

func TestExactFuzzyAndRegexMatching(t *testing.T) {
	m := Compile("exact", "haiku")
	if !Matches(m, "haiku", "A call", "done", "haiku") || Matches(m, "haiku", "A call", "haiku 4") {
		t.Error("exact has to match an entire candidate string")
	}
	f := Compile("fuzzy", "fb")
	if !Matches(f, "fb", "foo_bar") {
		t.Error("fuzzy should match subsequence in title")
	}
	if Matches(f, "fb", "unrelated", "f something b") {
		t.Error("fuzzy secondary text must require full query words, not scattered letters")
	}
	rx := Compile("regex", "err[0-9]+")
	if !Matches(rx, "err[0-9]+", "code ERR42") || len(rx.Spans("code ERR42")) != 1 {
		t.Error("regex matcher should match case-insensitively and produce spans")
	}
	bad := Compile("regex", "[unclosed")
	if !bad.RegexInvalid() || Matches(bad, "[unclosed", "anything") {
		t.Error("invalid regex should report RegexInvalid and match nothing")
	}

	rows := Found([]string{"one", "two", "three"}, func(s string) bool { return len(s) == 3 })
	if !slices.Equal(rows, []int{0, 1}) {
		t.Fatalf("Found = %v, want [0 1]", rows)
	}
}

func TestLeadingSlashInFilterAndBoxOperations(t *testing.T) {
	box := New()
	if box.Do(Input{Rune: '/'}) || box.Text() != "" {
		t.Fatal("repeated search opener changed the filter")
	}
	for _, r := range `\/tmp/file` {
		box.Do(Input{Rune: r})
	}
	if got := box.State(); got.Text != "/tmp/file" || got.Caret != len("/tmp/file") {
		t.Fatalf("escaped leading slash and embedded slash: %+v", got)
	}
	if !box.Do(Input{Op: OpModeChanged}) {
		t.Fatal("OpModeChanged should return true")
	}
	if box.Do(Input{Op: "clear"}) || box.Text() != "" {
		t.Fatalf("clear should return false and empty text, got %q", box.Text())
	}
	box.Return("restored")
	if box.Text() != "restored" || box.Caret() != len("restored") {
		t.Fatalf("after Return: text=%q caret=%d", box.Text(), box.Caret())
	}
}

func TestDrawDisplayInlineAndSummary(t *testing.T) {
	sc := screen.NewScreen(40, 3)
	pal := screen.DefaultPalette()
	sc.BeginFrame(pal.Bg)

	choices := value.Display{
		Kind:       value.DisplayChoice,
		Now:        "on",
		Default:    "off",
		HasDefault: true,
		Choices:    []string{"on", "off"},
	}
	if !FitsDisplay(choices, 20) || FitsDisplay(choices, 6) {
		t.Fatalf("FitsDisplay(20)=%v FitsDisplay(6)=%v", FitsDisplay(choices, 20), FitsDisplay(choices, 6))
	}
	DrawDisplay(sc, 0, 0, 20, choices, DisplayStyle{
		BG: pal.Bg, Palette: pal, Marked: 1,
		Find: func(s string) []Span { return MatchSpans("on", s, "substring") },
	})
	// Active choice "on" uses pal.Accent background on its leading padding cell; marked choice uses ‹off°›.
	if got := sc.CellAt(0, 0).BG; got != pal.Accent {
		t.Fatalf("active choice padding BG = %v, want pal.Accent", got)
	}
	if got := sc.CellAt(4, 0).Rune; got != '‹' {
		t.Fatalf("marked choice opener = %q, want '‹'", got)
	}

	// Narrow width falls back to summary ("on · 1 of 2 choices").
	DrawDisplay(sc, 0, 1, 30, value.Display{Kind: value.DisplayKnown, Now: "cyan", Word: "color"}, DisplayStyle{
		BG: pal.Bg, Palette: pal, Marked: -1,
		Find: func(s string) []Span { return MatchSpans("cyan", s, "substring") },
	})
	if got := sc.CellAt(1, 1).Rune; got != 'c' {
		t.Fatalf("summary row char 1 = %q, want 'c'", got)
	}
	if sc.CellAt(1, 1).Attrs&vt.AttrUnderline == 0 {
		t.Fatal("expected search match highlight on summary value")
	}
}

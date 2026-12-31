package grid

import (
	"slices"
	"strings"
	"testing"

	"ofam.dev/o-tui/screen"
)

func TestScopeCycleAndLabels(t *testing.T) {
	if got := NextScope(Cell); got != Row {
		t.Fatalf("NextScope(Cell) = %q, want %q", got, Row)
	}
	if got := NextScope(Row); got != Column {
		t.Fatalf("NextScope(Row) = %q, want %q", got, Column)
	}
	if got := NextScope(Column); got != Cell {
		t.Fatalf("NextScope(Column) = %q, want %q", got, Cell)
	}
	if ScopeLabel(Cell) != "CELL" || ScopeLabel(Row) != "ROW" || ScopeLabel(Column) != "COL" {
		t.Fatalf("unexpected scope labels: %q %q %q", ScopeLabel(Cell), ScopeLabel(Row), ScopeLabel(Column))
	}
}

func TestFitWidthsBalancedAndFocused(t *testing.T) {
	// All content fits: distributes slack evenly.
	w := Fit{
		Body:       60,
		Even:       true,
		AutoExpand: true,
		Content:    func(c int) int { return []int{10, 14, 12}[c] },
	}.Widths(3)
	sum := 0
	for _, x := range w {
		sum += x
	}
	if sum != 60 {
		t.Fatalf("balanced widths %v sum = %d, want 60", w, sum)
	}

	// Tight body with focus priority: focused column gets reclaimed slack first.
	tight := Fit{
		Body:       40,
		Even:       true,
		AutoExpand: true,
		FocusCol:   1,
		HasFocus:   true,
		Content:    func(c int) int { return []int{8, 30, 28}[c] },
	}.Widths(3)
	if tight[1] <= tight[2] {
		t.Fatalf("expected focused col 1 (%d) > col 2 (%d) in %v", tight[1], tight[2], tight)
	}

	// Explicit chosen & wide overrides.
	custom := Fit{
		Body:    80,
		Plain:   func(int) int { return 14 },
		Chosen:  func(c int) int { return []int{20, 0}[c] },
		Wide:    func(c int) bool { return c == 1 },
		Content: func(c int) int { return []int{10, 36}[c] },
	}.Widths(2)
	if custom[0] != 20 || custom[1] != 36 {
		t.Fatalf("custom widths = %v, want [20 36]", custom)
	}
}

func TestOffsetAndVisibleWindowing(t *testing.T) {
	widths := []int{20, 20, 20, 20}
	if off := Offset(widths, 50, 3, 0); off != 2 {
		t.Fatalf("Offset for col 3 = %d, want 2", off)
	}
	if off := Offset(widths, 80, 3, 2); off != 0 {
		t.Fatalf("Offset when all fit = %d, want 0", off)
	}

	v := Visible(widths, 50, 1)
	if !v.Left || !v.Right {
		t.Fatalf("expected Left & Right overflow, got %+v", v)
	}
	if !slices.Equal(v.Cols, []int{1, 2, 3}) || !slices.Equal(v.Widths, []int{20, 20, 10}) {
		t.Fatalf("Visible = %+v, want cols [1 2 3] widths [20 20 10]", v)
	}
}

func TestOneLineAndWrap(t *testing.T) {
	if got := OneLine("a\r\nb\nc\td"); got != "a ↵ b ↵ c d" {
		t.Fatalf("OneLine = %q", got)
	}
	if got := Wrap("", 10, 2); !slices.Equal(got, []string{"(empty)"}) {
		t.Fatalf("Wrap empty = %v", got)
	}
	got := Wrap("abcdefghij\nklmnop", 6, 2)
	if len(got) != 2 || !strings.HasSuffix(got[1], "…") {
		t.Fatalf("Wrap clipped = %v", got)
	}
}

func TestLookHeaderLineAndHits(t *testing.T) {
	scr := screen.NewScreen(60, 6)
	pal := screen.DefaultPalette()
	look := Look{
		X: 0, W: 60,
		View:    Visible([]int{20, 20}, 60-Gutter, 0),
		Row:     1,
		Col:     1,
		Scope:   Cell,
		Focused: true,
	}
	cols := []string{"name", "status"}
	look.Header(scr, pal, 0, func(col int) Head { return Head{Text: cols[col], FG: pal.Blue} })
	look.Line(scr, pal, 1, Line{Index: 0, ID: "r0"}, func(col int) Value {
		return Value{Text: []string{"alpha", "open"}[col], FG: pal.Text, Column: cols[col]}
	})
	look.Line(scr, pal, 2, Line{Index: 1, ID: "r1", Starred: true}, func(col int) Value {
		return Value{Text: []string{"beta", ""}[col], FG: pal.Text, Column: cols[col]}
	})

	// Focused row indicator & star gutter on row 1 (y=2).
	if got := scr.CellAt(0, 2).Rune; got != '▌' {
		t.Fatalf("expected focus bar at (0,2), got %q", got)
	}
	if got := scr.CellAt(1, 2).Rune; got != '★' {
		t.Fatalf("expected star glyph at (1,2), got %q", got)
	}
	// Empty focused cell displays "—".
	foundDash := false
	for x := Gutter + 20; x < Gutter+40; x++ {
		if scr.CellAt(x, 2).Rune == '—' {
			foundDash = true
			break
		}
	}
	if !foundDash {
		t.Fatal("expected empty focused cell to render em-dash")
	}
	// Hit zones registered for row and cell.
	hits := scr.HitsAt(Gutter+21, 2)
	var hasRow, hasCell bool
	for _, h := range hits {
		if h.Kind == "row" && h.ID == "r1" {
			hasRow = true
		}
		if h.Kind == "cell" && h.ID == "status" && h.Sub == 1 {
			hasCell = true
		}
	}
	if !hasRow || !hasCell {
		t.Fatalf("expected both row and cell hits, got %+v", hits)
	}
}

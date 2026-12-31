package motion

import "testing"

func TestGridLandsAndKnowsItsEdges(t *testing.T) {
	// 0 1 2 / 3 4 5 / 6
	g := NewGrid(4, 7, 2, 3).WithView(3, 6)
	for unit, want := range map[string]int{
		"item": 5, "column": 5, "first": 0, "last": 6, "start": 3, "end": 5, "half": 7, "screen": 10,
		"viewport_top": 3, "viewport_mid": 5, "viewport_bottom": 6, "other": 4,
	} {
		if got := g.To(unit, 1); got != want {
			t.Errorf("%s leads to %d, want %d", unit, got, want)
		}
	}
	if got := g.Down(-1); got != 1 {
		t.Errorf("one row up is %d, want 1", got)
	}
	for _, c := range []struct {
		at, size, cols, step int
		row, column          bool
	}{
		{4, 7, 3, 1, false, false}, {1, 7, 3, -1, true, false}, {6, 7, 3, 1, true, true},
		{3, 7, 3, -1, false, true}, {0, 3, 1, -1, true, true}, {1, 3, 1, 1, false, true},
		{0, 0, 1, 1, true, true}, {0, 0, 1, 0, false, false},
	} {
		g := NewGrid(c.at, c.size, 2, c.cols)
		if row, column := g.AtRowEdge(c.step), g.AtColumnEdge(c.step); row != c.row || column != c.column {
			t.Errorf("%+v: edges %v %v", c, row, column)
		}
	}
}

func TestGridWithoutViewAndCaretKeyAndClamp(t *testing.T) {
	g := NewGrid(99, 7, 4, 0)
	if g.At() != 6 {
		t.Fatalf("At() = %d, want 6", g.At())
	}
	if got := g.To("viewport_top", 1); got != 0 {
		t.Errorf("viewport_top without view = %d, want 0", got)
	}
	if got := g.To("viewport_mid", 1); got != 3 {
		t.Errorf("viewport_mid without view = %d, want 3", got)
	}
	if got := g.To("viewport_bottom", 1); got != 6 {
		t.Errorf("viewport_bottom without view = %d, want 6", got)
	}

	for _, tc := range []struct {
		unit          string
		step          int
		firstNonBlank bool
		want          string
	}{
		{"column", -1, false, "left"},
		{"column", 1, false, "right"},
		{"start", 1, true, "^"},
		{"start", 1, false, "0"},
		{"end", 1, false, "$"},
		{"row", 1, false, ""},
	} {
		if got := CaretKey(tc.unit, tc.step, tc.firstNonBlank); got != tc.want {
			t.Errorf("CaretKey(%q, %d, %v) = %q, want %q", tc.unit, tc.step, tc.firstNonBlank, got, tc.want)
		}
	}

	if Clamp(-3, 5) != 0 || Clamp(2, 5) != 2 || Clamp(9, 5) != 4 || Clamp(3, 0) != 0 {
		t.Errorf("unexpected Clamp results")
	}
}

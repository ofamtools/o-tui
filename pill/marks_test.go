package pill

import (
	"slices"
	"testing"

	"ofam.dev/o-tui/screen"
)

func TestDrawMarks(t *testing.T) {
	pal := screen.DefaultPalette()
	for _, tc := range []struct {
		n, width, focus int // focus -1 = none
		want            string
		marks           []int
	}{
		{0, 3, -1, "", nil},
		{0, 40, -1, "", nil},
		{1, 3, 0, "a", []int{0}},
		{1, 40, -1, "a", []int{0}},
		{3, 3, -1, "abc", []int{0, 1, 2}},
		{3, 8, 2, "abc", []int{0, 1, 2}},
		{8, 3, -1, "a8", []int{0}},
		{8, 3, 5, "af8", []int{0, 5}},
		{8, 8, 7, "abcdefgh", []int{0, 1, 2, 3, 4, 5, 6, 7}},
		{8, 40, -1, "abcdefgh", []int{0, 1, 2, 3, 4, 5, 6, 7}},
		{20, 3, -1, "a20", []int{0}},
		{20, 8, -1, "abcde+15", []int{0, 1, 2, 3, 4}},
		{20, 8, 19, "aqrst+15", []int{0, 16, 17, 18, 19}},
		{20, 40, 19, "abcdefghijklmnopqrst", []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19}},
	} {
		line := MarkLine{Focused: tc.focus >= 0, FocusIdx: tc.focus}
		for i := range tc.n {
			line.Marks = append(line.Marks, Mark{Glyph: string(rune('a' + i)), Hit: screen.HitZone{Kind: "mark", Index: i}})
		}
		sc := screen.NewScreen(44, 1)
		sc.BeginFrame(pal.Bg)
		res := DrawMarks(sc, 2, 0, tc.width, line, pal)
		got := rowText(sc, 0, 44)
		if len(got) >= 2 {
			got = got[2:]
		}
		var marks []int
		for _, a := range res.Marks {
			marks = append(marks, a.Index)
			cell := sc.CellAt(a.Rect.X, 0)
			hit, ok := sc.HitAt(a.Rect.X, 0)
			if cell.Rune != rune('a'+a.Index) || !ok || hit.Index != a.Index || (cell.BG == pal.Focus) != (a.Index == tc.focus) {
				t.Errorf("n=%d w=%d: mark %d area %+v shows %+v, hit %+v", tc.n, tc.width, a.Index, a.Rect, cell, hit)
			}
		}
		if got != tc.want || !slices.Equal(marks, tc.marks) || res.Cells != len(tc.want) || res.Rows != 1 || res.Rest != tc.n-len(tc.marks) {
			t.Errorf("n=%d w=%d focus=%d: %q %v %+v, want %q %v", tc.n, tc.width, tc.focus, got, marks, res, tc.want, tc.marks)
		}
	}
}

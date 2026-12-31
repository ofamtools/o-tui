package input

import (
	"strings"
	"testing"

	"ofam.dev/o-tui/composer"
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

func TestSubmitAndCancelGiveTheText(t *testing.T) {
	d := New(Prompt{Title: "Ask", Text: "one"})
	d.Edit("newline")
	d.Type('x')
	if ev := d.Command("submit"); ev != (Submitted{Text: "one\nx"}) {
		t.Fatalf("submit gave %#v", ev)
	}
	if ev := d.Command("normal"); ev != nil || d.Editing() {
		t.Fatalf("normal should leave insert mode, got ev=%v editing=%v", ev, d.Editing())
	}
	if ev := d.Command("cancel"); ev != (Cancelled{Text: "one\nx"}) {
		t.Fatalf("cancel gave %#v", ev)
	}
}

func TestVimMotionsMoveTheCaret(t *testing.T) {
	d := New(Prompt{Text: "one two"})
	d.Command("normal")
	d.CaretMotion("0", 1)
	d.CaretMotion("w", 1)
	d.CaretMotion("x", 1)
	d.CaretMotion("i", 1)
	d.Type('T')
	if d.Text() != "one Two" || !d.Editing() || d.Caret() != 5 {
		t.Fatalf("text=%q editing=%v caret=%d", d.Text(), d.Editing(), d.Caret())
	}
}

func TestLongContextScrolls(t *testing.T) {
	d := New(Prompt{Title: "Ask", Body: strings.Repeat("line\n", 40)})
	d.Command("normal")
	d.Settle(40, 12, true)
	size := d.Cursor().Size
	d.Select(size - 1)
	d.Settle(40, 12, true)
	if at := d.Cursor().At; at <= 0 || at >= size-1 {
		t.Fatalf("last page of %d lines starts at %d", size, at)
	}
}

func TestInputExpandModesAndCompactPreview(t *testing.T) {
	opts := DefaultOptions()
	d := New(Prompt{Title: "Ask"})

	if h := d.EditorHeight(50, 8, opts); h != 1 {
		t.Fatalf("empty height = %d, want 1", h)
	}
	for _, r := range "line one" {
		d.Type(r)
	}
	d.Edit("newline")
	for _, r := range "line two" {
		d.Type(r)
	}
	d.Edit("newline")
	for _, r := range "line three" {
		d.Type(r)
	}
	if h := d.EditorHeight(50, 8, opts); h != 3 {
		t.Fatalf("3-line insert height = %d, want 3", h)
	}

	d.Command("normal")
	if h := d.EditorHeight(50, 8, opts); h != 1 {
		t.Fatalf("ExpandInsert normal height = %d, want 1", h)
	}
	sc := screen.NewScreen(60, 14)
	d.Draw(sc, screen.Rect{W: 60, H: 14}, screen.DefaultPalette(), opts)
	foundPreview := false
	for y := range 14 {
		if strings.Contains(screenRow(sc, y, 60), "line one… (+2L)") {
			foundPreview = true
			break
		}
	}
	if !foundPreview {
		t.Fatal("expected collapsed normal-mode input to render `line one… (+2L)`")
	}

	d.CaretMotion("i", 1)
	if h := d.EditorHeight(50, 8, opts); h != 3 {
		t.Fatalf("re-entered insert height = %d, want 3", h)
	}

	df := New(Prompt{Title: "Ask", Text: "a\nb\nc", ExpandMode: ExpandFocus})
	df.Command("normal")
	if h := df.EditorHeight(50, 8, opts); h != 3 {
		t.Fatalf("ExpandFocus normal height = %d, want 3", h)
	}

	noCompact := opts
	noCompact.CompactFields = false
	if h := d.EditorHeight(50, 8, noCompact); h != 8 {
		t.Fatalf("opt-out CompactFields=false height = %d, want 8", h)
	}
}

func TestInputPillsAndVisualLineReadline(t *testing.T) {
	pal := screen.DefaultPalette()
	raw := "See @/Users/alice/attachments/foo.png now"
	d := New(Prompt{Title: "Reply", Text: raw})
	opts := DefaultOptions()

	sc := screen.NewScreen(70, 14)
	d.Draw(sc, screen.Rect{W: 70, H: 14}, pal, opts)
	foundPill := false
	pillY, pillX := -1, -1
	for y := range 14 {
		row := screenRow(sc, y, 70)
		if strings.Contains(row, "[📎 foo.png]") {
			foundPill = true
			pillY, pillX = y, findRuneCol(sc, y, 70, '[')
			break
		}
	}
	if !foundPill {
		t.Fatal("expected input editor to render compact [📎 foo.png] pill")
	}
	cell := sc.CellAt(pillX, pillY)
	if cell.BG == pal.Focus || cell.BG == pal.FocusBg || cell.FG == pal.Focus {
		t.Fatalf("input pill used Focus color: FG=%v BG=%v", cell.FG, cell.BG)
	}
	if ev := d.Command("submit"); ev != (Submitted{Text: raw}) {
		t.Fatalf("submit = %#v, want verbatim text", ev)
	}

	// Opt-out pills renders raw path.
	noPills := opts
	noPills.Pills = composer.Pills{}
	sc2 := screen.NewScreen(90, 14)
	d.Draw(sc2, screen.Rect{W: 90, H: 14}, pal, noPills)
	foundRaw := false
	for y := range 14 {
		row := screenRow(sc2, y, 90)
		if strings.Contains(row, "@/Users/alice/attachments/foo.png") {
			foundRaw = true
		}
	}
	if !foundRaw {
		t.Fatal("expected opt-out input editor to render verbatim @path")
	}

	// Visual-line readline operations.
	const sample = "0123456789abcdefGHIJK"
	dv := New(Prompt{Title: "Ask", Text: sample})
	sc3 := screen.NewScreen(22, 14)
	dv.Draw(sc3, screen.Rect{W: 22, H: 14}, pal, opts)
	dv.Edit("start")
	if dv.Caret() != 16 {
		t.Fatalf("ctrl+a caret = %d, want 16", dv.Caret())
	}
	dv.Edit("end")
	if dv.Caret() != 21 {
		t.Fatalf("ctrl+e caret = %d, want 21", dv.Caret())
	}
	dv.Edit("kill-start")
	if dv.Text() != "0123456789abcdef" {
		t.Fatalf("ctrl+u text = %q", dv.Text())
	}
	// Opt-out VisualLines=false falls back to logical lines.
	noVis := opts
	noVis.VisualLines = false
	dv2 := New(Prompt{Title: "Ask", Text: sample})
	dv2.Draw(sc3, screen.Rect{W: 22, H: 14}, pal, noVis)
	dv2.Edit("start")
	if dv2.Caret() != 0 {
		t.Fatalf("ctrl+a with VisualLines=false caret = %d, want 0", dv2.Caret())
	}
	if len(DefaultKeys()) == 0 {
		t.Fatal("DefaultKeys should not be empty")
	}
}

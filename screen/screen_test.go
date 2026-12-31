package screen

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestScreenMinimalDiffAndSyncOutput(t *testing.T) {
	scr := NewScreen(120, 40)
	pal := DefaultPalette()

	var out bytes.Buffer
	scr.BeginFrame(pal.Bg)
	scr.DrawText(2, 1, 40, "bright zero-lag", pal.Accent, pal.Bg, 0)
	changed1, bytes1, err := scr.Flush(&out)
	if err != nil {
		t.Fatalf("flush 1: %v", err)
	}
	if changed1 != 120*40 {
		t.Fatalf("first frame should paint all cells, got %d", changed1)
	}
	if !strings.HasPrefix(out.String(), "\x1b[?2026h") || !strings.HasSuffix(out.String(), "\x1b[?2026l") {
		t.Fatalf("missing Mode 2026 sync markers")
	}

	// Second frame changes only 1 character -> diff should be tiny!
	out.Reset()
	scr.BeginFrame(pal.Bg)
	scr.DrawText(2, 1, 40, "bright zero-laX", pal.Accent, pal.Bg, 0)
	changed2, bytes2, err := scr.Flush(&out)
	if err != nil {
		t.Fatalf("flush 2: %v", err)
	}
	if changed2 != 1 {
		t.Fatalf("expected exactly 1 changed cell, got %d", changed2)
	}
	if bytes2 >= bytes1/10 {
		t.Fatalf("expected tiny delta bytes, got %d vs full %d", bytes2, bytes1)
	}
}

func TestScreenZeroLag220x60Budget(t *testing.T) {
	scr := NewScreen(220, 60)
	pal := DefaultPalette()
	var sink bytes.Buffer

	// Warm up first frame
	scr.BeginFrame(pal.Bg)
	scr.DrawBox(Rect{X: 0, Y: 1, W: 160, H: 57}, pal.Border, pal.Surface, true)
	_, _, _ = scr.Flush(&sink)

	// Measure incremental frame update (typical live agent tick)
	start := time.Now()
	const frames = 60
	for i := 0; i < frames; i++ {
		sink.Reset()
		scr.BeginFrame(pal.Bg)
		scr.DrawBox(Rect{X: 0, Y: 1, W: 160, H: 57}, pal.Border, pal.Surface, true)
		scr.DrawText(4, 3+i%40, 120, "agent streaming output tick...", pal.Text, pal.Surface, 0)
		_, _, _ = scr.Flush(&sink)
	}
	perFrame := time.Since(start) / frames
	if perFrame > 5*time.Millisecond {
		t.Fatalf("frame too slow: %v/frame (budget <5ms)", perFrame)
	}
}

func BenchmarkScreenDiff220x60(b *testing.B) {
	scr := NewScreen(220, 60)
	pal := DefaultPalette()
	var sink bytes.Buffer
	scr.BeginFrame(pal.Bg)
	_, _, _ = scr.Flush(&sink)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sink.Reset()
		scr.BeginFrame(pal.Bg)
		scr.DrawText(4, 5, 80, "Step 1: diff frame", pal.Text, pal.Bg, 0)
		_, _, _ = scr.Flush(&sink)
	}
}

func rowText(scr *Screen, y, x0, x1 int) string {
	var b strings.Builder
	for x := x0; x < x1; x++ {
		c := scr.CellAt(x, y)
		if c.Width == 0 {
			continue
		}
		if c.Rune == 0 {
			b.WriteByte(' ')
		} else {
			b.WriteRune(c.Rune)
		}
	}
	return b.String()
}

func TestDrawBadgeZeroAllocsAndLayout(t *testing.T) {
	scr := NewScreen(60, 4)
	pal := DefaultPalette()
	scr.BeginFrame(pal.Bg)

	var hooked string
	var hookedW int
	scr.SetOnDrawBadge(func(x, y, w int, label string) {
		hooked = label
		hookedW = w
	})

	endX := scr.DrawBadge(2, 1, 30, "ACTIVE", pal.Bg, pal.Emerald, true)
	if endX != 10 {
		t.Fatalf("DrawBadge endX = %d, want 10", endX)
	}
	if got := rowText(scr, 1, 2, 10); got != " ACTIVE " {
		t.Fatalf("DrawBadge cells = %q, want %q", got, " ACTIVE ")
	}
	if hooked != "ACTIVE" || hookedW != 8 {
		t.Fatalf("onDrawBadge = (%q, %d), want (%q, 8)", hooked, hookedW, "ACTIVE")
	}

	// Overflow beyond maxX draws nothing and returns x.
	if ox := scr.DrawBadge(25, 1, 30, "TOOLONG", pal.Bg, pal.Emerald, false); ox != 25 {
		t.Fatalf("overflow DrawBadge endX = %d, want 25", ox)
	}

	// Hot path allocates 0.
	scr.SetOnDrawBadge(nil)
	allocs := testing.AllocsPerRun(500, func() {
		scr.DrawBadge(2, 1, 30, "ACTIVE", pal.Bg, pal.Emerald, true)
	})
	if allocs != 0 {
		t.Fatalf("DrawBadge allocated %.2f allocs/op, want 0", allocs)
	}
}

func TestDrawTruncatedEdgeCasesAndZeroAllocs(t *testing.T) {
	scr := NewScreen(40, 4)
	pal := DefaultPalette()

	cases := []struct {
		name     string
		text     string
		maxWidth int
		wantText string
		wantEndX int
	}{
		{"fits", "hello", 10, "hello", 5},
		{"exact", "hello", 5, "hello", 5},
		{"trunc_ascii", "hello world", 5, "hell…", 5},
		{"max_1_fits", "a", 1, "a", 1},
		{"max_1_trunc", "ab", 1, "…", 1},
		{"max_1_wide", "中", 1, "…", 1},
		{"wide_exact", "abc中", 5, "abc中", 5},
		{"wide_trunc_drops_wide", "abc中x", 5, "abc…", 4},
		{"wide_after_4", "abcd中", 5, "abcd…", 5},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			scr.BeginFrame(pal.Bg)
			// Pre-fill cell 4 with sentinel to prove wide-trunc never clobbers cell past ellipsis.
			scr.SetCell(4, 0, scr.CellAt(4, 0))
			endX := scr.DrawTruncated(0, 0, tc.maxWidth, tc.text, pal.Text, pal.Bg, 0)
			if endX != tc.wantEndX {
				t.Fatalf("endX = %d, want %d", endX, tc.wantEndX)
			}
			if got := rowText(scr, 0, 0, endX); got != tc.wantText {
				t.Fatalf("cells = %q, want %q", got, tc.wantText)
			}
		})
	}

	// Verify 0 allocs on both fit and truncate hot paths.
	if allocs := testing.AllocsPerRun(500, func() {
		scr.DrawTruncated(0, 0, 20, "short label", pal.Text, pal.Bg, 0)
	}); allocs != 0 {
		t.Fatalf("DrawTruncated (fit) allocated %.2f allocs/op, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(500, func() {
		scr.DrawTruncated(0, 0, 8, "a much longer label that needs truncation", pal.Text, pal.Bg, 0)
	}); allocs != 0 {
		t.Fatalf("DrawTruncated (truncate) allocated %.2f allocs/op, want 0", allocs)
	}
}

func BenchmarkDrawBadge(b *testing.B) {
	scr := NewScreen(80, 10)
	pal := DefaultPalette()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		scr.DrawBadge(2, 1, 40, "RUNNING", pal.Bg, pal.Emerald, true)
	}
}

func BenchmarkDrawTruncated(b *testing.B) {
	scr := NewScreen(80, 10)
	pal := DefaultPalette()
	long := "Perf Wave 3: single-pass truncation without triple-scanning or string allocations"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		scr.DrawTruncated(2, 1, 24, long, pal.Text, pal.Bg, 0)
	}
}

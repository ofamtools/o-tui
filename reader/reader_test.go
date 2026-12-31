package reader

import (
	"fmt"
	"strings"
	"testing"

	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/screen"
)

func rowText(sc *screen.Screen, y, w int) string {
	var b strings.Builder
	for x := range w {
		if r := sc.CellAt(x, y).Rune; r != 0 {
			b.WriteRune(r)
		}
	}
	return strings.TrimRight(b.String(), " ")
}

func TestReaderMarkdownRenderingToggleAndScrolling(t *testing.T) {
	md := "# Title\n\nSome **bold** text and [docs](https://example.com) with `code`.\n\n- [x] Done\n- [ ] Todo\n\n| A | B |\n|---|---|\n| 1 | 2 |\n\n" +
		strings.Repeat("Paragraph line for scrolling.\n\n", 15)

	v := New(Document{
		Path:      "/tmp/guide.md",
		Subtitle:  "~/tmp",
		Text:      md,
		Truncated: true,
	}, Options{})

	pal := screen.DefaultPalette()
	sc := screen.NewScreen(90, 14)
	v.Settle(90, 14)
	if v.LineCount() < 15 {
		t.Fatalf("expected many laid-out markdown lines, got %d", v.LineCount())
	}
	v.Draw(sc, screen.Rect{X: 0, Y: 0, W: 90, H: 14}, pal)

	header := rowText(sc, 1, 90)
	if !strings.Contains(header, "markdown") || !strings.Contains(header, "guide.md") || !strings.Contains(header, "~/tmp") {
		t.Fatalf("header = %q", header)
	}
	footer := rowText(sc, 12, 90)
	if !strings.Contains(footer, "v as it is") || !strings.Contains(footer, "goes on") {
		t.Fatalf("footer = %q", footer)
	}

	// Verify OSC 8 link was attached on the rendered [docs](https://example.com) span.
	foundLink := false
	for y := 3; y < 12; y++ {
		for x := 2; x < 88; x++ {
			if lnk, ok := sc.LinkAt(x, y); ok && lnk.URI == "https://example.com" {
				foundLink = true
				break
			}
		}
	}
	if !foundLink {
		t.Fatal("expected OSC 8 hyperlink for markdown link")
	}

	// PageDown & PageUp scroll smoothly and update Cursor().
	v.Command("page_down")
	if v.Top() == 0 || v.Cursor().At != v.Top() {
		t.Fatalf("after page_down top=%d cursor=%+v", v.Top(), v.Cursor())
	}
	v.Command("page_up")
	if v.Top() != 0 {
		t.Fatalf("after page_up top=%d, want 0", v.Top())
	}

	// Switch toggles to plain ("as it is") and locks out external SetPlain.
	v.Command("switch")
	if !v.Plain() || !v.Chosen() {
		t.Fatal("switch should enable plain and mark chosen")
	}
	v.SetPlain(false)
	if !v.Plain() {
		t.Fatal("SetPlain must not override user's explicit toggle")
	}
	v.Draw(sc, screen.Rect{X: 0, Y: 0, W: 90, H: 14}, pal)
	if hdr := rowText(sc, 1, 90); !strings.Contains(hdr, "markdown, as it is") {
		t.Fatalf("plain header = %q", hdr)
	}

	// Events.
	if ev := v.Command("close"); ev != (Close{}) {
		t.Fatalf("close = %#v", ev)
	}
	if ev := v.Command("copy_path"); ev != (Action{Name: "copy_path", Path: "/tmp/guide.md"}) {
		t.Fatalf("copy_path = %#v", ev)
	}
	if len(DefaultKeys()) == 0 {
		t.Fatal("DefaultKeys should not be empty")
	}
}

type stubContent struct {
	fmt   string
	lines []string
}

func (s stubContent) Format() string { return s.fmt }
func (s stubContent) Len() int       { return len(s.lines) }
func (s stubContent) Draw(scr *screen.Screen, i, x, y, w int, fg, bg vt.Color, _ screen.Palette) {
	scr.DrawTruncated(x, y, w, s.lines[i], fg, bg, 0)
}

func TestReaderCustomLayoutHook(t *testing.T) {
	v := New(Document{Title: "data.json", Text: `{"a":1}`}, Options{
		Layout: func(doc Document, width int, plain bool) Content {
			return stubContent{fmt: "json", lines: []string{fmt.Sprintf("custom(%d,%v): %s", width, plain, doc.Text)}}
		},
	})
	sc := screen.NewScreen(60, 10)
	v.Draw(sc, screen.Rect{W: 60, H: 10}, screen.DefaultPalette())
	if hdr := rowText(sc, 1, 60); !strings.Contains(hdr, "json") || !strings.Contains(hdr, "data.json") {
		t.Fatalf("custom header = %q", hdr)
	}
	if body := rowText(sc, 3, 60); !strings.Contains(body, `custom(56,false): {"a":1}`) {
		t.Fatalf("custom body = %q", body)
	}
}

func TestReaderMarkdownBlocksAndEmptyFile(t *testing.T) {
	// Empty document shows muted placeholder.
	empty := New(Document{Path: "empty.txt", Text: "   \n"}, Options{})
	sc := screen.NewScreen(60, 10)
	empty.Draw(sc, screen.Rect{W: 60, H: 10}, screen.DefaultPalette())
	if row := rowText(sc, 3, 60); !strings.Contains(row, "The file is empty") {
		t.Fatalf("empty row = %q", row)
	}

	// Rich blocks: callout, blockquote, code block, lists, divider, XML block.
	rich := strings.Join([]string{
		"> [!WARNING] Heads up",
		"> Watch out for **sharp** edges.",
		"",
		"> A plain blockquote",
		"",
		"```go",
		"fmt.Println(42)",
		"```",
		"",
		"---",
		"",
		"1. First item",
		"2. Second item",
		"- Bullet",
		"",
		"<note>",
		"Inside XML",
		"</note>",
	}, "\n")
	v := New(Document{Path: "notes.md", Text: rich}, Options{})
	v.Settle(64, 30)
	if v.LineCount() < 12 {
		t.Fatalf("expected >= 12 lines for rich markdown, got %d", v.LineCount())
	}
	sc2 := screen.NewScreen(64, 30)
	v.Draw(sc2, screen.Rect{W: 64, H: 30}, screen.DefaultPalette())
	var joined strings.Builder
	for y := 3; y < 28; y++ {
		joined.WriteString(rowText(sc2, y, 64))
		joined.WriteByte('\n')
	}
	all := joined.String()
	for _, want := range []string{"WARNING · Heads up", "sharp", "plain blockquote", "fmt.Println(42)", "1. First item", "• Bullet", "<note>", "Inside XML"} {
		if !strings.Contains(all, want) {
			t.Errorf("rich markdown render missing %q:\n%s", want, all)
		}
	}
}

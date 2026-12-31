package markdown

import (
	"slices"
	"strings"
	"testing"
)

func TestParseTypedBlockComponents(t *testing.T) {
	doc := strings.Join([]string{
		"# Top Heading",
		"## Sub Heading",
		"",
		"| Name | Count | Align |",
		"|:---|---:|:---:|",
		"| Tea | 3 | ok |",
		"",
		"```go",
		"func main() {}",
		"```",
		"",
		"> [!WARNING] Watch out",
		"> Check the config",
		"",
		"> Plain quote",
		"",
		"- [ ] First task",
		"- [x] Done task",
		"",
		"- Bullet A",
		"  - Nested B",
		"",
		"1. Step one",
		"2. Step two",
		"",
		"---",
		"",
		"```go read=12",
		"package main",
		"```",
		"",
		"Plain paragraph line",
	}, "\n")

	blocks := Parse(doc)
	var kinds []BlockKind
	for _, b := range blocks {
		if b.Kind() != KindBlank {
			kinds = append(kinds, b.Kind())
		}
	}
	want := []BlockKind{
		KindHeading,
		KindHeading,
		KindTable,
		KindCodeBlock,
		KindCallout,
		KindBlockquote,
		KindChecklist,
		KindList,
		KindList,
		KindDivider,
		KindFileBlock,
		KindParagraph,
	}
	if !slices.Equal(kinds, want) {
		t.Fatalf("got kinds %v, want %v", kinds, want)
	}

	for _, b := range blocks {
		switch x := b.(type) {
		case Table:
			if !x.HasHeader || len(x.Aligns) != 3 || x.Aligns[0] != AlignLeft || x.Aligns[1] != AlignRight || x.Aligns[2] != AlignCenter {
				t.Errorf("unexpected table parse: %+v", x)
			}
		case Checklist:
			if len(x.Items) != 2 || x.Items[0].LineIdx != 16 || x.Items[0].Checked || x.Items[1].LineIdx != 17 || !x.Items[1].Checked {
				t.Errorf("unexpected checklist items: %+v", x.Items)
			}
		case Callout:
			if x.CalloutKind != "WARNING" || x.Title != "Watch out" || len(x.Lines) != 1 || x.Lines[0] != "Check the config" {
				t.Errorf("unexpected callout: %+v", x)
			}
		case FileBlock:
			if !strings.Contains(x.Raw, "read=12") || !strings.Contains(x.Raw, "package main") {
				t.Errorf("unexpected file block: %+v", x)
			}
		}
	}

	checks := Checks(doc)
	if len(checks) != 2 || checks[0].Text != "First task" || !checks[1].Checked {
		t.Errorf("Checks() = %+v", checks)
	}
}

func TestInlineFormattingLinksAndXML(t *testing.T) {
	spans := Inline("See **bold**, *it*, ***both***, `code`, [Docs](https://example.com), and https://a.dev/x.")
	check := func(text, look, uri string) {
		t.Helper()
		if !slices.Contains(spans, Span{Text: text, Look: look, URI: uri}) {
			t.Errorf("missing span {%q %q %q} in %+v", text, look, uri, spans)
		}
	}
	check("bold", "bold", "")
	check("it", "italic", "")
	check("both", "bold-italic", "")
	check("code", "code", "")
	check("Docs", "link", "https://example.com")
	check("https://a.dev/x", "link", "https://a.dev/x")

	if got := Unmarked("**hello** `world`"); got != "hello world" {
		t.Errorf("Unmarked = %q, want %q", got, "hello world")
	}
	if got := FirstURL("Open [Guide](docs/guide.md)"); got != "docs/guide.md" {
		t.Errorf("FirstURL = %q, want docs/guide.md", got)
	}
	if got := FirstURL("Visit https://example.com/path."); got != "https://example.com/path" {
		t.Errorf("bare FirstURL = %q, want trimmed url", got)
	}

	xmlSpans := Inline(`Check <note prio="1">**very** ` + "`fast`" + `</note> now.`)
	if !slices.Contains(xmlSpans, Span{Text: `‹note prio="1"› `, Look: "orchid"}) ||
		!slices.Contains(xmlSpans, Span{Text: "very", Look: "bold"}) ||
		!slices.Contains(xmlSpans, Span{Text: "fast", Look: "code"}) ||
		!slices.Contains(xmlSpans, Span{Text: " ‹/note›", Look: "plum"}) {
		t.Errorf("inline XML spans unexpected: %+v", xmlSpans)
	}

	inCode := Inline("`<tag>raw</tag>`")
	if len(inCode) != 1 || inCode[0] != (Span{Text: "<tag>raw</tag>", Look: "code"}) {
		t.Errorf("XML in code span unexpected: %+v", inCode)
	}
}

func TestXMLBlockMultiLineNestedAndCodeFence(t *testing.T) {
	md := strings.Join([]string{
		`<task-notification id="42">`,
		"## Build finished",
		"```xml",
		"</task-notification>",
		"```",
		"<task-notification>nested</task-notification>",
		"</task-notification>",
	}, "\n")
	blocks := Parse(md)
	if len(blocks) != 1 {
		t.Fatalf("expected 1 XMLBlock, got %d: %+v", len(blocks), blocks)
	}
	xb, ok := blocks[0].(XMLBlock)
	if !ok {
		t.Fatalf("expected XMLBlock, got %T", blocks[0])
	}
	if xb.Tag != "task-notification" || xb.Attrs != `id="42"` {
		t.Errorf("unexpected XMLBlock header: %+v", xb)
	}
	if len(xb.Blocks) != 3 || xb.Blocks[0].Kind() != KindHeading || xb.Blocks[1].Kind() != KindCodeBlock || xb.Blocks[2].Kind() != KindXMLBlock {
		t.Errorf("unexpected inner blocks: %+v", xb.Blocks)
	}
}

func TestSpreadSpansAndCarryPills(t *testing.T) {
	spans := Inline("**alpha beta** gamma")
	spread := SpreadSpans(spans, []string{"alpha", "beta gamma"})
	if len(spread) != 2 {
		t.Fatalf("spread len = %d, want 2", len(spread))
	}
	if PlainText(spread[0]) != "alpha" || spread[0][0].Look != "bold" {
		t.Errorf("line 0 unexpected: %+v", spread[0])
	}
	if PlainText(spread[1]) != "beta gamma" || spread[1][0].Look != "bold" || spread[1][1].Look != "" {
		t.Errorf("line 1 unexpected: %+v", spread[1])
	}

	// nil carry leaves lines untouched
	if got := CarryPills(spread, nil); PlainText(got[0]) != "alpha" {
		t.Errorf("nil CarryPills altered line 0: %+v", got[0])
	}

	// custom carry closes open '[' across wrapped spans and re-opens it on the next span
	wrapped := [][]Span{
		{{Text: "see [pill"}},
		{{Text: "name] done"}},
	}
	carry := func(texts []string) []string {
		open := false
		out := make([]string, len(texts))
		for i, s := range texts {
			if open {
				s = "[" + s
			}
			if idx := strings.LastIndexAny(s, "[]"); idx >= 0 {
				open = s[idx] == '['
			}
			if open {
				s += "]"
			}
			out[i] = s
		}
		return out
	}
	carried := CarryPills(wrapped, carry)
	if carried[0][0].Text != "see [pill]" || carried[1][0].Text != "[name] done" {
		t.Errorf("CarryPills = %+v", carried)
	}
}

func TestFenceTracksOpenAndClose(t *testing.T) {
	var f Fence
	if mark, code := f.Next("plain"); mark || code {
		t.Errorf("plain: mark=%v code=%v", mark, code)
	}
	if mark, code := f.Next("```go"); !mark || code {
		t.Errorf("open: mark=%v code=%v", mark, code)
	}
	if mark, code := f.Next("x := 1"); mark || !code {
		t.Errorf("body: mark=%v code=%v", mark, code)
	}
	if mark, code := f.Next("```"); !mark || code {
		t.Errorf("close: mark=%v code=%v", mark, code)
	}
	if mark, code := f.Next("after"); mark || code {
		t.Errorf("after: mark=%v code=%v", mark, code)
	}
}

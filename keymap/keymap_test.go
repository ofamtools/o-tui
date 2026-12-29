package keymap_test

import (
	"testing"

	okey "ofam.dev/o-tui/key"
	"ofam.dev/o-tui/keymap"
)

func TestResolverChordsAndMinorPrecedence(t *testing.T) {
	r := keymap.NewResolver([]keymap.Binding{
		{ID: "nav.top", Key: "g g", Mode: "normal", Action: "nav.top"},
		{ID: "global.q", Key: "q", Mode: "normal", Action: "app.quit"},
		{ID: "tool.fmt", Key: "f", Mode: "minor.tool.json", Action: "json.format", When: "page==json"},
		{ID: "tool.q", Key: "q", Mode: "minor.tool.json", Action: "json.close"},
	}, nil)

	f := keymap.Facts{MajorMode: "normal", MinorModes: []string{"minor.tool.json"}, Page: "json"}

	// Minor mode shadows global q via ContextChain rank.
	res := r.Match(okey.Key{Name: "q"}, f)
	if !res.Matched || res.Binding.Action != "json.close" {
		t.Fatalf("expected minor json.close, got %+v", res)
	}

	// Chord prefix `g g`.
	p1 := r.Match(okey.Key{Name: "g"}, f)
	if !p1.Pending || r.Pending() != "g" {
		t.Fatalf("expected pending g, got %+v", p1)
	}
	p2 := r.Match(okey.Key{Name: "g"}, f)
	if !p2.Matched || p2.Binding.Action != "nav.top" {
		t.Fatalf("expected nav.top, got %+v", p2)
	}

	// AnalyzeGaps detects the minor encroachment on global q!
	gaps := keymap.AnalyzeGaps(r.AllBindings(), keymap.GapOptions{
		ShellGlobalKeys: []string{"esc", "1", "2"},
	})
	if len(gaps.MinorEncroachments) != 1 || gaps.MinorEncroachments[0].Key != "q" {
		t.Fatalf("expected 1 encroachment on q, got %+v", gaps.MinorEncroachments)
	}
}

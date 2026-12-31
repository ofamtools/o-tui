package keymap

import "testing"

func TestCompiledWhenMatchesEvalWhenSourceAndZeroAllocs(t *testing.T) {
	expressions := []string{
		"",
		"   ",
		"filtering",
		"!filtering",
		"!!filtering",
		"page==tasks",
		"page != 'feed'",
		`page == "tasks" && !overlayOpen`,
		"page==feed || page==tasks && minor:minor.task",
		"minor:minor.pane && !minor:minor.task",
		"hasProp:url && hasPropType:url",
		"!hasProp:missing || hasPropType:email",
		"hasPropType:path && !filtering || page==tasks && flagA",
		"flagA && && !flagB",
		"flagMissing || ",
		" || flagMissing",
		"majorMode==normal && !overlayOpen && !filtering",
		"strFlag",
		"!strFlag",
	}

	factSets := []Facts{
		{},
		{
			MajorMode:        "normal",
			Page:             "tasks",
			MinorModes:       []string{"minor.task", "minor.page.tasks"},
			FocusedProps:     []string{"url", "title"},
			FocusedPropTypes: []string{"url", "text"},
			Flags:            map[string]bool{"filtering": false, "overlayOpen": false, "flagA": true},
			Strings:          map[string]string{"strFlag": "nonempty"},
		},
		{
			MajorMode:        "insert",
			Page:             "feed",
			MinorModes:       []string{"minor.pane"},
			FocusedProps:     []string{"path"},
			FocusedPropTypes: []string{"path"},
			Flags:            map[string]bool{"filtering": true, "overlayOpen": true, "flagB": true},
		},
		{
			MajorMode: "normal",
			Page:      "settings",
			Flags:     map[string]bool{"hasProp:url": true, "hasPropType:email": true},
		},
	}

	for _, expr := range expressions {
		compiled := compileWhen(expr)
		for fi, f := range factSets {
			want := EvalWhenSource(expr, &f)
			gotCompiled := evalCompiledWhen(compiled, &f)
			gotEvalWhen := EvalWhen(expr, f)
			if gotCompiled != want {
				t.Errorf("expr=%q facts[%d]: evalCompiledWhen=%v, EvalWhenSource=%v", expr, fi, gotCompiled, want)
			}
			if gotEvalWhen != want {
				t.Errorf("expr=%q facts[%d]: EvalWhen=%v, EvalWhenSource=%v", expr, fi, gotEvalWhen, want)
			}
		}
		if got, want := evalCompiledWhen(compiled, nil), EvalWhenSource(expr, nil); got != want {
			t.Errorf("expr=%q nil facts: evalCompiledWhen=%v, EvalWhenSource=%v", expr, got, want)
		}
	}

	// Verify 0 allocations in EvalWhen, EvalWhenSource, and pre-compiled evaluation.
	hotExpr := `page == "tasks" && !overlayOpen && minor:minor.task && hasProp:url && hasPropType:url || flagB`
	hotFacts := factSets[1]
	var hotSource FactSource = &hotFacts
	hotCompiled := compileWhen(hotExpr)

	if allocs := testing.AllocsPerRun(200, func() {
		if !EvalWhen(hotExpr, hotFacts) {
			t.Fatal("expected true")
		}
	}); allocs != 0 {
		t.Fatalf("EvalWhen allocated %.2f allocs/op, want 0", allocs)
	}

	if allocs := testing.AllocsPerRun(200, func() {
		if !EvalWhenSource(hotExpr, hotSource) {
			t.Fatal("expected true")
		}
	}); allocs != 0 {
		t.Fatalf("EvalWhenSource allocated %.2f allocs/op, want 0", allocs)
	}

	if allocs := testing.AllocsPerRun(200, func() {
		if !evalCompiledWhen(hotCompiled, hotSource) {
			t.Fatal("expected true")
		}
	}); allocs != 0 {
		t.Fatalf("evalCompiledWhen allocated %.2f allocs/op, want 0", allocs)
	}
}

func BenchmarkEvalWhenCompiled(b *testing.B) {
	expr := `page == "tasks" && !overlayOpen && minor:minor.task && hasProp:url && hasPropType:url || flagB`
	f := Facts{
		MajorMode:        "normal",
		Page:             "tasks",
		MinorModes:       []string{"minor.task"},
		FocusedProps:     []string{"url"},
		FocusedPropTypes: []string{"url"},
		Flags:            map[string]bool{"overlayOpen": false},
	}
	var src FactSource = &f
	compiled := compileWhen(expr)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if !evalCompiledWhen(compiled, src) {
			b.Fatal("unexpected false")
		}
	}
}

func BenchmarkEvalWhen(b *testing.B) {
	expr := `page == "tasks" && !overlayOpen && minor:minor.task && hasProp:url && hasPropType:url || flagB`
	f := Facts{
		MajorMode:        "normal",
		Page:             "tasks",
		MinorModes:       []string{"minor.task"},
		FocusedProps:     []string{"url"},
		FocusedPropTypes: []string{"url"},
		Flags:            map[string]bool{"overlayOpen": false},
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if !EvalWhen(expr, f) {
			b.Fatal("unexpected false")
		}
	}
}

package keymap_test

import (
	"slices"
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

func TestFourRestoredRulesAndNewFeatures(t *testing.T) {
	defaults := []keymap.Binding{
		{ID: "fold.all", Key: "z a", Mode: "normal", Action: "fold.all"},
		{ID: "archive", Key: "d", Mode: "normal", Action: "record.archive"},
		{ID: "a.r", Key: "r", Mode: "minor.task", Action: "task.run"},
		{ID: "b.r", Key: "r", Mode: "minor.pane", Action: "pane.restart"},
		{ID: "page.r", Key: "r", Mode: "minor.page.tasks", Action: "tasks.refresh"},
		{ID: "global.r", Key: "r", Mode: "normal", Action: "global.refresh"},
	}
	overrides := []keymap.Override{
		{Binding: keymap.Binding{ID: "custom.y", Key: "Y", Mode: "normal", Action: "custom.help"}},
	}
	r := keymap.NewResolver(defaults, overrides)
	f := keymap.Facts{MajorMode: "normal", Page: "tasks", MinorModes: []string{"minor.pane", "minor.task", "minor.page.tasks"}}

	// Rule 1: Failed chord cancels without falling through to trailing key `d`.
	if m1 := r.Feed("z", f); !m1.Pending {
		t.Fatalf("expected pending on z, got %+v", m1)
	}
	// Rule 2: Reload preserves in-progress pending chord.
	r.Reload(defaults, overrides)
	if r.Pending() != "z" {
		t.Fatalf("Reload cleared pending chord: %q", r.Pending())
	}
	m2 := r.Feed("d", f)
	if m2.Matched || m2.Pending || !m2.Cancelled || m2.Sequence != "z d" {
		t.Fatalf("failed chord z d must return Cancelled=true, got %+v", m2)
	}

	// Rule 3: Stacked minor-mode order lets earlier minor mode (`minor.pane`) win over `minor.task`.
	if m := r.Feed("r", f); !m.Matched || m.Binding.Action != "pane.restart" {
		t.Fatalf("expected earlier minor.pane to win, got %+v", m)
	}
	fRev := keymap.Facts{MajorMode: "normal", Page: "tasks", MinorModes: []string{"minor.task", "minor.pane"}}
	if m := r.Feed("r", fRev); !m.Matched || m.Binding.Action != "task.run" {
		t.Fatalf("expected earlier minor.task to win, got %+v", m)
	}

	// Rule 4: ActiveBindings deduplicates by winning key, and HasCustomMatch detects user overrides.
	active := r.ActiveBindings(f)
	rCount := 0
	for _, b := range active {
		if b.Key == "r" {
			rCount++
			if b.Action != "pane.restart" {
				t.Fatalf("expected winning r=pane.restart, got %+v", b)
			}
		}
	}
	if rCount != 1 {
		t.Fatalf("ActiveBindings returned %d entries for key r, want 1", rCount)
	}
	if !r.HasCustomMatch("Y", f) || r.HasCustomMatch("d", f) {
		t.Fatalf("HasCustomMatch mismatch")
	}

	// KeyFor + CompactKey.
	if got := r.KeyFor("custom.help", "normal", keymap.Facts{}); got != "Y" {
		t.Fatalf("KeyFor(custom.help) = %q, want Y", got)
	}
	if got := keymap.CompactKey("ctrl+a d"); got != "^a d" {
		t.Fatalf("CompactKey = %q, want ^a d", got)
	}

	// CanMeet + ScopeLabel.
	if keymap.ScopeLabel(keymap.ScopeNoun) != "this record" {
		t.Fatalf("ScopeLabel(ScopeNoun) = %q, want this record", keymap.ScopeLabel(keymap.ScopeNoun))
	}
	if !keymap.CanMeet(keymap.Binding{Mode: "minor.page.tasks"}, keymap.Binding{Mode: "minor.task"}) {
		t.Fatalf("page minor mode and noun minor mode should meet")
	}
	if keymap.CanMeet(keymap.Binding{Mode: "minor.page.tasks"}, keymap.Binding{Mode: "minor.page.feed"}) {
		t.Fatalf("two page minor modes must not meet")
	}

	// AnalyzeGaps options: VT ctrl aliases, f1..f20, live-pane mode, tool clashes.
	rep := keymap.AnalyzeGaps([]keymap.Binding{
		{Key: "x", Mode: "normal", When: "page==tasks", Action: "page.only"},
		{Key: "g h", Mode: "normal", Action: "global.chord"},
		{Key: "g", Mode: "minor.task", Action: "minor.single"},
		{Key: "g x", Mode: "minor.task", Action: "minor.chord"},
		{Key: "ctrl+a", Mode: "minor.pane.live", Action: "live.prefix"},
		{Key: "ctrl+a d", Mode: "minor.pane.live", Action: "live.detach"},
		{Key: "ctrl+a", Mode: "terminal", Action: "terminal.prefix"},
		{Key: "f14", Mode: "normal", Action: "global.fn"},
	}, keymap.GapOptions{
		ExcludeVTCtrlAliases: true,
		MaxFunctionKey:       20,
		LivePaneMode:         "minor.pane.live",
	})
	if slices.Contains(rep.OpenCtrl, "ctrl+m") || !slices.Contains(rep.OpenFunction, "f20") || slices.Contains(rep.OpenFunction, "f14") {
		t.Fatalf("GapOptions failed: OpenCtrl=%v OpenFunction=%v", rep.OpenCtrl, rep.OpenFunction)
	}
	if len(rep.MinorEncroachments) != 1 || rep.MinorEncroachments[0].Action != "minor.single" {
		t.Fatalf("unexpected MinorEncroachments: %+v", rep.MinorEncroachments)
	}
}

func TestSubPageMinorModeHelpers(t *testing.T) {
	cases := []struct {
		mode      string
		wantPage  bool
		wantSub   bool
		wantOwner string
		wantOK    bool
		wantScope keymap.Scope
	}{
		{"minor.page.data", true, false, "data", true, keymap.ScopePage},
		{"minor.page.data.table", true, true, "data", true, keymap.ScopePage},
		{"minor.page.focus.welcome", true, true, "focus", true, keymap.ScopePage},
		{"minor.page.data.table.cell", true, true, "data", true, keymap.ScopePage},
		{"minor.page", false, false, "", false, keymap.ScopeNoun},
		{"minor.page.", true, false, "", false, keymap.ScopePage},
		{"minor.page.data.", true, false, "data", true, keymap.ScopePage},
		{"minor.task", false, false, "", false, keymap.ScopeNoun},
		{"normal", false, false, "", false, keymap.ScopeGlobal},
		{"", false, false, "", false, keymap.ScopeGlobal},
	}
	for _, tc := range cases {
		if got := keymap.IsPageMinorMode(tc.mode); got != tc.wantPage {
			t.Errorf("IsPageMinorMode(%q) = %v, want %v", tc.mode, got, tc.wantPage)
		}
		if got := keymap.IsSubPageMinorMode(tc.mode); got != tc.wantSub {
			t.Errorf("IsSubPageMinorMode(%q) = %v, want %v", tc.mode, got, tc.wantSub)
		}
		owner, ok := keymap.PageMinorModeOwner(tc.mode)
		if owner != tc.wantOwner || ok != tc.wantOK {
			t.Errorf("PageMinorModeOwner(%q) = (%q, %v), want (%q, %v)", tc.mode, owner, ok, tc.wantOwner, tc.wantOK)
		}
		if got := keymap.BindingScope(keymap.Binding{Mode: tc.mode}); got != tc.wantScope {
			t.Errorf("BindingScope(%q) = %v, want %v", tc.mode, got, tc.wantScope)
		}
	}
}

func TestSubPageMinorModePrecedence(t *testing.T) {
	r := keymap.NewResolver([]keymap.Binding{
		{ID: "global.x", Key: "x", Mode: "normal", Action: "global.x"},
		{ID: "page.x", Key: "x", Mode: "minor.page.data", Action: "data.page.x"},
		{ID: "sub.table.x", Key: "x", Mode: "minor.page.data.table", Action: "data.table.x"},
		{ID: "sub.nouns.x", Key: "x", Mode: "minor.page.data.nouns", Action: "data.nouns.x"},
		{ID: "noun.task.x", Key: "x", Mode: "minor.task", Action: "task.x"},
		{ID: "dot.x", Key: "x", Mode: "normal", When: "dotFocused", Action: "dot.x"},
		{ID: "page.only.p", Key: "p", Mode: "minor.page.data", Action: "data.page.p"},
	}, nil)

	// Sub-page minor mode (rank 3) beats parent page minor mode (rank 4) and global (rank 6).
	fTable := keymap.Facts{
		MajorMode:  "normal",
		Page:       "data",
		MinorModes: []string{"minor.page.data", "minor.page.data.table"},
	}
	if m := r.Feed("x", fTable); !m.Matched || m.Binding.Action != "data.table.x" {
		t.Fatalf("expected minor.page.data.table to beat minor.page.data, got %+v", m)
	}
	// Parent page binding still resolves when sub-page does not bind key `p`.
	if m := r.Feed("p", fTable); !m.Matched || m.Binding.Action != "data.page.p" {
		t.Fatalf("expected fallback to parent minor.page.data on key p, got %+v", m)
	}

	// Sub-page minor mode must NOT auto-activate from Page=="data" alone; parent page wins instead.
	fPageOnly := keymap.Facts{
		MajorMode: "normal",
		Page:      "data",
	}
	if m := r.Feed("x", fPageOnly); !m.Matched || m.Binding.Action != "data.page.x" {
		t.Fatalf("expected minor.page.data without sub-page in MinorModes, got %+v", m)
	}

	// Noun minor mode (rank 2) still beats sub-page minor mode (rank 3).
	fTaskOnTable := keymap.Facts{
		MajorMode:  "normal",
		Page:       "data",
		MinorModes: []string{"minor.page.data", "minor.page.data.table", "minor.task"},
	}
	if m := r.Feed("x", fTaskOnTable); !m.Matched || m.Binding.Action != "task.x" {
		t.Fatalf("expected minor.task (rank 2) to beat minor.page.data.table (rank 3), got %+v", m)
	}

	// Rank 1 (dotFocused) beats noun minor mode (rank 2) and sub-page minor mode (rank 3).
	fDot := keymap.Facts{
		MajorMode:  "normal",
		Page:       "data",
		MinorModes: []string{"minor.page.data", "minor.page.data.table", "minor.task"},
		Flags:      map[string]bool{"dotFocused": true},
	}
	if m := r.Feed("x", fDot); !m.Matched || m.Binding.Action != "dot.x" {
		t.Fatalf("expected dotFocused (rank 1) to beat minor.task and sub-page, got %+v", m)
	}
}

func TestSubPageCanMeet(t *testing.T) {
	cases := []struct {
		name string
		a, b keymap.Binding
		want bool
	}{
		{
			name: "sibling sub-pages on same page never co-occur",
			a:    keymap.Binding{Mode: "minor.page.data.nouns"},
			b:    keymap.Binding{Mode: "minor.page.data.table"},
			want: false,
		},
		{
			name: "sub-pages on different pages never co-occur",
			a:    keymap.Binding{Mode: "minor.page.data.table"},
			b:    keymap.Binding{Mode: "minor.page.focus.welcome"},
			want: false,
		},
		{
			name: "sub-page and different parent page never co-occur",
			a:    keymap.Binding{Mode: "minor.page.data.table"},
			b:    keymap.Binding{Mode: "minor.page.focus"},
			want: false,
		},
		{
			name: "parent page and child sub-page can co-occur",
			a:    keymap.Binding{Mode: "minor.page.data"},
			b:    keymap.Binding{Mode: "minor.page.data.table"},
			want: true,
		},
		{
			name: "child sub-page and parent page can co-occur (symmetric)",
			a:    keymap.Binding{Mode: "minor.page.data.table"},
			b:    keymap.Binding{Mode: "minor.page.data"},
			want: true,
		},
		{
			name: "sub-page and noun minor mode can co-occur",
			a:    keymap.Binding{Mode: "minor.page.data.table"},
			b:    keymap.Binding{Mode: "minor.task"},
			want: true,
		},
		{
			name: "sub-page sets f.Page to owner so page==data matches",
			a:    keymap.Binding{Mode: "minor.page.data.table"},
			b:    keymap.Binding{Mode: "normal", When: "page==data"},
			want: true,
		},
		{
			name: "sub-page sets f.Page to owner so page==tasks rejects",
			a:    keymap.Binding{Mode: "minor.page.data.table"},
			b:    keymap.Binding{Mode: "normal", When: "page==tasks"},
			want: false,
		},
		{
			name: "parent and child with contradicting when clauses cannot meet",
			a:    keymap.Binding{Mode: "minor.page.data", When: "filtering"},
			b:    keymap.Binding{Mode: "minor.page.data.table", When: "!filtering"},
			want: false,
		},
	}
	for _, tc := range cases {
		if got := keymap.CanMeet(tc.a, tc.b); got != tc.want {
			t.Errorf("%s: CanMeet(%+v, %+v) = %v, want %v", tc.name, tc.a, tc.b, got, tc.want)
		}
	}
}

func TestShadowsCleanly(t *testing.T) {
	cases := []struct {
		name string
		a, b keymap.Binding
		want bool
	}{
		{
			name: "ScopeNoun vs ScopePage",
			a:    keymap.Binding{Mode: "minor.task"},
			b:    keymap.Binding{Mode: "minor.page.tasks"},
			want: true,
		},
		{
			name: "ScopeNoun vs sub-page ScopePage",
			a:    keymap.Binding{Mode: "minor.task"},
			b:    keymap.Binding{Mode: "minor.page.data.table"},
			want: true,
		},
		{
			name: "ScopePage vs ScopeGlobal",
			a:    keymap.Binding{Mode: "minor.page.data"},
			b:    keymap.Binding{Mode: "normal"},
			want: true,
		},
		{
			name: "sub-page vs ScopeGlobal",
			a:    keymap.Binding{Mode: "minor.page.data.table"},
			b:    keymap.Binding{Mode: "normal"},
			want: true,
		},
		{
			name: "sub-page vs its parent page",
			a:    keymap.Binding{Mode: "minor.page.data.table"},
			b:    keymap.Binding{Mode: "minor.page.data"},
			want: true,
		},
		{
			name: "parent page vs its sub-page (symmetric)",
			a:    keymap.Binding{Mode: "minor.page.data"},
			b:    keymap.Binding{Mode: "minor.page.data.table"},
			want: true,
		},
		{
			name: "dotFocused vs ScopePage",
			a:    keymap.Binding{Mode: "normal", When: "dotFocused"},
			b:    keymap.Binding{Mode: "minor.page.data"},
			want: true,
		},
		{
			name: "dotFocused (rank 1) vs noun minor mode (rank 2)",
			a:    keymap.Binding{Mode: "normal", When: "dotFocused"},
			b:    keymap.Binding{Mode: "minor.task"},
			want: true,
		},
		{
			name: "minor.pane.live (rank 1) vs minor.pane (rank 2)",
			a:    keymap.Binding{Mode: "minor.pane.live"},
			b:    keymap.Binding{Mode: "minor.pane"},
			want: true,
		},
		{
			name: "liveAttach (rank 1) vs global normal (rank 6)",
			a:    keymap.Binding{Mode: "normal", When: "liveAttach"},
			b:    keymap.Binding{Mode: "normal"},
			want: true,
		},
		{
			name: "finding (rank 1) vs global normal (rank 6)",
			a:    keymap.Binding{Mode: "normal", When: "finding"},
			b:    keymap.Binding{Mode: "normal"},
			want: true,
		},
		{
			name: "two minor.page.data peers do not shadow cleanly",
			a:    keymap.Binding{Mode: "minor.page.data", Action: "a"},
			b:    keymap.Binding{Mode: "minor.page.data", Action: "b"},
			want: false,
		},
		{
			name: "two sibling sub-page peers do not shadow cleanly",
			a:    keymap.Binding{Mode: "minor.page.data.nouns"},
			b:    keymap.Binding{Mode: "minor.page.data.table"},
			want: false,
		},
		{
			name: "sub-page vs different page parent does not shadow cleanly",
			a:    keymap.Binding{Mode: "minor.page.data.table"},
			b:    keymap.Binding{Mode: "minor.page.tasks"},
			want: false,
		},
		{
			name: "two noun minor mode peers do not shadow cleanly",
			a:    keymap.Binding{Mode: "minor.task"},
			b:    keymap.Binding{Mode: "minor.pane"},
			want: false,
		},
		{
			name: "two same noun minor mode bindings do not shadow cleanly",
			a:    keymap.Binding{Mode: "minor.task", Action: "a"},
			b:    keymap.Binding{Mode: "minor.task", Action: "b"},
			want: false,
		},
		{
			name: "two global normal bindings do not shadow cleanly",
			a:    keymap.Binding{Mode: "normal", Action: "a"},
			b:    keymap.Binding{Mode: "normal", Action: "ui.motion"},
			want: false,
		},
		{
			name: "two rank-1 bindings in same scope do not shadow cleanly",
			a:    keymap.Binding{Mode: "normal", When: "liveAttach"},
			b:    keymap.Binding{Mode: "normal", When: "finding"},
			want: false,
		},
	}
	for _, tc := range cases {
		if got := keymap.ShadowsCleanly(tc.a, tc.b); got != tc.want {
			t.Errorf("%s: ShadowsCleanly(%+v, %+v) = %v, want %v", tc.name, tc.a, tc.b, got, tc.want)
		}
	}
}

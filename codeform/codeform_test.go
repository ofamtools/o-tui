package codeform

import (
	"fmt"
	"testing"

	"ofam.dev/o-tui/screen"
)

func sampleModelSpec() Spec {
	return Spec{
		ID:        "form-model",
		Title:     "Model & Harness Config",
		Triggers:  []string{"config", "edit", "model", "c"},
		AutoInfer: true,
		Facets: []Facet{
			{ID: "harness", Label: "Harness", Tone: "cyan", Order: 1},
			{ID: "model", Label: "Model", Tone: "violet", Order: 2},
			{ID: "effort", Label: "Effort", Tone: "amber", Order: 3},
			{ID: "fast", Label: "Speed", Tone: "emerald", Order: 4},
		},
		Options: []Option{
			{Code: "x", Facet: "harness", Value: "codex", Label: "Codex"},
			{Code: "c", Facet: "harness", Value: "claude", Label: "Claude"},
			{Code: "a", Facet: "harness", Value: "antigravity", Label: "Antigravity"},
			{Code: "n", Facet: "model", Value: "neon", Label: "Neon", Requires: map[string][]string{"harness": {"antigravity"}}},
			{Code: "o", Facet: "model", Value: "opus", Label: "Opus", Requires: map[string][]string{"harness": {"claude"}}},
			{Code: "h", Facet: "effort", Value: "high", Label: "High"},
			{Code: "m", Facet: "effort", Value: "medium", Label: "Mid"},
			{Code: "l", Facet: "effort", Value: "low", Label: "Low"},
			{Code: "f", Facet: "fast", Value: "true", Label: "Fast"},
			{Code: "F", Facet: "fast", Value: "false", Label: "Not-fast"},
		},
	}
}

func TestPrefixSacrificeCapacityAndAutoAllocation(t *testing.T) {
	if got := CapacityFor(52, 0); got != 52 {
		t.Fatalf("CapacityFor(52,0) = %d, want 52", got)
	}
	if got := CapacityFor(52, 1); got != 103 {
		t.Fatalf("CapacityFor(52,1) = %d, want 103", got)
	}
	if got := CapacityFor(52, 2); got != 154 {
		t.Fatalf("CapacityFor(52,2) = %d, want 154", got)
	}
	if got := RequiredPrefixes(52, 52); got != 0 {
		t.Fatalf("RequiredPrefixes(52,52) = %d, want 0", got)
	}
	if got := RequiredPrefixes(52, 53); got != 1 {
		t.Fatalf("RequiredPrefixes(52,53) = %d, want 1", got)
	}
	if got := RequiredPrefixes(52, 104); got != 2 {
		t.Fatalf("RequiredPrefixes(52,104) = %d, want 2", got)
	}

	// Build a form with 120 options and zero pre-assigned codes: should sacrifice 2 letters
	// (capacity 154) and assign 120 strictly prefix-free unique codes.
	opts := make([]Option, 120)
	for i := range opts {
		opts[i] = Option{Facet: "item", Value: fmt.Sprintf("v%03d", i), Label: fmt.Sprintf("Option %d", i)}
	}
	c := Compile(Spec{ID: "big", Options: opts})
	if errs := c.ValidationErrors(); len(errs) > 0 {
		t.Fatalf("unexpected validation errors: %v", errs)
	}
	if len(c.SacrificedPrefixes()) != 2 {
		t.Fatalf("sacrificed prefixes = %d, want 2", len(c.SacrificedPrefixes()))
	}
	if c.Capacity() != 154 {
		t.Fatalf("capacity = %d, want 154", c.Capacity())
	}
	seen := map[string]bool{}
	for _, opt := range c.Options() {
		if opt.Code == "" {
			t.Fatalf("option %s got empty code", opt.Value)
		}
		if seen[opt.Code] {
			t.Fatalf("duplicate assigned code %q", opt.Code)
		}
		seen[opt.Code] = true
		// Every code must round-trip cleanly through Eval.
		res := c.Eval(opt.Code)
		if !res.Valid || res.Values["item"].Value != opt.Value {
			t.Fatalf("Eval(%q) = valid:%v val:%q, want %q", opt.Code, res.Valid, res.Values["item"].Value, opt.Value)
		}
	}
}

func TestAbsolutePermutationsAndPrefixedTokens(t *testing.T) {
	spec := sampleModelSpec()
	spec.Prefixes = []rune{'g'}
	spec.Options = append(spec.Options, Option{
		Code: "gp", Facet: "model", Value: "gemini-pro", Label: "Gemini Pro",
		Requires: map[string][]string{"harness": {"antigravity"}},
	})
	c := Compile(spec)

	// All 6 permutations of h, n, a must resolve identically.
	for _, perm := range []string{"hna", "nha", "ahn", "han", "nah", "anh"} {
		res := c.Eval(perm)
		if !res.Valid {
			t.Fatalf("Eval(%q) invalid: unknowns=%v conflicts=%v", perm, res.Unknowns, res.Conflicts)
		}
		if res.Values["harness"].Value != "antigravity" ||
			res.Values["model"].Value != "neon" ||
			res.Values["effort"].Value != "high" {
			t.Fatalf("Eval(%q) = %+v", perm, res.Values)
		}
	}

	// All 6 permutations of 3 tokens where one is a 2-rune prefixed code ("gp").
	for _, perm := range []string{"hgpa", "gpah", "gpha", "agph", "ahgp", "hagp"} {
		res := c.Eval(perm)
		if !res.Valid {
			t.Fatalf("Eval(%q) invalid", perm)
		}
		if res.Values["harness"].Value != "antigravity" ||
			res.Values["model"].Value != "gemini-pro" ||
			res.Values["effort"].Value != "high" {
			t.Fatalf("Eval(%q) = %+v", perm, res.Values)
		}
	}

	// Dangling sacrificed prefix reports PendingPrefix and highlights matching continuations.
	pending := c.Eval("hg")
	if pending.PendingPrefix != 'g' {
		t.Fatalf("PendingPrefix = %q, want 'g'", pending.PendingPrefix)
	}
	foundMatch := false
	for _, os := range pending.Options {
		if os.Option.Code == "gp" && os.MatchesPendingPrefix {
			foundMatch = true
		}
	}
	if !foundMatch {
		t.Fatalf("expected gp to have MatchesPendingPrefix=true")
	}
}

func TestLiveFilteringAndToggleableAutoInfer(t *testing.T) {
	spec := sampleModelSpec()
	c := Compile(spec)

	// Typing only "nh" auto-infers harness=antigravity and dims opus (requires claude).
	res := c.Eval("nh")
	if !res.Valid {
		t.Fatalf("Eval(nh) invalid")
	}
	hv := res.Values["harness"]
	if hv.Value != "antigravity" || !hv.Inferred || hv.Explicit {
		t.Fatalf("expected inferred harness=antigravity, got %+v", hv)
	}
	var opusCompat bool
	for _, os := range res.Options {
		if os.Option.Code == "o" {
			opusCompat = os.Compatible
		}
	}
	if opusCompat {
		t.Fatalf("expected opus to be incompatible/dimmed when antigravity is inferred")
	}

	// With AutoInfer=false (#2 explicit-only), "nh" leaves harness unset!
	spec.AutoInfer = false
	cNoInfer := Compile(spec)
	resNo := cNoInfer.Eval("nh")
	if _, has := resNo.Values["harness"]; has {
		t.Fatalf("expected harness unset when AutoInfer=false, got %+v", resNo.Values["harness"])
	}
}

func TestConflictModesAndStagedMode(t *testing.T) {
	// Replace (default): hl -> low.
	cReplace := Compile(sampleModelSpec())
	r1 := cReplace.Eval("hl")
	if !r1.Valid || r1.Values["effort"].Value != "low" {
		t.Fatalf("replace hl = %+v", r1.Values["effort"])
	}
	if !r1.Tokens[0].Superseded {
		t.Fatalf("expected first token h to be Superseded")
	}

	// Toggle: hh clears effort.
	sToggle := sampleModelSpec()
	sToggle.Conflict = ConflictToggle
	r2 := Compile(sToggle).Eval("hh")
	if _, has := r2.Values["effort"]; has {
		t.Fatalf("toggle hh should clear effort, got %+v", r2.Values["effort"])
	}

	// Error: hl flags conflict and invalidates result.
	sErr := sampleModelSpec()
	sErr.Conflict = ConflictError
	r3 := Compile(sErr).Eval("hl")
	if r3.Valid || len(r3.Conflicts) != 2 {
		t.Fatalf("error mode hl: valid=%v conflicts=%d", r3.Valid, len(r3.Conflicts))
	}

	// Staged mode allows overlapping codes across different facets.
	staged := Compile(Spec{
		ID:          "staged",
		Composition: ModeStaged,
		Facets:      []Facet{{ID: "provider", Order: 1}, {ID: "model", Order: 2}},
		Options: []Option{
			{Code: "a", Facet: "provider", Value: "anthropic"},
			{Code: "a", Facet: "model", Value: "alpha"},
		},
	})
	rs := staged.Eval("aa")
	if !rs.Valid || rs.Values["provider"].Value != "anthropic" || rs.Values["model"].Value != "alpha" {
		t.Fatalf("staged aa = %+v", rs.Values)
	}
}

func TestWeightedUnambiguousFormMatcher(t *testing.T) {
	forms := []FormCandidate{
		{ID: "form-model", Names: []string{"config", "edit", "model", "c"}},
		{ID: "form-task", Names: []string{"task", "t"}},
		{ID: "form-question", Names: []string{"question", "ask", "q"}},
	}
	w := DefaultMatchWeights()

	// Exact match.
	if out := MatchForm("c", forms, w); out.Winner == nil || out.Winner.ID != "form-model" || out.Winner.Tier != TierExact {
		t.Fatalf("exact c = %+v", out)
	}
	// Prefix match.
	if out := MatchForm("con", forms, w); out.Winner == nil || out.Winner.ID != "form-model" || out.Winner.Tier != TierPrefix {
		t.Fatalf("prefix con = %+v", out)
	}
	// Fuzzy subsequence match.
	if out := MatchForm("cfg", forms, w); out.Winner == nil || out.Winner.ID != "form-model" || out.Winner.Tier != TierFuzzy {
		t.Fatalf("fuzzy cfg = %+v", out)
	}
	// Has-all-letters transposition typo that fails ordered fuzzy ("ocnf" / "cnof" -> "config").
	for _, typo := range []string{"ocnf", "cnof", "gfc"} {
		out := MatchForm(typo, forms, w)
		if out.Winner == nil || out.Winner.ID != "form-model" || out.Winner.Tier != TierAllLetters {
			t.Fatalf("all-letters %q = %+v", typo, out)
		}
	}

	// Ambiguity gate: two forms both prefix-matching "mo" must report Ambiguous=true and Winner=nil.
	ambForms := []FormCandidate{
		{ID: "form-model", Names: []string{"model"}},
		{ID: "form-mode", Names: []string{"mode"}},
	}
	amb := MatchForm("mo", ambForms, w)
	if !amb.Ambiguous || amb.Winner != nil || len(amb.Candidates) != 2 {
		t.Fatalf("expected ambiguity for 'mo', got %+v", amb)
	}
}

func TestSessionInteractiveRebindAndDraw(t *testing.T) {
	sess := NewSession(sampleModelSpec(), SessionUse)
	sess.TypeRune('n')
	sess.TypeRune('h')
	if sess.Result().Values["harness"].Value != "antigravity" {
		t.Fatalf("expected inferred antigravity")
	}

	// Click an option in USE mode.
	if !sess.ClickOption("fast=true") {
		t.Fatalf("ClickOption fast=true failed")
	}
	if sess.Result().Values["fast"].Value != "true" {
		t.Fatalf("expected fast=true after click")
	}

	// Switch to EDIT mode and rebind focused option.
	sess.ToggleMode()
	if sess.Mode() != SessionEdit {
		t.Fatalf("expected SessionEdit")
	}
	if !sess.TypeRune('Z') {
		t.Fatalf("expected rebind to mutate spec")
	}
	if opt, ok := sess.Compiled().OptionByCode("Z"); !ok || opt.Facet != "fast" {
		t.Fatalf("expected fast option bound to Z, got %+v (ok=%v)", opt, ok)
	}

	// Render into an offscreen Screen and verify hit zones are emitted.
	pal := screen.DefaultPalette()
	scr := screen.NewScreen(100, 24)
	scr.BeginFrame(pal.Bg)
	st := DrawStyle{Scope: "test", ShowFooter: true, FocusedLive: true}
	h := Height(96, sess, st, pal)
	if h < 4 {
		t.Fatalf("expected grid height >= 4, got %d", h)
	}
	layout := Draw(scr, screen.Rect{X: 2, Y: 2, W: 96, H: h}, sess, st, pal)
	if layout.Cols < 2 || len(layout.Cards) != 4 {
		t.Fatalf("unexpected layout: %+v", layout)
	}
	if _, ok := scr.FindHit("test", HitKindMode, string(SessionEdit), 0); !ok {
		t.Fatalf("expected mode hit zone to be registered")
	}
	if _, ok := scr.FindHit("test", HitKindOption, "model=neon", 0); !ok {
		t.Fatalf("expected option hit zone for model=neon")
	}
}

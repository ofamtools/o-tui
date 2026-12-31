package formnav

import (
	"slices"
	"testing"
)

func TestNavRingCyclingAndWrapping(t *testing.T) {
	nav := New(3, []string{ActionUpdate, ActionCancel})
	if nav.Total() != 5 || nav.FieldCount() != 3 || nav.Index() != 0 {
		t.Fatalf("initial nav state unexpected: total=%d fields=%d index=%d", nav.Total(), nav.FieldCount(), nav.Index())
	}
	if f, ok := nav.AtField(); !ok || f != 0 {
		t.Fatalf("expected field 0, got (%d, %v)", f, ok)
	}
	if a, ok := nav.AtAction(); ok || a != "" {
		t.Fatalf("expected not on action, got (%q, %v)", a, ok)
	}

	// Cycle forward through all 3 fields, 2 actions, and wrap back to field 0.
	wantStops := []struct {
		isField bool
		field   int
		action  string
	}{
		{isField: true, field: 1},
		{isField: true, field: 2},
		{isField: false, action: ActionUpdate},
		{isField: false, action: ActionCancel},
		{isField: true, field: 0},
	}
	for i, want := range wantStops {
		if !nav.Next() {
			t.Fatalf("step %d: Next() returned false", i)
		}
		f, isF := nav.AtField()
		a, isA := nav.AtAction()
		if want.isField {
			if !isF || f != want.field || isA {
				t.Fatalf("step %d: got field=(%d,%v) action=(%q,%v), want field %d", i, f, isF, a, isA, want.field)
			}
		} else {
			if isF || !isA || a != want.action {
				t.Fatalf("step %d: got field=(%d,%v) action=(%q,%v), want action %q", i, f, isF, a, isA, want.action)
			}
		}
	}

	// Prev from field 0 wraps to last action ("cancel").
	if !nav.Prev() {
		t.Fatal("Prev() returned false")
	}
	if a, ok := nav.AtAction(); !ok || a != ActionCancel {
		t.Fatalf("after Prev wrap: got (%q, %v), want %q", a, ok, ActionCancel)
	}

	// Prev again lands on "update", then field 2.
	nav.Prev()
	if a, ok := nav.AtAction(); !ok || a != ActionUpdate {
		t.Fatalf("expected %q, got (%q, %v)", ActionUpdate, a, ok)
	}
	nav.Prev()
	if f, ok := nav.AtField(); !ok || f != 2 {
		t.Fatalf("expected field 2, got (%d, %v)", f, ok)
	}

	// FocusFirst always returns to field 0.
	nav.FocusFirst()
	if f, ok := nav.AtField(); !ok || f != 0 || nav.Index() != 0 {
		t.Fatalf("after FocusFirst: field=(%d,%v) index=%d", f, ok, nav.Index())
	}
}

func TestNavFocusFieldAndFocusAction(t *testing.T) {
	nav := New(2, []string{ActionCreate, ActionCancel})

	if !nav.FocusField(1) {
		t.Fatal("FocusField(1) should succeed")
	}
	if f, ok := nav.AtField(); !ok || f != 1 {
		t.Fatalf("expected field 1, got (%d, %v)", f, ok)
	}
	if nav.FocusField(-1) || nav.FocusField(2) {
		t.Fatal("out-of-range FocusField should return false")
	}
	if f, ok := nav.AtField(); !ok || f != 1 {
		t.Fatalf("failed FocusField should preserve focus at 1, got (%d, %v)", f, ok)
	}

	if !nav.FocusAction(ActionCancel) {
		t.Fatal("FocusAction(cancel) should succeed")
	}
	if a, ok := nav.AtAction(); !ok || a != ActionCancel || nav.Index() != 3 {
		t.Fatalf("expected action cancel at index 3, got (%q, %v) index=%d", a, ok, nav.Index())
	}
	if nav.FocusAction("missing") {
		t.Fatal("FocusAction(missing) should return false")
	}
	if a, ok := nav.AtAction(); !ok || a != ActionCancel {
		t.Fatalf("failed FocusAction should preserve focus on cancel, got (%q, %v)", a, ok)
	}
}

func TestNavSyncDynamicActionsAndFieldCountChanges(t *testing.T) {
	// Start editing with title unchanged: ["update", "cancel"].
	state := SaveState{Editing: true}
	nav := New(3, state.Actions())

	// Focus "cancel" (stop 4).
	if !nav.FocusAction(ActionCancel) || nav.Index() != 4 {
		t.Fatalf("expected cancel at index 4, got index %d", nav.Index())
	}

	// Title changes -> "save_as_new" is inserted before "cancel". Focus must stay on "cancel" (now stop 5).
	state.TitleChanged = true
	nav.Sync(3, state.Actions())
	if a, ok := nav.AtAction(); !ok || a != ActionCancel || nav.Index() != 5 || nav.Total() != 6 {
		t.Fatalf("cancel should follow dynamic insertion: action=(%q,%v) index=%d total=%d", a, ok, nav.Index(), nav.Total())
	}

	// Focus "save_as_new" (stop 4), then revert title -> "save_as_new" disappears.
	if !nav.FocusAction(ActionSaveAsNew) {
		t.Fatal("expected FocusAction(save_as_new) to succeed")
	}
	state.TitleChanged = false
	nav.Sync(3, state.Actions())
	if nav.Total() != 5 || nav.Index() >= nav.Total() {
		t.Fatalf("focus out of bounds after action removal: index=%d total=%d", nav.Index(), nav.Total())
	}
	if a, ok := nav.AtAction(); !ok || a != ActionCancel {
		t.Fatalf("expected clamped focus on cancel, got (%q, %v)", a, ok)
	}

	// Focus field 2, then shrink fields to 1 with no actions -> clamps cleanly to field 0.
	nav.FocusField(2)
	nav.Sync(1, nil)
	if f, ok := nav.AtField(); !ok || f != 0 || nav.Total() != 1 {
		t.Fatalf("expected clamped field 0, got (%d,%v) total=%d", f, ok, nav.Total())
	}

	// Defensive copy: mutating the slice returned by Actions or passed to Sync must not corrupt Nav.
	src := []string{ActionCreate, ActionCancel}
	nav.Sync(2, src)
	src[0] = "mutated"
	got := nav.Actions()
	got[1] = "mutated2"
	if !slices.Equal(nav.Actions(), []string{ActionCreate, ActionCancel}) {
		t.Fatalf("Nav actions were mutated externally: %v", nav.Actions())
	}
}

func TestNavZeroAndDegenerateCases(t *testing.T) {
	var empty Nav
	if empty.Total() != 0 || empty.Index() != 0 {
		t.Fatalf("zero Nav should be empty: total=%d index=%d", empty.Total(), empty.Index())
	}
	if empty.Next() || empty.Prev() {
		t.Fatal("empty Nav Next/Prev should return false")
	}
	if _, ok := empty.AtField(); ok {
		t.Fatal("empty Nav should not be AtField")
	}
	if _, ok := empty.AtAction(); ok {
		t.Fatal("empty Nav should not be AtAction")
	}
	if empty.FocusField(0) || empty.FocusAction(ActionCancel) {
		t.Fatal("empty Nav FocusField/FocusAction should return false")
	}

	// Single stop never reports movement.
	one := New(1, nil)
	if one.Next() || one.Prev() {
		t.Fatal("single-stop Nav Next/Prev should return false")
	}
	if f, ok := one.AtField(); !ok || f != 0 {
		t.Fatalf("single-stop Nav should stay on field 0, got (%d, %v)", f, ok)
	}

	// Actions-only Nav (0 fields, negative fieldCount clamped to 0).
	actionsOnly := New(-3, []string{ActionCreate, ActionCancel})
	if actionsOnly.FieldCount() != 0 || actionsOnly.Total() != 2 {
		t.Fatalf("actionsOnly counts: fields=%d total=%d", actionsOnly.FieldCount(), actionsOnly.Total())
	}
	if a, ok := actionsOnly.AtAction(); !ok || a != ActionCreate {
		t.Fatalf("actionsOnly initial stop = (%q, %v), want %q", a, ok, ActionCreate)
	}
	if !actionsOnly.Next() {
		t.Fatal("actionsOnly Next() should move")
	}
	if a, ok := actionsOnly.AtAction(); !ok || a != ActionCancel {
		t.Fatalf("actionsOnly second stop = (%q, %v), want %q", a, ok, ActionCancel)
	}
}

func TestSaveStateActionsAndLabels(t *testing.T) {
	creating := SaveState{Editing: false, TitleChanged: true}
	if creating.PrimaryActionID() != ActionCreate || creating.PrimaryActionLabel() != "Create" {
		t.Fatalf("creating primary = (%q, %q)", creating.PrimaryActionID(), creating.PrimaryActionLabel())
	}
	if creating.ShowSaveAsNew() {
		t.Fatal("creating form must never show Save as New")
	}
	if !slices.Equal(creating.Actions(), []string{ActionCreate, ActionCancel}) {
		t.Fatalf("creating actions = %v", creating.Actions())
	}

	editingSameTitle := SaveState{Editing: true, TitleChanged: false, OtherChanged: true}
	if editingSameTitle.PrimaryActionID() != ActionUpdate || editingSameTitle.PrimaryActionLabel() != "Update" {
		t.Fatalf("editing primary = (%q, %q)", editingSameTitle.PrimaryActionID(), editingSameTitle.PrimaryActionLabel())
	}
	if editingSameTitle.ShowSaveAsNew() || !editingSameTitle.Dirty() {
		t.Fatalf("editingSameTitle ShowSaveAsNew=%v Dirty=%v", editingSameTitle.ShowSaveAsNew(), editingSameTitle.Dirty())
	}
	if !slices.Equal(editingSameTitle.Actions(), []string{ActionUpdate, ActionCancel}) {
		t.Fatalf("editingSameTitle actions = %v", editingSameTitle.Actions())
	}

	editingNewTitle := SaveState{Editing: true, TitleChanged: true}
	if !editingNewTitle.ShowSaveAsNew() || !editingNewTitle.Dirty() {
		t.Fatalf("editingNewTitle ShowSaveAsNew=%v Dirty=%v", editingNewTitle.ShowSaveAsNew(), editingNewTitle.Dirty())
	}
	if !slices.Equal(editingNewTitle.Actions(), []string{ActionUpdate, ActionSaveAsNew, ActionCancel}) {
		t.Fatalf("editingNewTitle actions = %v", editingNewTitle.Actions())
	}
}

func TestResolveWriteAndPrimaryClick(t *testing.T) {
	writeCases := []struct {
		name  string
		state SaveState
		force bool
		guard bool
		want  WriteKind
	}{
		{"create form ignores force and guard", SaveState{Editing: false, TitleChanged: true, OtherChanged: true}, false, true, WriteCreate},
		{"create form with force", SaveState{Editing: false}, true, true, WriteCreate},
		{"edit force overwrites even when title changed", SaveState{Editing: true, TitleChanged: true, OtherChanged: true}, true, true, WriteUpdate},
		{"edit force overwrites when other changed", SaveState{Editing: true, OtherChanged: true}, true, true, WriteUpdate},
		{"edit title changed saves as new", SaveState{Editing: true, TitleChanged: true}, false, true, WriteSaveAsNew},
		{"edit title changed saves as new even with guard off", SaveState{Editing: true, TitleChanged: true, OtherChanged: true}, false, false, WriteSaveAsNew},
		{"edit same title + other changed + guard on rejects", SaveState{Editing: true, OtherChanged: true}, false, true, WriteRejectSameTitle},
		{"edit same title + other changed + guard off updates", SaveState{Editing: true, OtherChanged: true}, false, false, WriteUpdate},
		{"edit clean record updates", SaveState{Editing: true}, false, true, WriteUpdate},
	}
	for _, tc := range writeCases {
		t.Run(tc.name, func(t *testing.T) {
			got := ResolveWrite(tc.state, tc.force, tc.guard)
			if got != tc.want {
				t.Fatalf("ResolveWrite(%+v, force=%v, guard=%v) = %v, want %v", tc.state, tc.force, tc.guard, got, tc.want)
			}
			dec := EvaluateWrite(tc.state, tc.force, tc.guard)
			if dec.Kind != tc.want {
				t.Fatalf("EvaluateWrite kind = %v, want %v", dec.Kind, tc.want)
			}
			if got.String() == "unknown" {
				t.Fatalf("WriteKind(%d).String() returned unknown", got)
			}
		})
	}

	if got := ResolvePrimaryClick(SaveState{Editing: false}, true); got != WriteCreate {
		t.Fatalf("primary click create = %v, want WriteCreate", got)
	}
	if got := ResolvePrimaryClick(SaveState{Editing: true}, true); got != WriteConfirmUpdate {
		t.Fatalf("primary click edit guarded = %v, want WriteConfirmUpdate", got)
	}
	if dec := EvaluatePrimaryClick(SaveState{Editing: true}, true); !dec.NeedsConfirm || !dec.Overwrites || dec.CreatesNew || dec.Rejected {
		t.Fatalf("EvaluatePrimaryClick guarded decision = %+v", dec)
	}
	if got := ResolvePrimaryClick(SaveState{Editing: true}, false); got != WriteUpdate {
		t.Fatalf("primary click edit unguarded = %v, want WriteUpdate", got)
	}
	if dec := DecisionOf(WriteRejectSameTitle); !dec.Rejected || dec.Overwrites || dec.CreatesNew || dec.NeedsConfirm {
		t.Fatalf("DecisionOf(WriteRejectSameTitle) = %+v", dec)
	}
	if dec := DecisionOf(WriteSaveAsNew); !dec.CreatesNew || dec.Overwrites || dec.Rejected || dec.NeedsConfirm {
		t.Fatalf("DecisionOf(WriteSaveAsNew) = %+v", dec)
	}
}

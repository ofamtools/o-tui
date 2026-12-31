// Package formnav provides a domain-agnostic form focus-ring navigator and
// save-intent policy engine shared across create, edit, and inline modal forms.
package formnav

import "slices"

// Standard form action button IDs emitted by SaveState.Actions.
const (
	ActionCreate    = "create"
	ActionUpdate    = "update"
	ActionSaveAsNew = "save_as_new"
	ActionCancel    = "cancel"
)

// Nav manages an ordered focus ring over form fields (0..FieldCount-1)
// followed by dynamic action button IDs. Strictly encapsulated.
type Nav struct {
	fields  int
	actions []string
	index   int
}

// New constructs a Nav starting at stop 0 with fieldCount fields and the given action IDs.
func New(fieldCount int, actions []string) *Nav {
	n := &Nav{}
	n.Sync(fieldCount, actions)
	return n
}

// Sync updates the form's field count and dynamic action buttons while keeping
// focus valid. If focus is currently on an action button that remains present,
// focus follows that button ID across insertions or removals.
func (n *Nav) Sync(fieldCount int, actions []string) {
	prevAction, onAction := n.AtAction()
	prevIndex := n.index

	n.fields = max(0, fieldCount)
	n.actions = slices.Clone(actions)

	total := n.Total()
	if total == 0 {
		n.index = 0
		return
	}
	if onAction {
		if idx := slices.Index(n.actions, prevAction); idx >= 0 {
			n.index = n.fields + idx
			return
		}
	}
	n.index = max(0, min(prevIndex, total-1))
}

// Next advances focus to the next stop, wrapping from the last action back to field 0.
// It reports whether focus moved to a different stop.
func (n *Nav) Next() bool {
	total := n.Total()
	if total <= 1 {
		n.index = 0
		return false
	}
	n.index = (n.index + 1) % total
	return true
}

// Prev moves focus to the previous stop, wrapping from field 0 back to the last action.
// It reports whether focus moved to a different stop.
func (n *Nav) Prev() bool {
	total := n.Total()
	if total <= 1 {
		n.index = 0
		return false
	}
	n.index = (n.index - 1 + total) % total
	return true
}

// FocusFirst resets focus to stop 0 (the first form field when fields exist).
func (n *Nav) FocusFirst() {
	n.index = 0
}

// FocusField moves focus to field index i when 0 <= i < FieldCount and reports success.
func (n *Nav) FocusField(i int) bool {
	if i < 0 || i >= n.fields {
		return false
	}
	n.index = i
	return true
}

// FocusAction moves focus to the action button with the given ID and reports whether it was found.
func (n *Nav) FocusAction(id string) bool {
	idx := slices.Index(n.actions, id)
	if idx < 0 {
		return false
	}
	n.index = n.fields + idx
	return true
}

// AtField returns the focused field index and true when focus is on a form field.
func (n *Nav) AtField() (int, bool) {
	if n.fields > 0 && n.index >= 0 && n.index < n.fields {
		return n.index, true
	}
	return 0, false
}

// AtAction returns the focused action button ID and true when focus is on an action button.
func (n *Nav) AtAction() (string, bool) {
	if n.index >= n.fields && n.index < n.Total() {
		return n.actions[n.index-n.fields], true
	}
	return "", false
}

// Index returns the current 0-based stop index across fields and actions.
func (n *Nav) Index() int {
	if n.Total() == 0 {
		return 0
	}
	return n.index
}

// Total returns the total number of focus stops (fields + actions).
func (n *Nav) Total() int {
	return n.fields + len(n.actions)
}

// FieldCount returns the current number of form field stops.
func (n *Nav) FieldCount() int {
	return n.fields
}

// Actions returns a copy of the current ordered action button IDs.
func (n *Nav) Actions() []string {
	return slices.Clone(n.actions)
}

// SaveState captures whether a form is editing an existing record and which parts changed.
type SaveState struct {
	Editing      bool
	TitleChanged bool
	OtherChanged bool
}

// Dirty reports whether any tracked field differs from the original record.
func (s SaveState) Dirty() bool {
	return s.TitleChanged || s.OtherChanged
}

// PrimaryActionID returns "update" when editing an existing record, or "create" otherwise.
func (s SaveState) PrimaryActionID() string {
	if s.Editing {
		return ActionUpdate
	}
	return ActionCreate
}

// PrimaryActionLabel returns "Update" when editing an existing record, or "Create" otherwise.
func (s SaveState) PrimaryActionLabel() string {
	if s.Editing {
		return "Update"
	}
	return "Create"
}

// ShowSaveAsNew reports whether the secondary "+ Save as New" action should be shown.
func (s SaveState) ShowSaveAsNew() bool {
	return s.Editing && s.TitleChanged
}

// Actions returns the ordered action button IDs for the current SaveState.
func (s SaveState) Actions() []string {
	if s.ShowSaveAsNew() {
		return []string{ActionUpdate, ActionSaveAsNew, ActionCancel}
	}
	if s.Editing {
		return []string{ActionUpdate, ActionCancel}
	}
	return []string{ActionCreate, ActionCancel}
}

// WriteKind classifies the save action a form should execute.
type WriteKind int

const (
	// WriteCreate creates a brand-new record from a create form.
	WriteCreate WriteKind = iota
	// WriteUpdate overwrites the existing record in place without extra confirmation.
	WriteUpdate
	// WriteConfirmUpdate asks for user confirmation before overwriting an existing record.
	WriteConfirmUpdate
	// WriteSaveAsNew saves the edited form as a new record rather than overwriting.
	WriteSaveAsNew
	// WriteRejectSameTitle rejects an unforced write when non-title fields changed under the same title.
	WriteRejectSameTitle
)

// String returns a stable identifier for k.
func (k WriteKind) String() string {
	switch k {
	case WriteCreate:
		return "create"
	case WriteUpdate:
		return "update"
	case WriteConfirmUpdate:
		return "confirm_update"
	case WriteSaveAsNew:
		return "save_as_new"
	case WriteRejectSameTitle:
		return "reject_same_title"
	default:
		return "unknown"
	}
}

// WriteDecision expands a WriteKind into explicit intent predicates for callers.
type WriteDecision struct {
	Kind         WriteKind
	NeedsConfirm bool
	Rejected     bool
	CreatesNew   bool
	Overwrites   bool
}

// DecisionOf converts a WriteKind into a structured WriteDecision.
func DecisionOf(kind WriteKind) WriteDecision {
	switch kind {
	case WriteCreate, WriteSaveAsNew:
		return WriteDecision{Kind: kind, CreatesNew: true}
	case WriteUpdate:
		return WriteDecision{Kind: kind, Overwrites: true}
	case WriteConfirmUpdate:
		return WriteDecision{Kind: kind, NeedsConfirm: true, Overwrites: true}
	case WriteRejectSameTitle:
		return WriteDecision{Kind: kind, Rejected: true}
	default:
		return WriteDecision{Kind: kind}
	}
}

// ResolveWrite determines the save intent for an explicit write command (:w or :w!).
func ResolveWrite(state SaveState, force bool, guardEnabled bool) WriteKind {
	if !state.Editing {
		return WriteCreate
	}
	if force {
		return WriteUpdate
	}
	if state.TitleChanged {
		return WriteSaveAsNew
	}
	if state.OtherChanged && guardEnabled {
		return WriteRejectSameTitle
	}
	return WriteUpdate
}

// ResolvePrimaryClick determines the save intent when activating the primary Create/Update button.
func ResolvePrimaryClick(state SaveState, guardEnabled bool) WriteKind {
	if !state.Editing {
		return WriteCreate
	}
	if guardEnabled {
		return WriteConfirmUpdate
	}
	return WriteUpdate
}

// EvaluateWrite evaluates a write command (:w / :w!) and returns a structured WriteDecision.
func EvaluateWrite(state SaveState, force bool, guardEnabled bool) WriteDecision {
	return DecisionOf(ResolveWrite(state, force, guardEnabled))
}

// EvaluatePrimaryClick evaluates activating the primary Create/Update button as a WriteDecision.
func EvaluatePrimaryClick(state SaveState, guardEnabled bool) WriteDecision {
	return DecisionOf(ResolvePrimaryClick(state, guardEnabled))
}

package composer

import "maps"

// Kept captures transient composer state (metadata slots, caret offset, keyed drafts)
// for persistence across restarts or page reloads.
type Kept struct {
	Meta    map[string]string `json:"meta,omitempty"`
	Cleared map[string]bool   `json:"cleared,omitempty"`
	Caret   int               `json:"caret,omitempty"`
	Drafts  map[string]string `json:"drafts,omitempty"`
}

// Keep snapshots the composer's metadata, cleared flags, caret, and keyed drafts.
func (b *Box) Keep() Kept {
	return Kept{
		Meta:    maps.Clone(b.meta),
		Cleared: maps.Clone(b.cleared),
		Caret:   b.buf.Cursor(),
		Drafts:  maps.Clone(b.drafts),
	}
}

// Return restores metadata, cleared flags, caret, and keyed drafts from to.
func (b *Box) Return(to Kept) {
	b.meta = map[string]string{}
	maps.Copy(b.meta, to.Meta)
	b.cleared = map[string]bool{}
	maps.Copy(b.cleared, to.Cleared)
	b.buf.SetCursor(to.Caret)
	maps.Copy(b.drafts, to.Drafts)
}

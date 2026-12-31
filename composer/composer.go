// Package composer provides a multi-line prompt editor with prompt history, keyed drafts,
// generic metadata slots, expand/collapse modes, and rich inline pill rendering.
package composer

import (
	"slices"
	"strings"

	"ofam.dev/o-edit/textedit"
)

const defaultMaxHistory = 50

// Box holds one composer's editable prompt, history, keyed drafts, and generic metadata slots.
type Box struct {
	buf        *textedit.Buffer
	meta       map[string]string
	cleared    map[string]bool
	history    []string
	histIdx    int
	maxHistory int
	scratch    string
	drafts     map[string]string
}

// New creates an empty composer Box.
func New() *Box {
	return &Box{
		buf:        textedit.New(""),
		meta:       map[string]string{},
		cleared:    map[string]bool{},
		maxHistory: defaultMaxHistory,
		drafts:     map[string]string{},
	}
}

func (b *Box) Text() string             { return b.buf.String() }
func (b *Box) Len() int                 { return b.buf.Len() }
func (b *Box) Caret() (at, textLen int) { return b.buf.Cursor(), b.buf.Len() }
func (b *Box) CanUndo() bool            { return b.buf.CanUndo() }

func (b *Box) Set(text string) { b.buf.Set(text) }

func (b *Box) Clear() {
	b.buf.Clear()
	b.scratch = ""
}

func (b *Box) Type(r rune) {
	b.buf.TypeRune(r)
	b.histIdx = len(b.history)
}

func (b *Box) Insert(text string) {
	b.buf.InsertText(text)
	b.histIdx = len(b.history)
}

// ReplaceBeforeCaret atomically replaces back runes before the cursor with text.
func (b *Box) ReplaceBeforeCaret(back int, text string) {
	b.buf.ReplaceBeforeCaret(back, text)
	b.histIdx = len(b.history)
}

// TextAroundCaret returns the buffer text strictly before and after the current cursor.
func (b *Box) TextAroundCaret() (before, after string) {
	runes := []rune(b.buf.String())
	cur := max(0, min(b.buf.Cursor(), len(runes)))
	return string(runes[:cur]), string(runes[cur:])
}

func (b *Box) ClampNormal() { b.buf.ClampNormal() }

// Edit applies a readline operation, stepping prompt history on previous/next.
func (b *Box) Edit(op string) bool {
	if op == "previous" {
		return b.StepHistory(-1)
	}
	if op == "next" {
		return b.StepHistory(1)
	}
	if b.buf.ApplyReadline(op) {
		b.histIdx = len(b.history)
		return true
	}
	return false
}

// VimMotion applies a normal-mode Vim motion or edit to the prompt buffer.
func (b *Box) VimMotion(key string, count int) (consumed, enterInsert bool) {
	return b.buf.HandleVimMotion(key, count)
}

// Meta returns the value stored in a named metadata slot (empty string if unset).
func (b *Box) Meta(key string) string { return b.meta[key] }

// MetaCleared reports whether a metadata slot was explicitly cleared by the user.
func (b *Box) MetaCleared(key string) bool { return b.cleared[key] }

// SetMeta stores a trimmed value in a named metadata slot and clears its explicitly-cleared flag.
func (b *Box) SetMeta(key, val string) {
	val = strings.TrimSpace(val)
	if val == "" {
		delete(b.meta, key)
	} else {
		b.meta[key] = val
	}
	delete(b.cleared, key)
}

// SetMetaRaw stores val verbatim in a named metadata slot and clears its explicitly-cleared flag.
func (b *Box) SetMetaRaw(key, val string) {
	if val == "" {
		delete(b.meta, key)
	} else {
		b.meta[key] = val
	}
	delete(b.cleared, key)
}

// ClearMeta empties a metadata slot and marks it as explicitly cleared.
func (b *Box) ClearMeta(key string) {
	delete(b.meta, key)
	b.cleared[key] = true
}

// ResetMeta empties a metadata slot and resets its explicitly-cleared flag.
func (b *Box) ResetMeta(key string) {
	delete(b.meta, key)
	delete(b.cleared, key)
}

// ResetAfterSubmit optionally clears the prompt text and resets the listed metadata keys.
func (b *Box) ResetAfterSubmit(clearText bool, clearMetaKeys ...string) {
	if clearText {
		b.buf.Clear()
		b.scratch = ""
	}
	for _, k := range clearMetaKeys {
		b.ResetMeta(k)
	}
}

// SetMaxHistory sets the maximum number of retained history entries (must be > 0).
func (b *Box) SetMaxHistory(n int) {
	if n > 0 {
		b.maxHistory = n
		if len(b.history) > n {
			b.history = b.history[len(b.history)-n:]
			b.histIdx = min(b.histIdx, len(b.history))
		}
	}
}

func (b *Box) historyCap() int {
	if b.maxHistory > 0 {
		return b.maxHistory
	}
	return defaultMaxHistory
}

// Load restores a saved draft text and prompt history.
func (b *Box) Load(text string, history []string) {
	if text != "" {
		b.buf.Set(text)
	}
	for _, s := range history {
		if strings.TrimSpace(s) != "" {
			b.history = append(b.history, s)
		}
	}
	if capN := b.historyCap(); len(b.history) > capN {
		b.history = b.history[len(b.history)-capN:]
	}
	b.histIdx = len(b.history)
}

// History returns a copy of recent prompts up to the configured history limit.
func (b *Box) History() []string {
	h := b.history
	if capN := b.historyCap(); len(h) > capN {
		h = h[len(h)-capN:]
	}
	return slices.Clone(h)
}

// RecordHistory appends a non-empty prompt unless it duplicates the latest entry.
func (b *Box) RecordHistory(text string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	if n := len(b.history); n == 0 || b.history[n-1] != text {
		b.history = append(b.history, text)
		if capN := b.historyCap(); len(b.history) > capN {
			b.history = b.history[len(b.history)-capN:]
		}
	}
	b.histIdx = len(b.history)
}

// StepHistory walks backward (delta < 0) or forward (delta > 0) through saved prompts.
func (b *Box) StepHistory(delta int) bool {
	h := b.history
	if len(h) == 0 {
		return false
	}
	if b.histIdx == len(h) {
		b.scratch = b.buf.String()
	}
	next := max(0, min(b.histIdx+delta, len(h)))
	b.histIdx = next
	if next == len(h) {
		b.buf.Set(b.scratch)
	} else {
		b.buf.Set(h[next])
	}
	return true
}

func (b *Box) Draft(key string) string { return b.drafts[key] }
func (b *Box) SaveDraft(key string)    { b.drafts[key] = b.buf.String() }
func (b *Box) ClearDraft(key string)   { delete(b.drafts, key) }

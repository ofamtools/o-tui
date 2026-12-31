// Package input is a reusable text-entry dialog with scrollable context (title, body, hint)
// above a divider and a wrapped multi-line Vim/Readline editor with inline pill support.
package input

import (
	"strings"

	"ofam.dev/o-edit/textedit"
	"ofam.dev/o-tui/composer"
	"ofam.dev/o-tui/host"
	"ofam.dev/o-tui/screen"
)

// ExpandMode controls when the editor expands beyond 1 compact line.
const (
	ExpandInsert = composer.ExpandInsert // stay 1 line in normal mode; expand in insert mode as text grows (default)
	ExpandFocus  = composer.ExpandFocus  // expand when focused (normal or insert) as text grows
	ExpandAlways = composer.ExpandAlways // expand whenever content spans multiple lines (still 1 line if single-line/empty)
)

// Prompt configures the dialog's title, supporting context, initial text, and expansion mode.
type Prompt struct {
	Title       string
	Body        string
	Hint        string
	Text        string
	Placeholder string
	ExpandMode  string
}

// Options configures frame-level editor rendering and opt-out behaviors.
type Options struct {
	CompactFields bool           // true = default 1-line compact collapse; false = fill available height
	VisualLines   bool           // true = readline operates on visual wrapped lines
	Pills         composer.Pills // inline pill resolver (e.g. composer.DefaultPills())
}

// DefaultOptions returns Options with compact fields, visual lines, and file pills enabled.
func DefaultOptions() Options {
	return Options{
		CompactFields: true,
		VisualLines:   true,
		Pills:         composer.DefaultPills(),
	}
}

// KeyBinding describes one default dialog key binding.
type KeyBinding struct {
	Key     string
	Mode    string
	When    string
	Command string // set for command intents ("normal", "cancel", "submit", "newline")
	Caret   string // set for Vim normal-mode caret motions ("i", "a", "w", etc.)
}

// DefaultKeys returns the standard input dialog key bindings (insert + normal mode + paste enter).
func DefaultKeys() []KeyBinding {
	rows := []KeyBinding{
		{Key: "esc", Mode: "insert", Command: "normal"},
		{Key: "esc", Mode: "normal", Command: "cancel"},
		{Key: "q", Mode: "normal", Command: "cancel"},
	}
	for _, mode := range []string{"insert", "normal"} {
		rows = append(rows,
			KeyBinding{Key: "enter", Mode: mode, When: "pasting", Command: "newline"},
			KeyBinding{Key: "enter", Mode: mode, When: "!pasting", Command: "submit"},
		)
	}
	for _, name := range strings.Split("iaAICDxuwbe", "") {
		rows = append(rows, KeyBinding{Key: name, Mode: "normal", Caret: name})
	}
	return rows
}

// Event is an outcome returned by Dialog.Command.
type Event interface{ inputEvent() }

// Submitted is emitted when the user submits the dialog text.
type Submitted struct{ Text string }

// Cancelled is emitted when the user cancels the dialog.
type Cancelled struct{ Text string }

func (Submitted) inputEvent() {}
func (Cancelled) inputEvent() {}

// Dialog holds the private state of a text-entry prompt dialog.
type Dialog struct {
	prompt Prompt
	text   *textedit.Buffer
	insert bool
	top    int // first visible line of the context
	width  int
}

// New creates a Dialog starting in insert mode with ask.Text loaded.
func New(ask Prompt) *Dialog {
	return &Dialog{
		prompt: ask,
		text:   textedit.New(ask.Text),
		insert: true,
	}
}

// Title returns the prompt's title.
func (d *Dialog) Title() string { return d.prompt.Title }

// Text returns the verbatim underlying text buffer content.
func (d *Dialog) Text() string { return d.text.String() }

// Editing reports whether the dialog is currently in insert mode.
func (d *Dialog) Editing() bool { return d.insert }

// Caret returns the current rune offset of the cursor.
func (d *Dialog) Caret() int { return d.text.Cursor() }

// Len returns the buffer length in runes.
func (d *Dialog) Len() int { return d.text.Len() }

// Top returns the first visible line index of the context section.
func (d *Dialog) Top() int { return d.top }

// InsertText inserts s at the current cursor position.
func (d *Dialog) InsertText(s string) { d.text.InsertText(s) }

// Type inserts a single rune at the current cursor position.
func (d *Dialog) Type(r rune) { d.text.TypeRune(r) }

// Edit applies a readline editing operation (e.g. "start", "end", "kill-start", "newline").
func (d *Dialog) Edit(op string) bool { return d.text.ApplyReadline(op) }

// ReplaceBeforeCaret atomically replaces back runes before the cursor with text.
func (d *Dialog) ReplaceBeforeCaret(back int, text string) {
	d.text.ReplaceBeforeCaret(back, text)
}

// CaretMotion executes a Vim normal-mode motion or edit and switches to insert mode when requested.
func (d *Dialog) CaretMotion(key string, count int) (consumed, enterInsert bool) {
	consumed, enterInsert = d.text.HandleVimMotion(key, count)
	if enterInsert {
		d.insert = true
	}
	return consumed, enterInsert
}

// Select scrolls the context section to line index.
func (d *Dialog) Select(index int) { d.top = max(0, index) }

// Settle updates layout dimensions and visual-line wrapping, clamping context scroll.
func (d *Dialog) Settle(w, h int, visualLines bool) {
	d.width = w - 4
	d.text.SetWrapWidth(max(d.width-2, 12))
	d.text.SetWrapMode(textedit.WrapInput)
	d.text.SetVisualLines(visualLines)
	n := len(d.context(d.width))
	d.top = max(0, min(d.top, n-contextRows(n, h)))
}

// Command handles one named command ("normal", "newline", "space", "submit", "cancel").
func (d *Dialog) Command(name string) Event {
	switch name {
	case "normal":
		d.insert = false
		d.text.ClampNormal()
	case "newline":
		d.text.InsertText("\n")
	case "space":
		d.text.InsertText(" ")
	case "submit":
		return Submitted{Text: d.text.String()}
	case "cancel":
		return Cancelled{Text: d.text.String()}
	}
	return nil
}

// TextAroundCaret returns the text strictly before and after the current cursor position.
func (d *Dialog) TextAroundCaret() (before, after string) {
	runes := []rune(d.text.String())
	cur := max(0, min(d.text.Cursor(), len(runes)))
	return string(runes[:cur]), string(runes[cur:])
}

// Cursor describes the scrollable context cursor when in normal mode (zero when editing).
func (d *Dialog) Cursor() host.Cursor {
	if d.insert {
		return host.Cursor{}
	}
	return host.Cursor{At: d.top, Size: len(d.context(d.width)), RowHeight: 3}
}

func (d *Dialog) expandMode() string {
	switch strings.ToLower(strings.TrimSpace(d.prompt.ExpandMode)) {
	case ExpandFocus:
		return ExpandFocus
	case ExpandAlways:
		return ExpandAlways
	default:
		return ExpandInsert
	}
}

func (d *Dialog) editorExpanded(opts Options) bool {
	if !opts.CompactFields {
		return true
	}
	switch d.expandMode() {
	case ExpandAlways, ExpandFocus:
		return true
	default:
		return d.insert
	}
}

// EditorHeight returns how many terminal rows the editor box occupies for width columns
// within at most maxH available rows.
func (d *Dialog) EditorHeight(width, maxH int, opts Options) int {
	maxH = max(1, maxH)
	if !opts.CompactFields {
		return maxH
	}
	if !d.editorExpanded(opts) {
		return 1
	}
	text := d.text.String()
	if text == "" {
		return 1
	}
	lines, _, _ := composer.WrapRichInput(text, d.text.Cursor(), max(width-2, 12), opts.Pills)
	return min(maxH, max(1, len(lines)))
}

type part int

const (
	partTitle part = iota
	partBody
	partHint
)

type contextLine struct {
	text string
	part part
}

func (d *Dialog) context(width int) []contextLine {
	var out []contextLine
	add := func(text string, as part) {
		for _, l := range screen.Wrap(text, width) {
			out = append(out, contextLine{text: l, part: as})
		}
	}
	add(d.prompt.Title, partTitle)
	if d.prompt.Body != "" {
		out = append(out, contextLine{})
		add(d.prompt.Body, partBody)
	}
	add(d.prompt.Hint, partHint)
	return out
}

// contextRows is how many of n context lines fit in a box of height h: they leave room for
// the divider, the mode line, the footer and at least four lines of text.
func contextRows(n, h int) int {
	inner := max(1, h-3)
	return max(2, min(n, max(inner-6, inner*45/100)))
}

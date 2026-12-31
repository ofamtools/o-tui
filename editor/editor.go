// Package editor provides a multi-file, multi-lens structured text editor built on
// ofam.dev/o-edit/modal and ofam.dev/o-edit/structdoc: JSON as an editable tree or table,
// CSV/TSV as a table, Markdown with an interactive heading outline and formatted preview,
// and every format as full Vim-modal text. All lenses share one underlying text buffer,
// undo history, dirty state, and draft/save lifecycle.
package editor

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"ofam.dev/o-edit/modal"
	"ofam.dev/o-edit/structdoc"
	"ofam.dev/o-tui/host"
	"ofam.dev/o-tui/reader"
	"ofam.dev/o-tui/screen"
	"ofam.dev/o-tui/searchbox"
)

// View identifies one lens onto an open file.
type View string

const (
	ViewText    View = "text"
	ViewTree    View = "tree"
	ViewTable   View = "table"
	ViewOutline View = "outline"
	ViewPreview View = "preview"
)

// Form identifies the detected document format of an open file.
type Form string

const (
	FormText     Form = "text"
	FormJSON     Form = "json"
	FormTable    Form = "table"
	FormMarkdown Form = "markdown"
)

// Settings configures behavioral preferences for an Editor.
type Settings struct {
	VimKeys        bool // true gives :, ;, and , to Vim instead of passing them back to the host
	Wrap           bool // wrap long lines in text view
	LineNumbers    bool // show line numbers in text view
	StructureFirst bool // open structured files (JSON/CSV) in tree/table view first
	ScrollPastEnd  bool // allow list lenses to scroll past the last row up to scrolloff
}

// DefaultSettings returns Settings with wrapping, line numbers, and structure-first enabled.
func DefaultSettings() Settings {
	return Settings{
		Wrap:           true,
		LineNumbers:    true,
		StructureFirst: true,
	}
}

// PreviewFunc lays out Markdown text for width columns in preview view.
// When nil, Editor uses reader.DefaultLayout.
type PreviewFunc func(text string, width int, pal screen.Palette) reader.Content

// Options configures a new Editor.
type Options struct {
	Settings   Settings
	EmptyLines []string    // optional lines drawn when no file is open
	Preview    PreviewFunc // optional custom Markdown preview layout hook
}

// Filter pairs a searchbox.Matcher with a cache key identifying its mode and query.
// When Matcher is nil, Editor uses a built-in fuzzy searchbox.SimpleMatcher over its search box.
type Filter struct {
	Key     string
	Matcher searchbox.Matcher
}

func (f Filter) isEmpty() bool { return f.Matcher == nil || f.Matcher.IsEmpty() }
func (f Filter) match(text string) bool {
	if f.isEmpty() {
		return true
	}
	_, ok := f.Matcher.MatchText(text)
	return ok
}

// FileRead delivers file contents (and optional recovered draft) to Editor.OpenFile.
type FileRead struct {
	Path     string
	Text     string
	Stamp    string
	HasDraft bool
	Draft    string
	DraftOf  string
	Err      error
}

// FileWritten reports the outcome of a host WriteFile effect to Editor.FileWritten.
type FileWritten struct {
	Path    string
	Stamp   string
	Changed bool
	Err     error
}

// Key is one terminal key press forwarded to or passed back from the editor.
type Key struct {
	Name string
	Rune rune
}

// Choice is one selectable option inside a Pick event.
type Choice struct {
	ID, Label, Detail, Badge, Color string
}

// KeyBinding describes one default editor key binding.
type KeyBinding struct {
	Key       string
	Mode      string
	When      string
	Command   string
	EndsCount bool
}

// DefaultKeys returns the standard key bindings for all editor views and insert mode.
func DefaultKeys() []KeyBinding {
	var out []KeyBinding
	add := func(when string, rows ...[2]string) {
		for _, r := range rows {
			for name := range strings.FieldsSeq(r[0]) {
				out = append(out, KeyBinding{Key: name, Mode: "normal", When: when, EndsCount: true, Command: r[1]})
			}
		}
	}
	add("open==true", [][2]string{{"tab", "next_view"}, {"backtab", "prev_view"}, {"ctrl+s", "save"}, {"alt+n", "next_file"}}...)
	add("open==true && view!=text", [][2]string{{"u", "undo"}, {"ctrl+r", "redo"}}...)
	add("view==tree", [][2]string{
		{"enter", "open"}, {"space", "fold"}, {"E", "fold_all"}, {"O ctrl+e", "edit"}, {"C", "edit_raw"}, {"R", "rename"},
		{"o", "add"}, {"a", "add_inside"}, {"x", "remove"}, {"p", "put"}, {"D", "duplicate"}, {"K", "up"}, {"J", "down"}, {"~", "sort"},
		{"y", "copy"}, {"Y", "copy_path"}, {"f", "find_path"}, {"=", "indent"}, {"-", "compact"},
	}...)
	add("view==table", [][2]string{
		{"enter O ctrl+e", "edit"}, {"m", "scope"}, {"E", "wide"}, {"+", "wider"}, {"-", "narrower"}, {"=", "plain_width"}, {"~", "sort"},
		{"o", "add"}, {"a", "add_above"}, {"x", "remove"}, {"p", "put"}, {"D", "duplicate"}, {"K", "up"}, {"J", "down"},
		{"A", "add_column"}, {"R", "rename"}, {"<", "left"}, {">", "right"}, {"y", "copy"}, {"Y", "copy_row"},
	}...)
	add("view==outline", [][2]string{
		{"enter O ctrl+e", "open"}, {"K", "up"}, {"J", "down"}, {">", "deeper"}, {"<", "higher"}, {"y", "copy"}, {"Y", "copy_path"},
	}...)
	add("view==text && form==markdown", [2]string{"ctrl+t", "toggle_box"})
	for _, r := range [][2]string{{"esc", "normal"}, {"enter", "newline"}, {"tab", "indent_here"}, {"ctrl+s", "save"}} {
		out = append(out, KeyBinding{Key: r[0], Mode: "insert", Command: r[1]})
	}
	return out
}

// Event is a sealed side-effect requested by Editor for the host to perform.
type Event interface{ editorEvent() }

// Status displays a status or error message.
type Status struct {
	Text  string
	IsErr bool
}

// Copy copies Text to the clipboard with a human description What.
type Copy struct {
	Text string
	What string
}

// Prompt requests a text-entry dialog whose submitted text should be returned via Command(Arg, 0, answer).
type Prompt struct {
	Title   string
	Body    string
	Hint    string
	Initial string
	Arg     string
}

// Pick requests a choice picker dialog whose chosen ID should be returned via Command(Arg, 0, id).
type Pick struct {
	Title   string
	Hint    string
	Arg     string
	Choices []Choice
}

// WriteFile asks the host to persist Text to Path, checking Stamp Of unless Force is true.
type WriteFile struct {
	Path  string
	Text  string
	Of    string
	Force bool
}

// ReadFile asks the host to reload Path from disk and deliver it via OpenFile.
type ReadFile struct {
	Path string
}

// KeepDraft asks the host to save or forget an unsaved draft for Path.
type KeepDraft struct {
	Path   string
	Text   string
	Of     string
	Forget bool
}

// Mode notifies the host whether text insert mode is active.
type Mode struct {
	Insert bool
}

// Pass returns keys the Vim text editor did not consume so the host can resolve them.
type Pass struct {
	Keys []Key
}

// Back requests leaving the editor (e.g. after :q or :wq once saved).
type Back struct{}

func (Status) editorEvent()    {}
func (Copy) editorEvent()      {}
func (Prompt) editorEvent()    {}
func (Pick) editorEvent()      {}
func (WriteFile) editorEvent() {}
func (ReadFile) editorEvent()  {}
func (KeepDraft) editorEvent() {}
func (Mode) editorEvent()      {}
func (Pass) editorEvent()      {}
func (Back) editorEvent()      {}

// Facts is a pure read-only snapshot of Editor state for keymaps and host chrome.
type Facts struct {
	Open      bool
	View      View
	Form      Form
	Changed   bool
	Path      string
	Scope     string
	Across    int
	HasAcross bool
	TakesKeys bool
	Editing   bool
	Caret     int
	TextLen   int
	EditText  string
	Search    searchbox.State
	Cursor    host.Cursor
}

// Editor holds the strictly encapsulated state of open files, active lens, search box,
// and settings. Leaving a file preserves unsaved edits in memory.
type Editor struct {
	files      []*file
	cur        *file
	search     *searchbox.Box
	settings   Settings
	filter     Filter
	hasFilter  bool
	emptyLines []string
	preview    PreviewFunc
}

// New creates an Editor configured by opts. A zero opts.Settings uses DefaultSettings();
// call ApplySettings explicitly to disable every boolean setting.
func New(opts Options) *Editor {
	settings := opts.Settings
	if settings == (Settings{}) {
		settings = DefaultSettings()
	}
	return &Editor{
		search:     searchbox.New(),
		settings:   settings,
		emptyLines: slices.Clone(opts.EmptyLines),
		preview:    opts.Preview,
	}
}

// vimKeys restricts keys reserved for the host unless all is true.
func vimKeys(all bool) []modal.Binding {
	if all {
		return nil
	}
	return []modal.Binding{{Mode: "motion", Keys: ";"}, {Mode: "motion", Keys: ","}}
}

// ApplySettings updates behavioral settings and syncs them into the active file/lens.
func (e *Editor) ApplySettings(s Settings) {
	e.settings = s
	if e.cur != nil {
		e.applyToCurrent()
	}
}

// SetPreview updates the optional Markdown preview layout hook (nil restores reader.DefaultLayout).
func (e *Editor) SetPreview(fn PreviewFunc) {
	e.preview = fn
	if e.cur != nil {
		e.applyToCurrent()
	}
}

// SetFilter installs an external compiled Filter for tree, table, and outline lenses.
// Pass a zero Filter to restore the built-in fuzzy matcher over the search box.
func (e *Editor) SetFilter(f Filter) {
	e.filter = f
	e.hasFilter = f.Matcher != nil
	if e.cur != nil {
		e.cur.settle(e.activeFilter())
	}
}

func (e *Editor) activeFilter() Filter {
	if e.hasFilter {
		return e.filter
	}
	q := e.search.Text()
	m := searchbox.Compile("fuzzy", q)
	return Filter{Key: "fuzzy\x00" + m.Query(), Matcher: m}
}

func (e *Editor) applyToCurrent() {
	if e.cur == nil {
		return
	}
	e.cur.editor().Bind(vimKeys(e.settings.VimKeys))
	switch l := e.cur.lens().(type) {
	case *textLens:
		l.look(e.settings.Wrap, e.settings.LineNumbers)
	case *previewLens:
		l.setRenderer(e.preview)
	}
}

// Dirty returns the paths of all open files with unsaved modifications.
func (e *Editor) Dirty() []string {
	var out []string
	for _, f := range e.files {
		if f.dirty() {
			out = append(out, f.at())
		}
	}
	return out
}

// HasFile reports whether any file is currently open.
func (e *Editor) HasFile() bool { return e.cur != nil }

// Path returns the path of the active file, or "".
func (e *Editor) Path() string {
	if e.cur == nil {
		return ""
	}
	return e.cur.at()
}

// Text returns the full current text buffer of the active file, or "".
func (e *Editor) Text() string {
	if e.cur == nil {
		return ""
	}
	return e.cur.text()
}

// View returns the active lens view of the current file, or "".
func (e *Editor) View() View {
	if e.cur == nil {
		return ""
	}
	return e.cur.lens().view()
}

// Form returns the detected document format of the active file, or "".
func (e *Editor) Form() Form {
	if e.cur == nil {
		return ""
	}
	return e.cur.form()
}

// SearchText returns the current query in the editor's search box.
func (e *Editor) SearchText() string { return e.search.Text() }

// CursorPos returns the 0-based (line, col) cursor position in the active file's text editor.
func (e *Editor) CursorPos() modal.Pos {
	if e.cur == nil {
		return modal.Pos{}
	}
	return e.cur.editor().Cursor()
}

// Facts returns a pure read-only snapshot of editor state for keymaps and host chrome.
func (e *Editor) Facts() Facts {
	f := e.cur
	if f == nil {
		return Facts{}
	}
	out := Facts{
		Open:    true,
		View:    f.lens().view(),
		Form:    f.form(),
		Changed: f.dirty(),
		Path:    f.at(),
		Search:  e.search.State(),
	}
	f.lens().facts(&out)
	return out
}

func (e *Editor) finish(was *file, out []Event, leaving bool) []Event {
	if e.cur == nil {
		return out
	}
	e.cur.settle(e.activeFilter())
	if e.cur != was {
		e.applyToCurrent()
	}
	return append(out, e.cur.keepDraft(leaving)...)
}

// OpenFile opens or switches to a file delivered by the host.
func (e *Editor) OpenFile(in FileRead) []Event {
	was := e.cur
	out := e.fileRead(in, e.settings.StructureFirst)
	return e.finish(was, out, false)
}

// FileWritten reports the result of a host file write operation.
func (e *Editor) FileWritten(in FileWritten) []Event {
	was := e.cur
	out := e.fileWritten(in)
	return e.finish(was, out, false)
}

// Settle updates viewport dimensions and scrolloff for the active lens.
func (e *Editor) Settle(w, h, scrolloff int) {
	if e.cur == nil {
		return
	}
	e.applyToCurrent()
	e.cur.lens().size(w, max(1, h-chrome), scrolloff, e.settings.ScrollPastEnd)
	e.cur.settle(e.activeFilter())
}

// Command executes a named editor or lens command.
func (e *Editor) Command(name string, count int, arg string) []Event {
	if e.cur == nil {
		return nil
	}
	was := e.cur
	out := e.command(cmdArg{name: name, n: count, arg: arg})
	return e.finish(was, out, false)
}

// Press forwards a raw key press to the Vim modal text editor.
func (e *Editor) Press(name string, r rune) []Event {
	if e.cur == nil {
		return nil
	}
	was := e.cur
	out := e.heard(e.cur.editor().Press(modal.Key{Name: name, Rune: r}))
	return e.finish(was, out, false)
}

// InsertText inserts pasted text into the active text view.
func (e *Editor) InsertText(text string) []Event {
	if e.cur == nil || !e.cur.inText() {
		return nil
	}
	was := e.cur
	out := e.heard(e.cur.editor().Type(strings.ReplaceAll(text, "\r", "")))
	return e.finish(was, out, false)
}

// ReplaceText replaces back runes before the caret in text view with text.
func (e *Editor) ReplaceText(back int, text string) []Event {
	if e.cur == nil || !e.cur.inText() {
		return nil
	}
	was := e.cur
	out := e.heard(e.cur.editor().Replace(back, strings.ReplaceAll(text, "\r", "")))
	return e.finish(was, out, false)
}

// Type delivers a single typed rune to the Vim modal text editor.
func (e *Editor) Type(r rune) []Event {
	if e.cur == nil {
		return nil
	}
	was := e.cur
	out := e.heard(e.cur.editor().Press(modal.Key{Name: string(r), Rune: r}))
	return e.finish(was, out, false)
}

// Edit applies a readline editing operation to the Vim modal text editor.
func (e *Editor) Edit(op string) []Event {
	if e.cur == nil {
		return nil
	}
	was := e.cur
	out := e.heard(e.cur.editor().Readline(op))
	return e.finish(was, out, false)
}

// Search delivers a searchbox input event, updating text search or structured lens filtering.
func (e *Editor) Search(in searchbox.Input) []Event {
	if e.cur == nil {
		return nil
	}
	was := e.cur
	e.search.Do(in)
	if in.Op != searchbox.OpModeChanged {
		e.searchText()
	}
	return e.finish(was, nil, false)
}

// Select moves the active lens cursor to row index.
func (e *Editor) Select(index int) []Event {
	if e.cur == nil {
		return nil
	}
	was := e.cur
	e.cur.lens().choose(index)
	return e.finish(was, nil, false)
}

// Column steps horizontally (column in table view, fold/descend in tree view).
func (e *Editor) Column(step int) []Event {
	if e.cur == nil {
		return nil
	}
	was := e.cur
	e.cur.lens().column(step)
	return e.finish(was, nil, false)
}

// Click handles a mouse click on a painted editor hit zone.
func (e *Editor) Click(kind string, index, sub int) []Event {
	if e.cur == nil {
		return nil
	}
	was := e.cur
	e.cur.lens().click(clickTarget{kind: kind, index: index, sub: sub})
	return e.finish(was, nil, false)
}

// Wheel scrolls the active lens by delta steps.
func (e *Editor) Wheel(delta int) []Event {
	if e.cur == nil {
		return nil
	}
	was := e.cur
	e.cur.lens().wheel(delta)
	return e.finish(was, nil, false)
}

// Leave flushes any pending draft immediately when the user navigates away or closes the window.
func (e *Editor) Leave() []Event {
	if e.cur == nil {
		return nil
	}
	return e.finish(e.cur, nil, true)
}

func (e *Editor) searchText() {
	ed, text := e.cur.editor(), e.search.Text()
	if !e.cur.inText() {
		return
	}
	ed.Search(text)
	if text != "" {
		ed.SearchFrom(ed.Cursor())
	}
}

func (e *Editor) heard(out modal.Outcome) []Event {
	f := e.cur
	var effects []Event
	for _, ev := range out.Events {
		switch ev.Kind {
		case modal.Yanked:
			effects = append(effects, Copy{Text: ev.Text, What: counted(ev.Text)})
		case modal.Message:
			effects = append(effects, Status{Text: ev.Text, IsErr: ev.Failed})
		case modal.Write:
			if ev.Text != "" {
				return append(effects, problem("The editor saves a file under its own name")...)
			}
			f.stay()
			effects = append(effects, f.save(consent{broken: ev.Force, overwrite: ev.Force})...)
		case modal.Quit:
			if waits(effects) {
				f.leavesSaved()
				continue
			}
			effects = append(effects, Back{})
		case modal.Reload:
			effects = append(effects, e.reload(ev.Force)...)
		case modal.Unknown:
			effects = append(effects, problem("Editor has no command "+ev.Text)...)
		}
	}
	if len(out.Unused) == 1 && out.Unused[0].Name == ":" && e.settings.VimKeys {
		return append(effects, Prompt{Title: "Vim command", Hint: "12 · %s/old/new/g · 3,8d · w · wq · e!", Arg: "command_line"})
	}
	effects = append(effects, Mode{Insert: f.typing()})
	if len(out.Unused) > 0 {
		pass := Pass{}
		for _, k := range out.Unused {
			pass.Keys = append(pass.Keys, Key{Name: k.Name, Rune: k.Rune})
		}
		effects = append(effects, pass)
	}
	return effects
}

func counted(text string) string {
	switch n := strings.Count(text, "\n"); {
	case n > 1:
		return fmt.Sprintf("%d lines", n)
	case n == 1:
		return "1 line"
	}
	return fmt.Sprintf("%d characters", utf8.RuneCountInString(text))
}

type cmdArg struct {
	name string
	n    int
	arg  string
}

type clickTarget struct {
	kind  string
	index int
	sub   int
}

func (e *Editor) command(c cmdArg) []Event {
	f := e.cur
	switch c.name {
	case "save":
		f.stay()
		return f.save(consent{})
	case "which_one":
		switch c.arg {
		case "broken":
			return f.save(consent{broken: true})
		case "mine":
			return f.save(consent{broken: true, overwrite: true})
		case "disk":
			return e.reload(true)
		}
		f.stay()
		return nil
	case "next_view":
		return e.turn(f.next(1))
	case "prev_view":
		return e.turn(f.next(-1))
	case "next_file":
		if len(e.files) < 2 {
			return status("This is the only open file")
		}
		e.cur = e.files[(slices.Index(e.files, f)+1)%len(e.files)]
		return e.turn(status("%s", e.cur.at()))
	case "undo":
		if !f.editor().Undo() {
			return status("Nothing to undo")
		}
		if f.lens().view() == ViewOutline {
			f.parse()
			f.lens().open(f.editor().Offset(f.editor().Cursor()))
		}
		return nil
	case "redo":
		if !f.editor().Redo() {
			return status("Nothing to redo")
		}
		if f.lens().view() == ViewOutline {
			f.parse()
			f.lens().open(f.editor().Offset(f.editor().Cursor()))
		}
		return nil
	case "command_line":
		return e.heard(f.editor().Execute(c.arg))
	case "normal":
		return e.heard(f.editor().Press(modal.Key{Name: "esc"}))
	case "newline":
		return e.heard(f.editor().Readline("newline"))
	case "indent_here":
		return e.heard(f.editor().Readline("tab"))
	case "toggle_box":
		splices := structdoc.ToggleBox(f.text(), f.editor().Cursor().Line)
		if splices == nil {
			return status("This line has no box, as in - [ ] milk")
		}
		f.change(splices)
		return nil
	}
	if name, ok := strings.CutPrefix(c.name, answerPrefix); ok {
		return f.lens().answer(name, c.arg)
	}
	was := f.lens()
	out := f.lens().command(c)
	if f.lens() != was {
		return e.turn(out)
	}
	return out
}

func (e *Editor) turn(out []Event) []Event {
	e.search.Do(searchbox.Input{Op: "clear"})
	e.cur.editor().Search("")
	return append(out, Mode{Insert: e.cur.typing()})
}

func (e *Editor) fileRead(in FileRead, structureFirst bool) []Event {
	if in.Err != nil {
		return problem(in.Err.Error())
	}
	if i := slices.IndexFunc(e.files, func(f *file) bool { return f.at() == in.Path }); i >= 0 {
		e.cur = e.files[i]
		return e.turn(e.cur.readAgain(in))
	}
	f := openFile(in, e.preview)
	e.files, e.cur = append(e.files, f), f
	e.applyToCurrent()
	var out []Event
	if structureFirst && strings.TrimSpace(f.text()) != "" {
		out = f.show(f.views()[0])
	}
	switch {
	case f.dirty():
		out = append(out, status("What you did not save in %s is back. Undo takes it away", f.name())...)
	case in.Stamp == "":
		out = append(out, status("%s is new. It is made when you save", f.name())...)
	}
	return e.turn(out)
}

func (e *Editor) fileWritten(in FileWritten) []Event {
	i := slices.IndexFunc(e.files, func(f *file) bool { return f.at() == in.Path })
	switch {
	case i < 0:
		return nil
	case in.Changed:
		return []Event{Pick{
			Title: e.files[i].name() + " was changed on the disk since you opened it", Hint: "Nothing is saved yet", Arg: "which_one",
			Choices: []Choice{
				{ID: "keep", Label: "Go on editing", Detail: "Save nothing now", Color: "cyan"},
				{ID: "mine", Label: "Save my text over it", Detail: "What is on the disk now is lost", Color: "orange"},
				{ID: "disk", Label: "Load the one from the disk", Detail: "My changes are lost", Color: "orange"},
			},
		}}
	case in.Err != nil:
		e.files[i].stay()
		return problem("Not saved: " + in.Err.Error())
	}
	f := e.files[i]
	out := f.wasSaved(in.Stamp)
	if f.leaving() && f == e.cur {
		out = append(out, Back{})
	}
	f.stay()
	return out
}

func (e *Editor) reload(force bool) []Event {
	f := e.cur
	if f.dirty() && !force {
		return problem(f.name() + " has changes that are not saved. e! drops them")
	}
	e.files = slices.DeleteFunc(e.files, func(o *file) bool { return o == f })
	return []Event{KeepDraft{Path: f.at(), Forget: true}, ReadFile{Path: f.at()}}
}

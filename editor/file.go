package editor

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"ofam.dev/o-edit/modal"
	"ofam.dev/o-edit/structdoc"
)

// DetectForm returns the document Form inferred from a file's extension.
func DetectForm(path string) Form {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".json", ".jsonl", ".ndjson", ".geojson", ".webmanifest":
		return FormJSON
	case ".csv", ".tsv":
		return FormTable
	case ".md", ".markdown", ".mdx":
		return FormMarkdown
	}
	return FormText
}

// file is an open file. The text in ed is the single source of truth: every lens reads
// its structure from it and mutates it there, sharing one undo history and save state.
type file struct {
	path   string
	is     Form
	ed     *modal.Editor
	lenses []lens
	now    lens
	stamp  string // disk stamp this buffer was loaded from
	saved  int    // revision of ed matching disk
	kept   int    // revision kept as a draft
	leave  bool   // :wq waits until saved

	read    int // revision that structure was last parsed from
	json    *structdoc.JSON
	table   *structdoc.Table
	outline *structdoc.Outline
	bad     error
}

func openFile(in FileRead, preview PreviewFunc) *file {
	f := &file{path: in.Path, is: DetectForm(in.Path)}
	f.load(in)
	text := &textLens{file: f, wrap: true, numbers: true}
	switch f.is {
	case FormJSON:
		f.lenses = []lens{newTreeLens(f), newSheetLens(f), text}
	case FormTable:
		f.lenses = []lens{newSheetLens(f), text}
	case FormMarkdown:
		f.lenses = []lens{text, &headLens{file: f}, &previewLens{file: f, render: preview}}
	default:
		f.lenses = []lens{text}
	}
	f.now = text
	return f
}

func (f *file) load(in FileRead) {
	opts := modal.Options{KeepIndent: true, KeepLists: f.is == FormMarkdown, Bindings: vimKeys(false)}
	if f.is == FormJSON {
		opts.Indent = "  "
	}
	f.ed = modal.New(in.Text, opts)
	f.saved, f.kept, f.stamp, f.read = f.ed.Revision(), f.ed.Revision(), in.Stamp, -1
	if in.HasDraft && in.Draft != in.Text {
		f.ed.Edit(modal.Edit{End: len(in.Text), Text: in.Draft})
		f.kept, f.stamp = f.ed.Revision(), in.DraftOf
	}
}

func (f *file) name() string          { return filepath.Base(f.path) }
func (f *file) folder() string        { return filepath.Dir(f.path) }
func (f *file) at() string            { return f.path }
func (f *file) form() Form            { return f.is }
func (f *file) editor() *modal.Editor { return f.ed }
func (f *file) text() string          { return f.ed.Text() }
func (f *file) lens() lens            { return f.now }
func (f *file) onDisk() string        { return f.stamp }
func (f *file) dirty() bool           { return f.ed.Revision() != f.saved }
func (f *file) inText() bool          { return f.now.view() == ViewText }
func (f *file) typing() bool          { return f.inText() && f.ed.Mode() == modal.Insert }

func (f *file) views() []View {
	out := make([]View, len(f.lenses))
	for i, l := range f.lenses {
		out[i] = l.view()
	}
	return out
}

func (f *file) parse() {
	if f.read == f.ed.Revision() {
		return
	}
	f.read = f.ed.Revision()
	f.json, f.table, f.outline, f.bad = nil, nil, nil, nil
	text := f.text()
	switch f.is {
	case FormJSON:
		if strings.TrimSpace(text) != "" {
			f.json, f.bad = structdoc.ParseJSON(text, structdoc.HasLines(f.path))
		}
	case FormTable:
		f.table, f.bad = structdoc.ParseTable(text, structdoc.Separator(f.path, text))
	case FormMarkdown:
		f.outline = structdoc.ParseOutline(text)
	}
}

func (f *file) jsonNow() *structdoc.JSON       { return f.json }
func (f *file) tableNow() *structdoc.Table     { return f.table }
func (f *file) outlineNow() *structdoc.Outline { return f.outline }
func (f *file) parsed() bool                   { return f.read == f.ed.Revision() }

func (f *file) wrong() string {
	if f.bad == nil {
		return ""
	}
	return fmt.Sprintf("Line %d: %s", f.wrongAt().Line+1, f.bad)
}

func (f *file) wrongAt() modal.Pos {
	var bad *structdoc.SyntaxError
	if errors.As(f.bad, &bad) {
		return f.ed.At(bad.Offset)
	}
	return modal.Pos{}
}

func (f *file) change(all []structdoc.Splice) {
	edits := make([]modal.Edit, len(all))
	for i, s := range all {
		edits[i] = modal.Edit(s)
	}
	f.ed.Edit(edits...)
	f.parse()
}

func (f *file) apply(splices []structdoc.Splice, err error) []Event {
	if err != nil {
		return problem(err.Error())
	}
	f.change(splices)
	return nil
}

func (f *file) next(step int) []Event {
	n := len(f.lenses)
	return f.show(f.lenses[(slices.Index(f.lenses, f.now)+step+n)%n].view())
}

func (f *file) show(to View) []Event {
	f.parse()
	i := slices.Index(f.views(), to)
	if i < 0 || f.lenses[i] == f.now {
		return nil
	}
	l := f.lenses[i]
	at := f.now.place()
	if wrong := f.wrong(); wrong != "" && l.view() != ViewText && l.view() != ViewPreview {
		f.toText(f.wrongAt())
		return problem(fmt.Sprintf("%s. The %s is there when that is right", wrong, to))
	}
	if why := l.open(at); why != "" {
		f.toText(f.ed.At(at))
		return status("%s", why)
	}
	f.now = l
	return nil
}

func (f *file) toText(at modal.Pos) {
	for _, l := range f.lenses {
		if l.view() == ViewText {
			f.now = l
		}
	}
	f.ed.Go(at)
}

func (f *file) settle(filter Filter) {
	const quick = 512 << 10
	if f.inText() {
		if f.ed.Mode() != modal.Insert && !f.parsed() && len(f.ed.Text()) <= quick {
			f.parse()
		}
		return
	}
	f.parse()
	if f.bad != nil && f.now.view() != ViewPreview {
		f.toText(f.wrongAt())
		return
	}
	f.now.settle(filter)
}

type consent struct{ broken, overwrite bool }

func (f *file) save(yes consent) []Event {
	if !f.dirty() && f.stamp != "" && !yes.overwrite {
		return status("%s has no changes", f.name())
	}
	f.parse()
	if f.bad != nil && !yes.broken && f.is == FormJSON {
		if f.ed.Mode() != modal.Insert {
			f.toText(f.wrongAt())
		}
		return []Event{Pick{
			Title: f.name() + " is not right yet", Hint: f.wrong(), Arg: "which_one",
			Choices: []Choice{
				{ID: "keep", Label: "Go on editing", Detail: "The cursor is where it goes wrong", Color: "cyan"},
				{ID: "broken", Label: "Save it as it is", Detail: "Programs that read it will fail", Color: "orange"},
			},
		}}
	}
	return []Event{WriteFile{Path: f.path, Text: f.text(), Of: f.stamp, Force: yes.overwrite}}
}

func (f *file) stay()         { f.leave = false }
func (f *file) leavesSaved()  { f.leave = true }
func (f *file) leaving() bool { return f.leave }

func waits(effects []Event) bool {
	return slices.ContainsFunc(effects, func(e Event) bool {
		switch e.(type) {
		case WriteFile, Pick:
			return true
		}
		return false
	})
}

func (f *file) wasSaved(stamp string) []Event {
	f.stamp, f.saved, f.kept = stamp, f.ed.Revision(), f.ed.Revision()
	return append(status("Saved %s", f.path), KeepDraft{Path: f.path, Forget: true})
}

func (f *file) readAgain(in FileRead) []Event {
	switch {
	case f.stamp == in.Stamp:
		return nil
	case f.dirty():
		return problem(f.name() + " was changed on the disk too. Saving asks which one you want")
	}
	at := f.ed.Cursor()
	f.load(in)
	f.ed.Go(at)
	return status("%s was changed on the disk and is loaded again", f.name())
}

func (f *file) keepDraft(now bool) []Event {
	const few = 20
	since := f.ed.Revision() - f.kept
	if since == 0 || !now && f.ed.Mode() == modal.Insert && max(since, -since) < few {
		return nil
	}
	f.kept = f.ed.Revision()
	return []Event{KeepDraft{Path: f.path, Text: f.text(), Of: f.stamp, Forget: !f.dirty()}}
}

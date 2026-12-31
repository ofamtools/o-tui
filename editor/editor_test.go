package editor

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/screen"
	"ofam.dev/o-tui/searchbox"
)

type desk struct {
	t    *testing.T
	ed   *Editor
	last []Event
	copy string
}

func open(t *testing.T, name, text string) *desk {
	t.Helper()
	d := &desk{t: t, ed: New(Options{})}
	d.take(d.ed.OpenFile(FileRead{Path: "/work/" + name, Text: text, Stamp: "one"}))
	d.ed.Settle(100, 24, 0)
	return d
}

func (d *desk) take(ev []Event) *desk {
	d.last = ev
	for _, e := range ev {
		if c, ok := e.(Copy); ok {
			d.copy = c.Text
		}
	}
	return d
}

func (d *desk) cmd(name string) *desk { return d.take(d.ed.Command(name, 0, "")) }

func (d *desk) answer(text string) *desk {
	d.t.Helper()
	for _, e := range d.last {
		if q, ok := e.(Prompt); ok {
			return d.take(d.ed.Command(q.Arg, 0, text))
		}
	}
	d.t.Fatalf("no prompt is open: %#v", d.last)
	return d
}

func (d *desk) keys(text string) *desk {
	for _, r := range text {
		d.take(d.ed.Press(string(r), r))
	}
	return d
}

func (d *desk) at(path string) *desk {
	return d.take(d.ed.Command("go_path", 0, path))
}

func (d *desk) want(text string) *desk {
	d.t.Helper()
	if got := d.ed.Text(); got != text {
		d.t.Fatalf("the text is\n%s\nand not\n%s", got, text)
	}
	return d
}

func (d *desk) view(want View) *desk {
	d.t.Helper()
	if got := d.ed.View(); got != want {
		d.t.Fatalf("the view is %s, not %s", got, want)
	}
	return d
}

func (d *desk) screen() string {
	d.ed.Settle(100, 24, 0)
	s := screen.NewScreen(100, 24)
	d.ed.Draw(s, screen.Rect{W: 100, H: 24}, screen.DefaultPalette(), true)
	var out strings.Builder
	for y := range 24 {
		for x := range 100 {
			c := s.CellAt(x, y)
			if c.Rune == 0 {
				c = vt.Cell{Rune: ' '}
			}
			out.WriteRune(c.Rune)
		}
		out.WriteByte('\n')
	}
	return out.String()
}

func (d *desk) shows(texts ...string) *desk {
	d.t.Helper()
	got := d.screen()
	for _, text := range texts {
		if !strings.Contains(got, text) {
			d.t.Fatalf("%q is not on the screen:\n%s", text, got)
		}
	}
	return d
}

const orders = `{
  "shop": "north",
  "orders": [
    {"id": 7, "state": "open"},
    {"id": 8, "state": "done"}
  ]
}
`

func TestTreeChangesValuesAndKeepsTheRest(t *testing.T) {
	d := open(t, "orders.json", orders).view(ViewTree).shows("shop", "north", "orders", "$ · object")
	d.at("orders[1].state").cmd("edit").answer("open").want(strings.Replace(orders, "done", "open", 1))
	d.cmd("undo").want(orders)
	d.at("shop").cmd("rename").answer("store").want(strings.Replace(orders, "shop", "store", 1)).cmd("undo")
	d.at("orders[0]").cmd("remove").want("{\n  \"shop\": \"north\",\n  \"orders\": [\n    {\"id\": 8, \"state\": \"done\"}\n  ]\n}\n")
	d.at("orders[0]").cmd("put")
	if !d.ed.Facts().Changed {
		t.Fatal("a changed file has to report Changed")
	}
	d.at("orders[1].id").cmd("copy_path")
	if d.copy != "orders[1].id" {
		t.Fatalf("copied the path %q", d.copy)
	}
	d.cmd("copy")
	if d.copy != "7" {
		t.Fatalf("copied the value %q", d.copy)
	}
}

func TestTreeAddsAKeyAndAValue(t *testing.T) {
	d := open(t, "a.json", `{"a": 1}`)
	d.at("a").cmd("add").answer("b").answer("[1, 2]").want(`{"a": 1, "b": [1, 2]}`)
	d.at("b").cmd("add_inside").answer("three").want(`{"a": 1, "b": [1, 2, "three"]}`)
	d.at("a").cmd("add").answer("b")
	if len(d.last) != 1 || !d.last[0].(Status).IsErr {
		t.Fatalf("a key that is there already has to be refused: %#v", d.last)
	}
	d.at("a").cmd("edit").answer(`"no`)
	if !strings.HasPrefix(d.ed.Text(), `{"a": "\"no"`) {
		t.Fatalf("a text that is no JSON is a string: %s", d.ed.Text())
	}
}

func TestTreeFoldsAndSearches(t *testing.T) {
	d := open(t, "orders.json", orders).at("orders").cmd("fold")
	if n := d.ed.Facts().Cursor.Size; n != 3 {
		t.Fatalf("%d rows with the orders closed, want 3", n)
	}
	d.take(d.ed.Search(searchbox.Input{Paste: "done"}))
	if s := d.screen(); !strings.Contains(s, "done") || strings.Contains(s, "north") {
		t.Fatalf("the search shows what matches, also in what is closed:\n%s", s)
	}
}

// A custom Filter matcher can toggle between hiding rows and keeping all rows.
type keepAllMatcher struct{}

func (keepAllMatcher) IsEmpty() bool                { return true }
func (keepAllMatcher) Fuzzy() bool                  { return false }
func (keepAllMatcher) MatchText(string) (int, bool) { return 0, true }

func TestTheRowsFollowTheFilterStyle(t *testing.T) {
	hide := Filter{Key: "sub\x00done", Matcher: searchbox.Compile("substring", "done")}
	keep := Filter{Key: "keep\x00done", Matcher: keepAllMatcher{}}

	d := open(t, "orders.json", orders)
	allTree := d.ed.Facts().Cursor.Size

	d.ed.SetFilter(hide)
	if got := d.ed.Facts().Cursor.Size; got != 4 {
		t.Fatalf("filtered tree rows = %d, want 4", got)
	}
	d.ed.SetFilter(keep)
	if got := d.ed.Facts().Cursor.Size; got != allTree {
		t.Fatalf("keep-all tree rows = %d, want %d", got, allTree)
	}

	d.at("orders[1].state").cmd("next_view").view(ViewTable)
	d.ed.SetFilter(hide)
	if got := d.ed.Facts().Cursor.Size; got != 1 {
		t.Fatalf("filtered table rows = %d, want 1", got)
	}
	d.ed.SetFilter(keep)
	if got := d.ed.Facts().Cursor.Size; got != 2 {
		t.Fatalf("keep-all table rows = %d, want 2", got)
	}
}

func TestTheSameJSONIsATableAndText(t *testing.T) {
	d := open(t, "orders.json", orders).at("orders[1].state")
	d.cmd("next_view").view(ViewTable).shows("id", "state", "done", "row 2 of 2")
	d.cmd("edit").answer("sent").want(strings.Replace(orders, "done", "sent", 1)).cmd("undo")
	d.cmd("next_view").view(ViewText)
	if at := d.ed.CursorPos(); at.Line != 4 {
		t.Fatalf("the text is at line %d and not at the cell", at.Line+1)
	}
	d.cmd("next_view").view(ViewTree)
	if got := d.screen(); !strings.Contains(got, "orders[1]") {
		t.Fatalf("the tree status did not show orders[1]:\n%s", got)
	}
}

const people = "name,city\nAda,\"London, UK\"\nBob,Oslo\n"

func TestTableEditsCSV(t *testing.T) {
	d := open(t, "people.csv", people).view(ViewTable).shows("name", "city", "London, UK", "Oslo")
	d.take(d.ed.Column(1))
	if f := d.ed.Facts(); !f.HasAcross || f.Across != 1 {
		t.Fatalf("the host must see the step to column 1, got %+v", f)
	}
	d.take(d.ed.Column(-1))
	d.take(d.ed.Column(1)).cmd("edit").answer(`a "b"`).want("name,city\nAda,\"a \"\"b\"\"\"\nBob,Oslo\n").cmd("undo")
	d.cmd("add").want("name,city\nAda,\"London, UK\"\n,\nBob,Oslo\n").cmd("undo")
	d.take(d.ed.Select(0)).cmd("down").want("name,city\nBob,Oslo\nAda,\"London, UK\"\n").cmd("undo")
	d.cmd("add_column").answer("age").want("name,city,age\nAda,\"London, UK\",\nBob,Oslo,\n").cmd("undo")
	d.cmd("left").want("city,name\n\"London, UK\",Ada\nOslo,Bob\n").cmd("undo")
	d.take(d.ed.Select(0)).cmd("scope").cmd("remove").want("name,city\nBob,Oslo\n").cmd("put").want("name,city\nBob,Oslo\nAda,\"London, UK\"\n")
}

func TestTheOutlineMovesSections(t *testing.T) {
	d := open(t, "notes.md", "# A\n\none\n\n# B\n\ntwo\n").view(ViewText)
	d.cmd("next_view").view(ViewOutline).cmd("down").want("# B\n\ntwo\n\n# A\n\none\n").cmd("undo")
	d.cmd("deeper").want("## A\n\none\n\n# B\n\ntwo\n").cmd("undo")
	d.take(d.ed.Select(1)).cmd("open").view(ViewText)
	if at := d.ed.CursorPos(); at.Line != 4 {
		t.Fatalf("enter goes to line %d", at.Line+1)
	}
	d.cmd("prev_view").view(ViewPreview).shows("two")
}

func TestTextHasVimKeysAndGivesTheOthersBack(t *testing.T) {
	d := open(t, "a.txt", "one two\n").view(ViewText)
	d.keys("dw").want("two\n").keys("ihello ")
	if !d.ed.Facts().Editing {
		t.Fatal("i starts to type")
	}
	d.take(d.ed.Type('!')).cmd("normal").want("hello !two\n")
	d.keys(";")
	if len(d.last) == 0 || d.last[len(d.last)-1].(Pass).Keys[0].Name != ";" {
		t.Fatalf("; must be passed back to host when VimKeys is false: %#v", d.last)
	}
}

func TestBrokenJSONOpensWhereItIsWrong(t *testing.T) {
	d := open(t, "a.json", "{\n  \"a\": 1,\n  oops\n}\n").view(ViewText).shows("line 3", "oops")
	d.keys("kA").take(d.ed.Edit("backspace")).cmd("normal").keys("jdd").cmd("next_view").view(ViewTree)
}

func TestSavingAsksWhenTheFileHasChanged(t *testing.T) {
	d := open(t, "a.txt", "one\n").keys("x").cmd("save")
	w, ok := d.last[0].(WriteFile)
	if !ok || w.Of != "one" || w.Text != "ne\n" || w.Force {
		t.Fatalf("saving asked for %#v", d.last)
	}
	d.take(d.ed.FileWritten(FileWritten{Path: "/work/a.txt", Changed: true}))
	pick, ok := d.last[0].(Pick)
	if !ok || !d.ed.Facts().Changed {
		t.Fatalf("a changed file has to ask: %#v", d.last)
	}
	d.take(d.ed.Command(pick.Arg, 0, "mine"))
	if w := d.last[0].(WriteFile); !w.Force {
		t.Fatal("the answer saves over it")
	}
	d.take(d.ed.FileWritten(FileWritten{Path: "/work/a.txt", Stamp: "two"}))
	if d.ed.Facts().Changed || len(d.ed.Dirty()) != 0 {
		t.Fatal("a saved file has no changes")
	}
	if k, ok := d.last[len(d.last)-1].(KeepDraft); !ok || !k.Forget {
		t.Fatalf("the draft goes once it is saved: %#v", d.last)
	}
}

func TestADraftComesBackAndUndoTakesItAway(t *testing.T) {
	d := open(t, "a.txt", "one\n").keys("x")
	draft, ok := d.last[len(d.last)-1].(KeepDraft)
	if !ok || draft.Text != "ne\n" || draft.Of != "one" {
		t.Fatalf("no draft was kept: %#v", d.last)
	}
	d.keys("iab").take(d.ed.Leave())
	if last, ok := d.last[len(d.last)-1].(KeepDraft); !ok || last.Text != "abne\n" {
		t.Fatalf("closing the window keeps what is being typed: %#v", d.last)
	}
	again := &desk{t: t, ed: New(Options{})}
	again.take(again.ed.OpenFile(FileRead{Path: draft.Path, Text: "one\n", Stamp: "one", HasDraft: true, Draft: draft.Text, DraftOf: draft.Of})).want("ne\n")
	again.keys("u").want("one\n")
}

func TestLeavingAFileKeepsItsChanges(t *testing.T) {
	d := open(t, "a.txt", "one\n").keys("x")
	d.take(d.ed.OpenFile(FileRead{Path: "/work/b.txt", Text: "two\n", Stamp: "b"})).want("two\n").shows("1 other file not saved")
	d.take(d.ed.OpenFile(FileRead{Path: "/work/a.txt", Text: "one\n", Stamp: "one"})).want("ne\n")
}

func TestSavingBrokenJSONStillAsksAboutTheDisk(t *testing.T) {
	d := open(t, "a.json", "{}\n").keys("x").cmd("save")
	pick, ok := d.last[0].(Pick)
	if !ok {
		t.Fatalf("a text that is not right has to ask: %#v", d.last)
	}
	d.take(d.ed.Command(pick.Arg, 0, pick.Choices[1].ID))
	if w, ok := d.last[0].(WriteFile); !ok || w.Force || w.Of != "one" {
		t.Fatalf("only the syntax was agreed to: %#v", d.last)
	}
}

func TestSaveAndQuitLeavesOnlyOnceSaved(t *testing.T) {
	left := func(d *desk) bool {
		return slices.ContainsFunc(d.last, func(e Event) bool { _, back := e.(Back); return back })
	}
	run := func(d *desk, line string) *desk { return d.take(d.ed.Command("command_line", 0, line)) }
	saved, failed := FileWritten{Path: "/work/a.json", Stamp: "two"}, FileWritten{Path: "/work/a.json", Err: errors.New("disk full")}
	for _, line := range []string{"wq", "x"} {
		if !left(run(open(t, "a.json", "{}\n"), line)) {
			t.Fatalf("%s without changes leaves", line)
		}
		d := open(t, "a.json", "{}\n").keys("x")
		if run(d, line); left(d) {
			t.Fatalf("%s left with a question open", line)
		}
		if d.take(d.ed.Command("which_one", 0, "broken")); left(d) {
			t.Fatalf("%s left before the file was saved", line)
		}
		if d.take(d.ed.FileWritten(failed)); left(d) || !d.ed.Facts().Changed {
			t.Fatalf("%s left although saving failed", line)
		}
		if d.take(d.ed.FileWritten(saved)); left(d) {
			t.Fatal("a later save does not leave")
		}
		d.keys("x")
		run(d, line+"!")
		if d.take(d.ed.FileWritten(saved)); !left(d) {
			t.Fatalf("%s leaves once it is saved: %#v", line, d.last)
		}
	}
}

func TestEmptyStateAndDefaultKeys(t *testing.T) {
	ed := New(Options{EmptyLines: []string{"No file open.", "Open any file to edit."}})
	if ed.HasFile() || ed.Facts().Open {
		t.Fatal("new editor should have no open file")
	}
	sc := screen.NewScreen(60, 10)
	ed.Draw(sc, screen.Rect{W: 60, H: 10}, screen.DefaultPalette(), true)
	if len(DefaultKeys()) < 20 {
		t.Fatalf("expected full DefaultKeys table, got %d", len(DefaultKeys()))
	}
}

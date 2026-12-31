package editor

import (
	"slices"

	"ofam.dev/o-edit/modal"
	"ofam.dev/o-edit/structdoc"
	"ofam.dev/o-tui/presenter"
)

// headLens shows the heading outline of a Markdown file.
type headLens struct {
	file  *file
	rows  presenter.List
	shown []int // matching section indices
	goal  int   // 1-based section index to focus once rows settle
}

func (t *headLens) view() View { return ViewOutline }

func (t *headLens) sections() []structdoc.Section {
	if t.file.outlineNow() == nil {
		return nil
	}
	return t.file.outlineNow().Sections()
}

func (t *headLens) open(at int) string {
	t.settle(Filter{})
	for i, s := range t.sections() {
		if s.Span().Start <= at {
			t.choose(i)
		}
	}
	return ""
}

func (t *headLens) place() int {
	if i := t.section(); i >= 0 {
		return t.sections()[i].Span().Start
	}
	return 0
}

func (t *headLens) settle(filter Filter) {
	t.shown = nil
	for i, s := range t.sections() {
		if filter.match(s.Title()) {
			t.shown = append(t.shown, i)
		}
	}
	if i := slices.Index(t.shown, t.goal-1); i >= 0 {
		t.choose(i)
	}
	t.goal = 0
}

func (t *headLens) size(_, h, scrolloff int, pastEnd bool) {
	t.rows.SetScrollPastEnd(pastEnd)
	t.rows.SettleWithScrolloff(len(t.shown), h, scrolloff)
}
func (t *headLens) choose(row int) { t.rows.Select(row, len(t.shown)) }
func (t *headLens) wheel(delta int) {
	t.rows.ScrollPast(delta, len(t.shown))
	t.choose(t.rows.At(len(t.shown)) + delta)
}
func (t *headLens) click(in clickTarget)          { t.choose(in.index) }
func (t *headLens) column(int)                    {}
func (t *headLens) answer(string, string) []Event { return nil }

func (t *headLens) facts(out *Facts) {
	top, bottom := t.rows.ViewRange(len(t.shown))
	out.Cursor = cursorOf(t.rows.At(len(t.shown)), len(t.shown), top, bottom, chrome)
}

func (t *headLens) section() int {
	if len(t.shown) == 0 {
		return -1
	}
	return t.shown[t.rows.At(len(t.shown))]
}

func (t *headLens) command(c cmdArg) []Event {
	i := t.section()
	if i < 0 {
		return problem("There is no heading here. A line that starts with # is one")
	}
	section := t.sections()[i]
	n := max(1, c.n)
	switch c.name {
	case "open", "edit":
		t.file.toText(modal.Pos{Line: section.Line()})
		return nil
	case "deeper", "higher":
		if c.name == "higher" {
			n = -n
		}
		return t.file.apply(t.file.outlineNow().Shift(i, n))
	case "up", "down":
		step := 1
		if c.name == "up" {
			step = -1
		}
		var splices []structdoc.Splice
		if splices, i = t.file.outlineNow().Move(i, step); splices == nil {
			return problem("There is no section of that level on that side")
		}
		t.file.change(splices)
		t.goal = i + 1
	case "copy":
		return []Event{Copy{Text: section.Span().Of(t.file.text()), What: "the section " + section.Title()}}
	case "copy_path":
		return []Event{Copy{Text: section.Title(), What: "the heading"}}
	}
	return nil
}

package host_test

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"ofam.dev/o-tui/host"
	"ofam.dev/o-tui/presenter"
	"ofam.dev/o-tui/renderer"
	"ofam.dev/o-tui/screen"
	"ofam.dev/o-tui/value"
)

const simpleListView = `{"ID": "test_list", "Shape": "page", "Sources": [{"Name": "rows", "From": "rows"}],
 "Root": {"use": "list", "args": {"of": "rows"}, "children": [{"use": "text", "each": "rows", "args": {"prop": "title"}}]}}`

func newTestHost(n int) *host.Host {
	return host.New(host.Spec{
		View:    []byte(simpleListView),
		Arrange: presenter.NewList,
		Read: func(host.Snapshot) host.Reading {
			lines := make([]host.Line, n)
			for i := range n {
				title := fmt.Sprintf("row-%02d", i)
				lines[i] = host.Line{
					Key:    title,
					HitID:  "id-" + title,
					Values: func() []value.Field { return []value.Field{host.Text("title", title)} },
				}
			}
			return host.Reading{Lines: lines}
		},
	})
}

func TestHostObeysScrollPastEndAndScrolloff(t *testing.T) {
	on := host.StaticSnapshot{PastEnd: true}
	h := newTestHost(30)
	h.Do(host.Settle{W: 40, H: 10, Scrolloff: 3}, on)

	// Cursor down to last row leaves 3 blank rows below (top=23).
	h.Do(host.Select{Index: 29}, on)
	if got := h.Facts(on).Cursor.ViewTop; got != 23 {
		t.Fatalf("Select last with scroll_past_end=true: ViewTop=%d, want 23", got)
	}

	// Wheel down advances past 23 up to last - scrolloff (26) and stops there.
	h.Do(host.Wheel{Delta: 3}, on)
	if got := h.Facts(on).Cursor.ViewTop; got != 26 {
		t.Fatalf("Wheel +3 at end: ViewTop=%d, want 26", got)
	}
	h.Do(host.Wheel{Delta: 10}, on)
	if got := h.Facts(on).Cursor.ViewTop; got != 26 {
		t.Fatalf("Wheel +10 past maxTop: ViewTop=%d, want 26", got)
	}

	// Reversing back up reaches 0 cleanly.
	h.Do(host.Select{Index: 28}, on)
	if got := h.Facts(on).Cursor.ViewTop; got != 25 {
		t.Fatalf("Select 28 from maxTop: ViewTop=%d, want 25", got)
	}
	h.Do(host.Select{Index: 0}, on)
	if got := h.Facts(on).Cursor.ViewTop; got != 0 {
		t.Fatalf("Select 0: ViewTop=%d, want 0", got)
	}

	// Turning scroll_past_end off restores bottom-clamped top (20).
	off := host.StaticSnapshot{PastEnd: false}
	h.Do(host.Settle{W: 40, H: 10, Scrolloff: 3}, off)
	h.Do(host.Select{Index: 29}, off)
	h.Do(host.Wheel{Delta: 10}, off)
	if got := h.Facts(off).Cursor.ViewTop; got != 20 {
		t.Fatalf("with scroll_past_end=false: ViewTop=%d, want 20", got)
	}
}

// Rows that fit again are in sight, also when the cursor is on the last one.
func TestHostShowsAllRowsAgainWhenItGrows(t *testing.T) {
	on := host.StaticSnapshot{PastEnd: true}
	h := newTestHost(5)
	h.Do(host.Settle{W: 40, H: 1}, on)
	h.Do(host.Select{Index: 4}, on)
	h.Do(host.Settle{W: 40, H: 10}, on)
	if got := h.Facts(on).Cursor.ViewTop; got != 0 {
		t.Fatalf("5 rows in 10 lines: the first in sight is %d, want 0", got)
	}
}

func TestHostClickDoubleClickCustomIntentAndPersistence(t *testing.T) {
	var opened []string
	var customSeen any
	wake := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)

	h := host.New(host.Spec{
		View:    []byte(simpleListView),
		Arrange: presenter.NewOutline,
		Outline: presenter.OutlineRules{Closed: true},
		Read: func(host.Snapshot) host.Reading {
			return host.Reading{
				Wake: wake,
				Lines: []host.Line{
					{Key: "root-a", Values: func() []value.Field { return []value.Field{host.Text("title", "Root A")} }},
					{Key: "child-a1", Under: 1, Values: func() []value.Field { return []value.Field{host.Text("title", "Child A1")} }},
					{Key: "root-b", Values: func() []value.Field { return []value.Field{host.Text("title", "Root B")} }},
				},
			}
		},
		Do: func(in host.Intent, _ host.Snapshot) ([]host.Effect, bool) {
			switch in := in.(type) {
			case host.Command:
				if in.Name == "open" {
					opened = append(opened, "open")
					return []host.Effect{"opened"}, true
				}
			case host.CustomIntent:
				customSeen = in.Value
				return []host.Effect{"custom-ok"}, true
			}
			return nil, false
		},
	})

	h.Do(host.Settle{W: 40, H: 10}, nil)
	if !h.WakeAt().Equal(wake) {
		t.Fatalf("WakeAt = %v, want %v", h.WakeAt(), wake)
	}
	if w, hi := h.Size(); w != 40 || hi != 10 {
		t.Fatalf("Size = (%d,%d), want (40,10)", w, hi)
	}

	// Closed outline starts with only roots listed.
	if listed := h.Listed(); len(listed) != 2 || listed[0] != 0 || listed[1] != 2 {
		t.Fatalf("initial Listed = %v, want [0 2]", listed)
	}

	// Show opens parent when child is hidden.
	h.Show("child-a1", "root-a", nil)
	if !h.Open("root-a") {
		t.Fatalf("root-a should be open after Show(child-a1, root-a)")
	}
	if i, ok := h.Current(); !ok || i != 1 {
		t.Fatalf("Current = (%d,%v), want (1,true)", i, ok)
	}

	// Double-click moves to index 2 and triggers Command{Name:"open"}.
	effs := h.Do(host.Click{Index: 2, Double: true}, nil)
	if len(effs) != 1 || effs[0] != "opened" || len(opened) != 1 {
		t.Fatalf("double-click effects = %v opened=%v", effs, opened)
	}
	if h.At() != 2 {
		t.Fatalf("At after click = %d, want 2", h.At())
	}

	// CustomIntent flows through Do and returns its effects.
	effs = h.Do(host.CustomIntent{Value: 42}, nil)
	if customSeen != 42 || len(effs) != 1 || effs[0] != "custom-ok" {
		t.Fatalf("CustomIntent seen=%v effs=%v", customSeen, effs)
	}

	// Keep + Resume restores both cursor key and folded state.
	raw, err := json.Marshal(h.Keep(nil, host.Text("extra", "ok")))
	if err != nil {
		t.Fatalf("marshal Keep: %v", err)
	}
	h2 := host.New(host.Spec{
		View:    []byte(simpleListView),
		Arrange: presenter.NewOutline,
		Outline: presenter.OutlineRules{Closed: true},
		Read: func(host.Snapshot) host.Reading {
			return host.Reading{Lines: []host.Line{
				{Key: "root-a", Values: func() []value.Field { return []value.Field{host.Text("title", "Root A")} }},
				{Key: "child-a1", Under: 1, Values: func() []value.Field { return []value.Field{host.Text("title", "Child A1")} }},
				{Key: "root-b", Values: func() []value.Field { return []value.Field{host.Text("title", "Root B")} }},
			}}
		},
	})
	h2.Resume(raw, nil)
	if !h2.Open("root-a") {
		t.Fatalf("Resume did not restore open state of root-a")
	}
	if i, ok := h2.Current(); !ok || i != 2 {
		t.Fatalf("Resume Current = (%d,%v), want (2,true)", i, ok)
	}
}

func TestHostDrawHooksPaintersAndHitZones(t *testing.T) {
	view := `{
		"ID": "test.canvas",
		"Shape": "page",
		"Sources": [{"Name": "rows", "From": "rows"}],
		"Root": {
			"use": "rows",
			"args": {"tracks": ["*", 1]},
			"children": [
				{
					"use": "list",
					"args": {"of": "rows"},
					"children": [
						{
							"use": "box",
							"each": "rows",
							"args": {"hit": "row", "traits": ["record"]},
							"children": [{"use": "text", "args": {"prop": "title"}}]
						}
					]
				},
				{"use": "canvas", "args": {"name": "footer"}}
			]
		}
	}`

	var painted host.Place
	var texts []renderer.PlacedText
	var marks []int

	h := host.New(host.Spec{
		View:    []byte(view),
		Arrange: presenter.NewList,
		Scope:   "modal",
		Read: func(host.Snapshot) host.Reading {
			return host.Reading{Lines: []host.Line{
				{Key: "k1", HitID: "rec-1", Values: func() []value.Field { return []value.Field{host.Toned("title", "Alpha", "cyan")} }},
				{Key: "k2", HitID: "rec-2", Values: func() []value.Field { return []value.Field{host.Words("title", host.Word{Text: "Beta", Bold: true})} }},
			}}
		},
		Painters: map[string]host.Painter{
			"footer": func(p host.Place) { painted = p },
		},
	})

	h.Do(host.Settle{W: 30, H: 6}, nil)
	if r, ok := h.Area("footer"); !ok || r.H != 1 || r.Y != 5 {
		t.Fatalf("Area(footer) = (%+v, %v), want Y=5 H=1", r, ok)
	}

	scr := screen.NewScreen(30, 6)
	h.Draw(host.Canvas{
		Screen:  scr,
		Area:    screen.Rect{W: 30, H: 6},
		Palette: screen.DefaultPalette(),
		Live:    true,
		User:    "ctx-token",
		OnText:  func(pt renderer.PlacedText) { texts = append(texts, pt) },
		OnMark:  func(line int, _ value.Ref, _ screen.Rect) { marks = append(marks, line) },
	}, nil)

	if painted.Canvas.User != "ctx-token" || painted.Line != -1 || painted.Rect.Y != 5 {
		t.Fatalf("Painter received %+v", painted)
	}
	if len(texts) == 0 {
		t.Fatalf("expected OnText callbacks during Draw")
	}
	if len(marks) != 2 || marks[0] != 0 || marks[1] != 1 {
		t.Fatalf("OnMark lines = %v, want [0 1]", marks)
	}
	z, ok := scr.HitAt(0, 0)
	if !ok || z.Scope != "modal" || z.Kind != "row" || z.ID != "rec-1" || z.Index != 0 {
		t.Fatalf("HitAt(0,0) = (%+v, %v), want scope=modal kind=row id=rec-1 index=0", z, ok)
	}
}

func TestHostDoSettleDoesNotDoubleRead(t *testing.T) {
	reads := 0
	h := host.New(host.Spec{
		View:    []byte(simpleListView),
		Arrange: presenter.NewList,
		Read: func(host.Snapshot) host.Reading {
			reads++
			return host.Reading{Lines: []host.Line{
				{Key: "row-0", Values: func() []value.Field { return []value.Field{host.Text("title", "Row 0")} }},
			}}
		},
		Do: func(host.Intent, host.Snapshot) ([]host.Effect, bool) {
			return nil, false
		},
	})

	h.Do(host.Settle{W: 40, H: 10, Scrolloff: 2}, host.StaticSnapshot{PastEnd: true})
	if reads != 1 {
		t.Fatalf("Host.Do(Settle) called Read %d times, want 1", reads)
	}

	// When Spec.Do explicitly handles Settle (handled=true), the post-Do Refresh still runs.
	handledReads := 0
	h2 := host.New(host.Spec{
		View:    []byte(simpleListView),
		Arrange: presenter.NewList,
		Read: func(host.Snapshot) host.Reading {
			handledReads++
			return host.Reading{Lines: []host.Line{
				{Key: "row-0", Values: func() []value.Field { return []value.Field{host.Text("title", "Row 0")} }},
			}}
		},
		Do: func(host.Intent, host.Snapshot) ([]host.Effect, bool) {
			return nil, true
		},
	})
	h2.Do(host.Settle{W: 40, H: 10}, nil)
	if handledReads != 2 {
		t.Fatalf("Host.Do(Settle) with handled=true called Read %d times, want 2", handledReads)
	}
}

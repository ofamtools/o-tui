package presenter

import (
	"math/rand/v2"
	"testing"

	"ofam.dev/o-tui/value"
)

func TestScrollPastEndCursorAndWheelWithScrolloff(t *testing.T) {
	d, _ := data(30)
	c := NewList(d, value.RegionState{}, Shape{Scrolloff: 3, ScrollPastEnd: true})

	move := func(by int) (at, top int) {
		c, _, _ = c.Transition(value.UIMotion{Kind: value.MotionMove, By: by, Height: 10})
		win, _ := c.Window(10)
		return c.State().At, win.First
	}
	wheel := func(by int) (at, top int) {
		c, _, _ = c.Transition(value.UIMotion{Kind: value.MotionMove, Name: "wheel", By: by, Height: 10})
		win, _ := c.Window(10)
		return c.State().At, win.First
	}

	// Moving cursor down reaches row 26 at top 20 (normal scrolloff=3).
	if at, top := move(26); at != 26 || top != 20 {
		t.Fatalf("at 26: got at=%d top=%d, want 26, 20", at, top)
	}
	// Continuing past where the last item becomes visible keeps advancing top with 3 trailing rows.
	for i, wantTop := range []int{21, 22, 23} {
		if at, top := move(1); at != 27+i || top != wantTop {
			t.Fatalf("step %d: got at=%d top=%d, want %d, %d", i, at, top, 27+i, wantTop)
		}
	}

	// Wheel scrolling down at the end keeps advancing top up to last - scrolloff (29 - 3 = 26).
	if at, top := wheel(2); at != 29 || top != 25 {
		t.Fatalf("wheel +2 at end: got at=%d top=%d, want 29, 25", at, top)
	}
	if at, top := wheel(3); at != 29 || top != 26 {
		t.Fatalf("wheel +3 at maxTop: got at=%d top=%d, want 29, 26", at, top)
	}
	// Further wheeling down stops right before the last item crosses the scrolloff boundary.
	if at, top := wheel(10); at != 29 || top != 26 {
		t.Fatalf("wheel +10 past maxTop: got at=%d top=%d, want 29, 26", at, top)
	}

	// Reversing back up with k smoothly scrolls back up obeying scrolloff and reaches 0 cleanly.
	if at, top := move(-1); at != 28 || top != 25 {
		t.Fatalf("k from maxTop: got at=%d top=%d, want 28, 25", at, top)
	}
	for c.State().At > 0 {
		move(-1)
	}
	if win, _ := c.Window(10); c.State().At != 0 || win.First != 0 {
		t.Fatalf("after reversing to 0: at=%d top=%d, want 0, 0", c.State().At, win.First)
	}
}

func TestScrollPastEndZeroScrolloffStopsAtLastRow(t *testing.T) {
	d, _ := data(30)
	c := NewList(d, value.RegionState{}, Shape{Scrolloff: 0, ScrollPastEnd: true})

	// Jump to last row (G): with scrolloff=0, full last page [20..29] is shown.
	c, _, _ = c.Transition(value.UIMotion{Kind: value.MotionMove, By: 29, Height: 10})
	if win, items := c.Window(10); win.First != 20 || len(items) != 10 {
		t.Fatalf("G with scrolloff=0: first=%d len=%d, want 20, 10", win.First, len(items))
	}

	// Wheeling down scrolls until only the last row (29) remains at screen row 0.
	for _, want := range []int{23, 26, 29, 29} {
		c, _, _ = c.Transition(value.UIMotion{Kind: value.MotionMove, Name: "wheel", By: 3, Height: 10})
		win, items := c.Window(10)
		if win.First != want {
			t.Fatalf("wheel down: first=%d, want %d", win.First, want)
		}
		if want == 29 && (len(items) != 1 || items[0].Ref().ID != "29") {
			t.Fatalf("at maxTop=29: items=%d firstID=%v, want 1 item (29)", len(items), items[0].Ref().ID)
		}
	}

	// Wheeling back up reaches 0 cleanly.
	for range 12 {
		c, _, _ = c.Transition(value.UIMotion{Kind: value.MotionMove, Name: "wheel", By: -3, Height: 10})
	}
	if win, _ := c.Window(10); c.State().At != 0 || win.First != 0 {
		t.Fatalf("wheel back to top: at=%d first=%d, want 0, 0", c.State().At, win.First)
	}
}

func TestScrollPastEndSmallListsAndVariableHeights(t *testing.T) {
	// List shorter than scrolloff stays anchored at 0.
	d2, _ := data(2)
	c2 := NewList(d2, value.RegionState{}, Shape{Scrolloff: 3, ScrollPastEnd: true})
	c2, _, _ = c2.Transition(value.UIMotion{Kind: value.MotionMove, Name: "wheel", By: 10, Height: 10})
	if win, _ := c2.Window(10); win.First != 0 {
		t.Fatalf("2-row list with scrolloff=3: first=%d, want 0", win.First)
	}

	// Short list (5 rows in 10 lines, scrolloff=3): maxTop = 4 - 3 = 1.
	d5, _ := data(5)
	c5 := NewList(d5, value.RegionState{}, Shape{Scrolloff: 3, ScrollPastEnd: true})
	c5, _, _ = c5.Transition(value.UIMotion{Kind: value.MotionMove, By: 4, Height: 10})
	if win, _ := c5.Window(10); win.First != 0 {
		t.Fatalf("5-row cursor at last in 10 lines: first=%d, want 0", win.First)
	}
	c5, _, _ = c5.Transition(value.UIMotion{Kind: value.MotionMove, Name: "wheel", By: 5, Height: 10})
	if win, _ := c5.Window(10); win.First != 1 {
		t.Fatalf("5-row wheel past end: first=%d, want 1", win.First)
	}

	// Variable-height rows + grouped sections: last row stays visible and re-settle is idempotent.
	d, _ := data(40)
	cv := NewList(d, value.RegionState{}, Shape{
		Lines: "lines", Group: "part", HeadingLines: 1, Gap: 1, Scrolloff: 3, ScrollPastEnd: true,
	})
	cv, _, _ = cv.Transition(value.UIMotion{Kind: value.MotionMove, By: 39, Height: 10})
	cv, _, _ = cv.Transition(value.UIMotion{Kind: value.MotionMove, Name: "wheel", By: 20, Height: 10})
	win1, items := cv.Window(10)
	if len(items) == 0 || items[len(items)-1].Ref().ID != "39" {
		t.Fatalf("variable height past end: last row not visible (first=%d, items=%d)", win1.First, len(items))
	}
	cv, _, _ = cv.Transition(value.UIMotion{Kind: value.MotionMove, Height: 10})
	if win2, _ := cv.Window(10); win2.First != win1.First {
		t.Fatalf("re-settle oscillated: %d -> %d", win1.First, win2.First)
	}
}

func TestScrollPastEndTallRowsInvariantsAndWheel(t *testing.T) {
	// Deterministic tall-row wheel past end and reversal.
	d := tall{caret: -1}
	for range 30 {
		d.parents, d.lines, d.above = append(d.parents, -1), append(d.lines, 1), append(d.above, 0)
	}
	c := NewOutline(value.Loaded[Dataset]{Value: d, State: value.Ready}, value.RegionState{}, Shape{
		Lines: "lines", Scrolloff: 3, ScrollPastEnd: true, Tall: TallRows{On: true, Above: "above"},
	})
	c, _, _ = c.Transition(value.UIMotion{Kind: value.MotionMove, By: 29, Height: 10})
	if got := c.State().TopLine; got != 23 {
		t.Fatalf("tall cursor at 29: TopLine=%d, want 23", got)
	}
	c, _, _ = c.Transition(value.UIMotion{Kind: value.MotionMove, Name: "wheel", By: 10, Height: 10})
	if got := c.State().TopLine; got != 26 {
		t.Fatalf("tall wheel past end: TopLine=%d, want 26", got)
	}
	c, _, _ = c.Transition(value.UIMotion{Kind: value.MotionMove, Name: "wheel", By: -3, Height: 10})
	if got := c.State().TopLine; got != 23 {
		t.Fatalf("tall wheel up from maxTop: TopLine=%d, want 23", got)
	}

	// Randomized tall rows with ScrollPastEnd keep cursor in sight on every step.
	r := rand.New(rand.NewPCG(7, 9))
	for round := range 100 {
		td, height := tall{caret: -1}, 1+r.IntN(16)
		for i := range 1 + r.IntN(30) {
			parent := -1
			if i > 0 && r.IntN(3) > 0 {
				parent = r.IntN(i)
				for p := i - 1; p >= 0; p = td.parents[p] {
					if parent = p; r.IntN(2) == 0 {
						break
					}
				}
			}
			td.parents, td.lines, td.above = append(td.parents, parent), append(td.lines, 1+r.IntN(6)), append(td.above, r.IntN(3))
		}
		shape := Shape{
			Lines: "lines", Scrolloff: r.IntN(5), ScrollPastEnd: true,
			Tall: TallRows{On: true, Above: "above", Active: "active", Caret: "caret", Pins: r.IntN(4)},
		}
		oc := NewOutline(value.Loaded[Dataset]{Value: td, State: value.Ready}, value.RegionState{}, shape)
		for step := range 40 {
			m := value.UIMotion{Kind: value.MotionMove, By: r.IntN(5) - 2, Name: "lines", Height: height}
			if r.IntN(3) == 0 {
				m.Name = "wheel"
			}
			oc, _, _ = oc.Transition(m)
			if err := inSight(oc, height, -1); err != "" {
				t.Fatalf("round %d step %d (h=%d): %s", round, step, height, err)
			}
		}
	}
}

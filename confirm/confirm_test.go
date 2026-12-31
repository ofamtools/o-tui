package confirm

import (
	"strings"
	"testing"
	"time"

	"ofam.dev/o-tui/screen"
)

func TestDialogDefaultsToCancelAndToggles(t *testing.T) {
	d := New(Options{
		Title: "Confirm Archive", Badge: "ARCHIVE", TargetLabel: "Item 1",
		TargetIcon: "◆", TargetColor: "cyan", Body: "Archive this item?",
		ConfirmLabel: "Archive", CancelLabel: "Cancel",
	})
	if d.Choice() != 0 || d.Confirming() {
		t.Fatalf("default choice = %d, want 0 (Cancel)", d.Choice())
	}
	if c := d.Cursor(); c.At != 0 || c.Size != 2 {
		t.Fatalf("cursor = %+v, want at=0 size=2", c)
	}
	d.Select(5)
	if d.Choice() != 1 || !d.Confirming() {
		t.Fatalf("clamped choice = %d, want 1", d.Choice())
	}
	if ev := d.Command("toggle"); ev != nil || d.Choice() != 0 {
		t.Fatalf("after toggle = %d (ev=%v), want 0", d.Choice(), ev)
	}
	if ev := d.Command("submit"); ev != (Cancelled{}) {
		t.Fatalf("submit on cancel = %#v, want Cancelled", ev)
	}
	d.StepChoice(1)
	if ev := d.Command("submit"); ev != (Accepted{}) {
		t.Fatalf("submit on confirm = %#v, want Accepted", ev)
	}

	pal := screen.DefaultPalette()
	if d.Accent(pal) != pal.Amber {
		t.Fatal("soft confirm must use Amber accent")
	}
	sc := screen.NewScreen(80, 24)
	d.Draw(sc, screen.Rect{X: 10, Y: 4, W: 60, H: 16}, pal)

	choices := map[int]screen.HitZone{}
	for y := 0; y < 24; y++ {
		for x := 0; x < 80; x++ {
			for _, z := range sc.HitsAt(x, y) {
				if z.Scope == "modal" && z.Kind == "choice" {
					choices[z.Index] = z
				}
			}
		}
	}
	if len(choices) != 2 {
		t.Fatalf("expected 2 modal choice hit zones, got %d (%+v)", len(choices), choices)
	}
	d.Click("choice", 0)
	if d.Choice() != 0 {
		t.Fatalf("choice after clicking cancel = %d, want 0", d.Choice())
	}
	d.Click("choice", 1)
	if d.Choice() != 1 || !d.Confirming() {
		t.Fatalf("choice after clicking confirm = %d, want 1", d.Choice())
	}
}

func TestDialogSettleByChoiceAndScrollUnreadGate(t *testing.T) {
	now := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)
	d := New(Options{
		Title:        "Delete Everything",
		Badge:        "DANGER",
		TargetLabel:  "Cluster",
		Body:         strings.Repeat("Important warning line.\n", 20),
		ConfirmLabel: "Delete",
		CancelLabel:  "Cancel",
		HardDanger:   true,
		Settle:       500 * time.Millisecond,
		ByChoice:     true,
	})
	pal := screen.DefaultPalette()
	if d.Accent(pal) != pal.Rose {
		t.Fatal("HardDanger must use Rose accent")
	}
	// HardDanger ignores DefaultConfirm.
	d2 := New(Options{HardDanger: true, DefaultConfirm: true})
	if d2.Confirming() {
		t.Fatal("HardDanger must default to Cancel even when DefaultConfirm is set")
	}

	sc := screen.NewScreen(60, 16)
	d.Draw(sc, screen.Rect{X: 0, Y: 0, W: 60, H: 16}, pal)
	d.Shown(now)
	if !d.Long() || !d.Unread() {
		t.Fatalf("expected long unread dialog: long=%v unread=%v", d.Long(), d.Unread())
	}
	// Direct 'y' blocked by ByChoice.
	if st, ok := d.Command("confirm").(Status); !ok || !strings.Contains(st.Text, "tab chooses") {
		t.Fatalf("ByChoice confirm = %#v, want Status", st)
	}
	// Selecting Confirm and submitting while unread is blocked.
	d.SetChoice(1)
	d.Pressed("enter", now.Add(2*time.Second))
	if st, ok := d.Command("submit").(Status); !ok || !strings.Contains(st.Text, "did not see all") {
		t.Fatalf("unread submit = %#v, want unread Status", st)
	}
	// Scroll through all lines so every line is seen.
	for top := 0; top < d.Cursor().Size; top++ {
		d.Select(top)
		d.Draw(sc, screen.Rect{X: 0, Y: 0, W: 60, H: 16}, pal)
	}
	if d.Unread() {
		t.Fatal("expected all lines seen after scrolling to bottom")
	}
	// Too soon after previous key is blocked by settle.
	d.Pressed("enter", now.Add(2100*time.Millisecond))
	if st, ok := d.Command("submit").(Status); !ok || !strings.Contains(st.Text, "Too soon") {
		t.Fatalf("early submit = %#v, want settle Status", st)
	}
	// Waiting past 2*settle (same repeated key) allows accept.
	d.Pressed("enter", now.Add(4*time.Second))
	if ev := d.Command("submit"); ev != (Accepted{}) {
		t.Fatalf("settled read submit = %#v, want Accepted", ev)
	}
	if len(DefaultKeys()) == 0 {
		t.Fatal("DefaultKeys should not be empty")
	}
}

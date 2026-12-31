package nearest

import (
	"fmt"
	"strings"
	"testing"
)

func TestPossibleEmptyAndOrdering(t *testing.T) {
	if got := Possible("x", nil); got != "There are none." {
		t.Fatalf("empty Possible = %q, want %q", got, "There are none.")
	}

	got := Possible("staus", []string{"title", "status", "status", "owner", "starStatus"})
	want := "Possible: status, owner, starStatus, title."
	if got != want {
		t.Errorf("Possible = %q, want %q", got, want)
	}

	// Substring matches rank ahead of distant edit-distance matches.
	sub := Possible("bar", []string{"alpha", "sidebar", "omega"})
	if !strings.HasPrefix(sub, "Possible: sidebar,") {
		t.Errorf("substring Possible = %q, want sidebar first", sub)
	}
}

func TestPossibleTruncatesAfterFourteen(t *testing.T) {
	var names []string
	for i := range 17 {
		names = append(names, fmt.Sprintf("item%02d", i))
	}
	got := Possible("", names)
	if !strings.HasSuffix(got, " and 3 more.") {
		t.Errorf("truncated Possible = %q, want suffix %q", got, " and 3 more.")
	}
	if !strings.HasPrefix(got, "Possible: item00, ") {
		t.Errorf("truncated Possible = %q, want sorted prefix", got)
	}
}

func TestPossibleCaseInsensitiveAndUnicode(t *testing.T) {
	got := Possible("CAFÉ", []string{"tea", "café", "cake"})
	if !strings.HasPrefix(got, "Possible: café,") {
		t.Errorf("unicode Possible = %q, want café first", got)
	}
}

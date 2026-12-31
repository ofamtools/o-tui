package value

import "testing"

func TestDisplayChoiceTextWidthAndFits(t *testing.T) {
	d := Display{
		Kind:       DisplayChoice,
		Now:        "on",
		Default:    "off",
		HasDefault: true,
		Choices:    []string{"on", "off"},
	}
	if got := d.ChoiceText(0); got != "on" {
		t.Fatalf("ChoiceText(0) = %q, want on", got)
	}
	if got := d.ChoiceText(1); got != "off"+DefaultSign {
		t.Fatalf("ChoiceText(1) = %q, want off%s", got, DefaultSign)
	}
	if got := d.ChoiceText(-1); got != "" {
		t.Fatalf("ChoiceText(-1) = %q, want empty", got)
	}
	// "on" (2+2=4) + "off°" (4+2=6) = 10
	if got := d.ChoicesWidth(nil); got != 10 {
		t.Fatalf("ChoicesWidth = %d, want 10", got)
	}
	if !d.Fits(10, nil) || d.Fits(9, nil) {
		t.Fatalf("Fits(10)=%v Fits(9)=%v, want true/false", d.Fits(10, nil), d.Fits(9, nil))
	}
	textDisp := Display{Kind: DisplayText, Now: "hello", Word: "text"}
	if textDisp.Fits(100, nil) {
		t.Fatal("non-choice Display should not Fits inline choices")
	}
}

func TestDisplaySummary(t *testing.T) {
	tests := []struct {
		name     string
		d        Display
		wantNow  string
		wantRest string
	}{
		{
			name:     "empty text",
			d:        Display{Kind: DisplayText, Word: "text"},
			wantNow:  "empty",
			wantRest: "text",
		},
		{
			name:     "choice",
			d:        Display{Kind: DisplayChoice, Now: "auto", Choices: []string{"auto", "dark", "light"}},
			wantNow:  "auto",
			wantRest: "1 of 3 choices",
		},
		{
			name:     "several empty",
			d:        Display{Kind: DisplaySeveral, Word: "tag"},
			wantNow:  "none",
			wantRest: "list of tags",
		},
		{
			name:     "several one",
			d:        Display{Kind: DisplaySeveral, Word: "tag", Picked: []string{"alpha"}},
			wantNow:  "1 tag",
			wantRest: "alpha",
		},
		{
			name:     "several many",
			d:        Display{Kind: DisplaySeveral, Word: "tag", Picked: []string{"alpha", "beta"}},
			wantNow:  "2 tags",
			wantRest: "alpha, beta",
		},
		{
			name:     "known",
			d:        Display{Kind: DisplayKnown, Now: "cyan", Word: "color"},
			wantNow:  "cyan",
			wantRest: "color, or type one",
		},
	}
	for _, tc := range tests {
		now, rest := tc.d.Summary()
		if now != tc.wantNow || rest != tc.wantRest {
			t.Errorf("%s: Summary() = (%q, %q), want (%q, %q)", tc.name, now, rest, tc.wantNow, tc.wantRest)
		}
	}
}

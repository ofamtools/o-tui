package value

import (
	"fmt"
	"strings"
)

// DefaultSign marks the built-in default choice in an inline choice display.
const DefaultSign = "°"

// DisplayKind classifies how a property value is presented to a user.
type DisplayKind uint8

const (
	DisplayText DisplayKind = iota
	DisplayChoice
	DisplaySeveral
	DisplayKnown
	DisplayRef
)

// Display is an immutable, domain-free description of a property value for UI rendering:
// what it is currently set to, what its default is, and what other choices exist.
type Display struct {
	Kind       DisplayKind
	Now        string
	Default    string
	HasDefault bool
	Choices    []string
	Picked     []string
	Word       string
}

// ChoiceText returns the rendered label for Choices[i], appending DefaultSign when
// Choices[i] is the default value.
func (d Display) ChoiceText(i int) string {
	if i < 0 || i >= len(d.Choices) {
		return ""
	}
	if d.HasDefault && d.Choices[i] == d.Default {
		return d.Choices[i] + DefaultSign
	}
	return d.Choices[i]
}

// ChoicesWidth returns the total cell width of all inline choices (each padded by 2 cells),
// measured with widthOf (or len([]rune) when widthOf is nil).
func (d Display) ChoicesWidth(widthOf func(string) int) int {
	if widthOf == nil {
		widthOf = func(s string) int { return len([]rune(s)) }
	}
	w := 0
	for i := range d.Choices {
		w += widthOf(d.ChoiceText(i)) + 2
	}
	return w
}

// Fits reports whether d is a DisplayChoice whose choices all fit within maxW cells.
func (d Display) Fits(maxW int, widthOf func(string) int) bool {
	return d.Kind == DisplayChoice && d.ChoicesWidth(widthOf) <= maxW
}

// Summary formats d as a compact (now, rest) pair when choices are not rendered inline:
// the current value on the left and a brief descriptor of what goes there on the right.
func (d Display) Summary() (now, rest string) {
	now = d.Now
	if now == "" {
		now = "empty"
	}
	switch d.Kind {
	case DisplayChoice:
		return now, fmt.Sprintf("1 of %d choices", len(d.Choices))
	case DisplaySeveral:
		if len(d.Picked) == 0 {
			return "none", "list of " + d.Word + "s"
		}
		return fmt.Sprintf("%d %s", len(d.Picked), pluralWord(d.Word, len(d.Picked))), strings.Join(d.Picked, ", ")
	case DisplayKnown:
		return now, d.Word + ", or type one"
	}
	return now, d.Word
}

func pluralWord(word string, n int) string {
	if n == 1 {
		return word
	}
	return word + "s"
}

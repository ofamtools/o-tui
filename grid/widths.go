// Package grid provides reusable terminal table/grid layout and cell painting:
// content-aware column sizing, horizontal viewport windowing, focus scopes (cell/row/column),
// tree/outline prefix markers, and clickable hit-zone registration over screen.Screen.
package grid

import (
	"strings"

	"github.com/mattn/go-runewidth"
)

const (
	MinWidth   = 8  // minimum column width in terminal cells
	EvenWidth  = 10 // minimum even-split width from which columns share width equally
	PlainWidth = 18 // default plain column width
	Step       = 8  // width delta for widen/narrow commands
)

// Focus scopes describe whether keyboard focus applies to a single cell, a whole row, or a column.
const (
	Cell   = "cell"
	Row    = "row"
	Column = "column"
)

// NextScope cycles Cell -> Row -> Column -> Cell.
func NextScope(scope string) string {
	switch scope {
	case Cell:
		return Row
	case Row:
		return Column
	}
	return Cell
}

// ScopeLabel returns the compact badge text for scope ("CELL", "ROW", "COL").
func ScopeLabel(scope string) string {
	if scope == Column {
		return "COL"
	}
	return strings.ToUpper(scope)
}

// Fit describes column width preferences and content measurements for Widths.
type Fit struct {
	Body       int  // available width in cells for all columns
	Even       bool // share width evenly when all columns fit comfortably
	AutoExpand bool // content-aware balanced sizing and auto-expansion of FocusCol
	FocusCol   int  // focused column index (used when HasFocus is true)
	HasFocus   bool // whether FocusCol is active
	Plain      func(col int) int
	Chosen     func(col int) int // explicitly chosen width for col, or 0
	Wide       func(col int) bool
	Content    func(col int) int // measured content width needed for col
}

// Widths computes the cell width of n columns, each including one trailing spacing cell.
func (f Fit) Widths(n int) []int {
	if n == 0 {
		return nil
	}
	body := max(f.Body, MinWidth)
	out := make([]int, n)
	plainOf := f.Plain
	if plainOf == nil {
		plainOf = func(int) int { return PlainWidth }
	}
	chosenOf := f.Chosen
	if chosenOf == nil {
		chosenOf = func(int) int { return 0 }
	}
	wideOf := f.Wide
	if wideOf == nil {
		wideOf = func(int) bool { return false }
	}
	touched := false
	for i := range out {
		touched = touched || wideOf(i) || chosenOf(i) > 0
	}
	even := body / n
	if !touched && f.Even && (even >= EvenWidth || n <= 6 && even >= MinWidth) {
		if f.AutoExpand && f.Content != nil {
			return f.fitContentBalanced(n, body, even)
		}
		for i := range out {
			out[i] = even
		}
		return out
	}
	for i := range out {
		w := min(body, plainOf(i))
		if f.Even && even >= EvenWidth {
			w = even
		}
		if f.AutoExpand && f.HasFocus && i == f.FocusCol && f.Content != nil && chosenOf(i) == 0 && !wideOf(i) {
			need := f.Content(i)
			capW := max(w, min(body, max(body/2, 42)))
			if need > w {
				w = min(need, capW)
			}
		}
		if chosen := chosenOf(i); chosen > 0 {
			w = Clamp(chosen, MinWidth, body)
		}
		if wideOf(i) {
			contentW := 0
			if f.Content != nil {
				contentW = f.Content(i)
			}
			w = Clamp(max(contentW, min(body, max(w+14, 28))), EvenWidth, body)
		}
		out[i] = Clamp(w, MinWidth, body)
	}
	return out
}

// fitContentBalanced starts from balanced widths, reclaims unused slack from compact
// columns, and allocates it to columns whose values would otherwise truncate,
// prioritizing FocusCol when space is tight.
func (f Fit) fitContentBalanced(n, body, even int) []int {
	out := make([]int, n)
	want := make([]int, n)
	totalWant := 0
	for i := range out {
		want[i] = Clamp(f.Content(i), MinWidth, body)
		totalWant += want[i]
	}
	if totalWant <= body {
		slack := body - totalWant
		add := slack / n
		rem := slack % n
		for i := range out {
			w := want[i] + add
			if i < rem {
				w++
			}
			out[i] = Clamp(w, MinWidth, body)
		}
		return out
	}

	slack := 0
	for i := range out {
		if want[i] < even {
			out[i] = max(MinWidth, want[i])
			slack += even - out[i]
		} else {
			out[i] = even
		}
	}
	slack += body - even*n

	give := func(i int) {
		if slack <= 0 {
			return
		}
		need := want[i] - out[i]
		if need <= 0 {
			return
		}
		take := min(need, slack)
		out[i] += take
		slack -= take
	}
	if f.HasFocus && f.FocusCol >= 0 && f.FocusCol < n {
		give(f.FocusCol)
	}
	for i := range out {
		if f.HasFocus && i == f.FocusCol {
			continue
		}
		give(i)
	}
	if f.HasFocus && f.FocusCol >= 0 && f.FocusCol < n && want[f.FocusCol] > out[f.FocusCol] {
		capW := max(out[f.FocusCol], min(body, max(body/2, 42)))
		out[f.FocusCol] = min(want[f.FocusCol], capW)
	}
	return out
}

// Offset returns the first visible column index so that col stays in view without
// leaving unused trailing space on the right when earlier columns can fill it.
func Offset(widths []int, body, col, offset int) int {
	n := len(widths)
	if n == 0 {
		return 0
	}
	col = Clamp(col, 0, n-1)
	offset = Clamp(offset, 0, col)
	sum := func(from, to int) (used int) {
		for _, w := range widths[from:to] {
			used += w
		}
		return used
	}
	for offset < col && sum(offset, col+1) > body {
		offset++
	}
	for offset > 0 && sum(offset-1, n) <= body {
		offset--
	}
	return offset
}

// View describes the horizontally visible columns and their allocated widths.
type View struct {
	Cols, Widths []int
	Left, Right  bool // true when additional columns exist off-screen on that side
}

// Visible computes the horizontal slice of columns starting at start that fit in body cells.
// A partially visible trailing column is included when at least MinWidth cells remain.
func Visible(widths []int, body, start int) View {
	n := len(widths)
	if n == 0 || body <= 0 {
		return View{}
	}
	start = Clamp(start, 0, n-1)
	v := View{Left: start > 0}
	rest := body
	for i := start; i < n; i++ {
		w := widths[i]
		if w > rest && len(v.Cols) > 0 {
			v.Right = true
			if rest >= MinWidth {
				v.Cols, v.Widths = append(v.Cols, i), append(v.Widths, rest)
			}
			return v
		}
		w = min(w, body)
		v.Cols, v.Widths = append(v.Cols, i), append(v.Widths, w)
		rest -= w
	}
	return v
}

// OneLine collapses line breaks into visible " ↵ " markers and tabs into spaces for single-row cell display.
func OneLine(text string) string {
	return strings.NewReplacer("\r\n", " ↵ ", "\r", " ↵ ", "\n", " ↵ ", "\t", " ").Replace(text)
}

// Wrap breaks text into at most lines rows of w terminal cells, truncating with "…" if clipped.
func Wrap(text string, w, lines int) []string {
	if w <= 0 || lines <= 0 {
		return nil
	}
	text = strings.NewReplacer("\r\n", "\n", "\r", "\n", "\t", "  ").Replace(text)
	if text == "" {
		return []string{"(empty)"}
	}
	var out []string
	raw := strings.Split(text, "\n")
	for _, line := range raw {
		for {
			part := take(line, w)
			out = append(out, part)
			line = line[len(part):]
			if line == "" || len(out) == lines {
				break
			}
		}
		if len(out) == lines {
			if line != "" || len(raw) > 1 {
				if w > 1 {
					out[lines-1] = runewidth.Truncate(out[lines-1], w-1, "") + "…"
				}
			}
			break
		}
	}
	return out
}

func take(s string, w int) string {
	used := 0
	for i, r := range s {
		used += max(0, runewidth.RuneWidth(r))
		if used > w {
			if i == 0 {
				return string(r)
			}
			return s[:i]
		}
	}
	return s
}

// Clamp bounds v to [lo, hi].
func Clamp(v, lo, hi int) int { return max(lo, min(v, hi)) }

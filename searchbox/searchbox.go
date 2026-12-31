// Package searchbox provides an interactive search/filter input buffer, generic
// match/span primitives, and non-Focus semantic match highlighting over screen.Screen.
package searchbox

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"ofam.dev/o-edit/textedit"
)

// OpModeChanged signals that the active filter mode changed so callers can re-anchor row focus.
const OpModeChanged = "mode-changed"

// Input represents one editing event delivered to Box.Do.
type Input struct {
	Rune  rune
	Paste string
	Op    string
}

// State describes the current search text and caret position for rendering.
type State struct {
	Text  string
	Caret int
}

// Span is a half-open rune interval [Start, End) of matched text.
type Span struct {
	Start int
	End   int
}

// Matcher is any compiled query matcher usable by Matches and search highlighting.
type Matcher interface {
	IsEmpty() bool
	Fuzzy() bool
	MatchText(text string) (int, bool)
}

// Box holds a page's private search text buffer.
type Box struct {
	buf *textedit.Buffer
}

// New creates an empty search Box.
func New() *Box { return &Box{buf: textedit.New("")} }

// TypeRune edits a filter buffer, ignoring a repeated search opener ('/') on an empty
// buffer. At the start, typing \/ enters a single literal slash.
func TypeRune(buf *textedit.Buffer, r rune) bool {
	if r == '/' {
		if buf.Len() == 0 {
			return false
		}
		if buf.Cursor() == 1 && strings.HasPrefix(buf.String(), `\`) {
			buf.ReplaceBeforeCaret(1, "/")
			return true
		}
	}
	buf.TypeRune(r)
	return true
}

// Do applies an editing event and reports whether matching rows may have changed
// (so callers can return cursor focus to the first row). Clearing or pasting returns false.
func (b *Box) Do(in Input) bool {
	switch {
	case in.Rune != 0:
		return TypeRune(b.buf, in.Rune)
	case in.Paste != "":
		b.buf.InsertText(in.Paste)
		return false
	case in.Op == "clear":
		b.buf.Clear()
		return false
	case in.Op == "newline":
		return false
	case in.Op == OpModeChanged:
		return true
	}
	return b.buf.ApplyReadline(in.Op)
}

// Text returns the current search query.
func (b *Box) Text() string { return b.buf.String() }

// Caret returns the current rune offset of the editing caret.
func (b *Box) Caret() int { return b.buf.Cursor() }

// Clear empties the search buffer.
func (b *Box) Clear() { b.buf.Clear() }

// State returns the current text and caret snapshot for rendering.
func (b *Box) State() State {
	return State{Text: b.buf.String(), Caret: b.buf.Cursor()}
}

// Return restores kept text into the box with the caret at the end.
func (b *Box) Return(text string) {
	b.buf.Clear()
	b.buf.InsertText(text)
}

// SpanContains reports whether runeIndex falls within any span in spans.
func SpanContains(spans []Span, runeIndex int) bool {
	for _, sp := range spans {
		if runeIndex >= sp.Start && runeIndex < sp.End {
			return true
		}
	}
	return false
}

// MergeSpans sorts and merges overlapping or adjacent half-open rune spans.
func MergeSpans(spans []Span) []Span {
	if len(spans) == 0 {
		return nil
	}
	clean := make([]Span, 0, len(spans))
	for _, sp := range spans {
		if sp.End > sp.Start && sp.Start >= 0 {
			clean = append(clean, sp)
		}
	}
	if len(clean) == 0 {
		return nil
	}
	sort.Slice(clean, func(i, j int) bool {
		if clean[i].Start != clean[j].Start {
			return clean[i].Start < clean[j].Start
		}
		return clean[i].End < clean[j].End
	})
	merged := []Span{clean[0]}
	for _, sp := range clean[1:] {
		last := &merged[len(merged)-1]
		if sp.Start <= last.End {
			if sp.End > last.End {
				last.End = sp.End
			}
		} else {
			merged = append(merged, sp)
		}
	}
	return merged
}

// MatchSpans computes highlight spans for query inside text under mode
// ("exact", "substring", "regex", or "fuzzy"/default).
func MatchSpans(query, text, mode string) []Span {
	q := strings.TrimSpace(query)
	if q == "" || text == "" {
		return nil
	}
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "exact":
		if strings.EqualFold(q, text) {
			return []Span{{Start: 0, End: utf8.RuneCountInString(text)}}
		}
		return nil
	case "regex":
		re, err := regexp.Compile("(?i)" + q)
		if err != nil {
			return nil
		}
		return regexSpans(re, text)
	case "substring":
		return substringSpans(q, text)
	default:
		if spans := substringSpans(q, text); len(spans) > 0 {
			return spans
		}
		return fuzzySpans(q, text)
	}
}

// SimpleMatcher is a built-in domain-free Matcher supporting "fuzzy", "substring", "exact", and "regex".
type SimpleMatcher struct {
	mode     string
	query    string
	lower    string
	re       *regexp.Regexp
	regexErr bool
}

// Compile constructs a SimpleMatcher for mode ("fuzzy", "substring", "exact", "regex") and rawQuery.
func Compile(mode, rawQuery string) SimpleMatcher {
	norm := strings.ToLower(strings.TrimSpace(mode))
	if norm == "" {
		norm = "fuzzy"
	}
	q := strings.TrimSpace(rawQuery)
	m := SimpleMatcher{mode: norm, query: q, lower: strings.ToLower(q)}
	if norm == "regex" && q != "" {
		re, err := regexp.Compile("(?i)" + q)
		if err != nil {
			m.regexErr = true
		} else {
			m.re = re
		}
	}
	return m
}

func (m SimpleMatcher) IsEmpty() bool      { return m.query == "" }
func (m SimpleMatcher) Fuzzy() bool        { return m.mode == "fuzzy" || m.mode == "" }
func (m SimpleMatcher) Mode() string       { return m.mode }
func (m SimpleMatcher) Query() string      { return m.query }
func (m SimpleMatcher) RegexInvalid() bool { return m.regexErr }

// MatchText reports whether text matches m and returns a relevance score.
func (m SimpleMatcher) MatchText(text string) (int, bool) {
	if m.IsEmpty() {
		return 0, true
	}
	if m.regexErr {
		return 0, false
	}
	switch m.mode {
	case "exact":
		if strings.EqualFold(m.query, text) {
			return 100, true
		}
		return 0, false
	case "substring":
		if strings.Contains(strings.ToLower(text), m.lower) {
			return 50, true
		}
		return 0, false
	case "regex":
		if m.re != nil && m.re.MatchString(text) {
			return 50, true
		}
		return 0, false
	default:
		if strings.Contains(strings.ToLower(text), m.lower) {
			return 80, true
		}
		spans := fuzzySpans(m.query, text)
		if len(spans) == 0 {
			return 0, false
		}
		return 40, true
	}
}

// Spans computes highlight spans for m inside text.
func (m SimpleMatcher) Spans(text string) []Span {
	if m.IsEmpty() || m.regexErr || text == "" {
		return nil
	}
	if m.mode == "regex" {
		return regexSpans(m.re, text)
	}
	return MatchSpans(m.query, text, m.mode)
}

func lowerRunes(s string) []rune {
	out := []rune(s)
	for i, r := range out {
		out[i] = unicode.ToLower(r)
	}
	return out
}

func substringSpans(query, text string) []Span {
	needle := lowerRunes(query)
	hay := lowerRunes(text)
	if len(needle) == 0 || len(needle) > len(hay) {
		return nil
	}
	var spans []Span
	for i := 0; i <= len(hay)-len(needle); {
		match := true
		for j := range needle {
			if hay[i+j] != needle[j] {
				match = false
				break
			}
		}
		if match {
			spans = append(spans, Span{Start: i, End: i + len(needle)})
			i += len(needle)
		} else {
			i++
		}
	}
	return MergeSpans(spans)
}

func isWordStart(runes []rune, idx int) bool {
	if idx <= 0 {
		return true
	}
	prev := runes[idx-1]
	return unicode.IsSpace(prev) || prev == '-' || prev == '_' || prev == '/' || prev == '.' || prev == ':' || prev == '·'
}

func fuzzySpans(query, text string) []Span {
	needle := lowerRunes(query)
	hay := lowerRunes(text)
	if len(needle) == 0 || len(needle) > len(hay) {
		return nil
	}
	var bestPos []int
	bestScore := -1 << 30
	for start := 0; start <= len(hay)-len(needle); start++ {
		if hay[start] != needle[0] {
			continue
		}
		pos := make([]int, 0, len(needle))
		pos = append(pos, start)
		mi := 1
		for i := start + 1; i < len(hay) && mi < len(needle); i++ {
			if hay[i] == needle[mi] {
				pos = append(pos, i)
				mi++
			}
		}
		if mi == len(needle) {
			spanLen := pos[len(pos)-1] - pos[0] + 1
			boundaries := 0
			for _, p := range pos {
				if isWordStart(hay, p) {
					boundaries++
				}
			}
			score := boundaries*6 - spanLen
			if bestPos == nil || score > bestScore {
				bestPos = pos
				bestScore = score
			}
		}
	}
	if len(bestPos) == 0 {
		return nil
	}
	spans := make([]Span, 0, len(bestPos))
	for _, p := range bestPos {
		spans = append(spans, Span{Start: p, End: p + 1})
	}
	return MergeSpans(spans)
}

func regexSpans(re *regexp.Regexp, text string) []Span {
	if re == nil || text == "" {
		return nil
	}
	locs := re.FindAllStringIndex(text, -1)
	if len(locs) == 0 {
		return nil
	}
	spans := make([]Span, 0, len(locs))
	for _, loc := range locs {
		if loc[1] <= loc[0] {
			continue
		}
		rs := utf8.RuneCountInString(text[:loc[0]])
		reIdx := rs + utf8.RuneCountInString(text[loc[0]:loc[1]])
		spans = append(spans, Span{Start: rs, End: reIdx})
	}
	return MergeSpans(spans)
}

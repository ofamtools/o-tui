package codeform

import (
	"slices"
	"strings"
	"unicode"
)

// MatchTier ranks how a query matched a form's trigger/slug/alias name.
type MatchTier int

const (
	TierNone       MatchTier = iota
	TierAllLetters           // bag-of-letters containment (catches transposition typos like "ocnf" -> "config")
	TierFuzzy                // ordered subsequence match ("cfg" -> "config")
	TierPrefix               // leading prefix match ("c" / "con" -> "config")
	TierExact                // exact case-insensitive match ("config" -> "config")
)

// String returns a human-readable tier label.
func (t MatchTier) String() string {
	switch t {
	case TierExact:
		return "exact"
	case TierPrefix:
		return "prefix"
	case TierFuzzy:
		return "fuzzy"
	case TierAllLetters:
		return "all_letters"
	default:
		return "none"
	}
}

// MatchWeights configures the scoring weights and unambiguity margin for MatchForm.
// Zero values fall back to DefaultMatchWeights().
type MatchWeights struct {
	Exact      int
	Prefix     int
	Fuzzy      int
	AllLetters int
	MinMargin  int
}

// DefaultMatchWeights returns the default weighted matcher configuration.
func DefaultMatchWeights() MatchWeights {
	return MatchWeights{
		Exact:      1000,
		Prefix:     700,
		Fuzzy:      400,
		AllLetters: 150,
		MinMargin:  50,
	}
}

func normalizeMatchWeights(w MatchWeights) MatchWeights {
	def := DefaultMatchWeights()
	if w.Exact <= 0 {
		w.Exact = def.Exact
	}
	if w.Prefix <= 0 {
		w.Prefix = def.Prefix
	}
	if w.Fuzzy <= 0 {
		w.Fuzzy = def.Fuzzy
	}
	if w.AllLetters <= 0 {
		w.AllLetters = def.AllLetters
	}
	if w.MinMargin <= 0 {
		w.MinMargin = def.MinMargin
	}
	return w
}

// FormCandidate represents one coded form and its matchable names (slug, trigger tags, aliases).
type FormCandidate struct {
	ID    string
	Names []string
}

// MatchHit records the best match achieved by one FormCandidate.
type MatchHit struct {
	ID          string
	MatchedName string
	Tier        MatchTier
	Score       int
}

// MatchOutcome reports the result of matching a query before ':' against all forms.
// Winner is non-nil ONLY when one candidate unambiguously wins.
type MatchOutcome struct {
	Query      string
	Winner     *MatchHit
	Ambiguous  bool
	Candidates []MatchHit
}

// MatchForm resolves a form selector query (e.g. "c", "cfg", "ocnf" in "#ocnf:hna") against
// candidates using weighted tiers (exact > prefix > fuzzy > has-all-letters) and enforces
// an unambiguity gate so inline shorthand never silently guesses on ties.
func MatchForm(query string, candidates []FormCandidate, weights MatchWeights) MatchOutcome {
	q := strings.ToLower(strings.TrimSpace(query))
	out := MatchOutcome{Query: q}
	if q == "" || len(candidates) == 0 {
		return out
	}
	w := normalizeMatchWeights(weights)
	qRunes := []rune(q)

	var hits []MatchHit
	for _, cand := range candidates {
		if cand.ID == "" {
			continue
		}
		var best MatchHit
		for _, rawName := range cand.Names {
			name := strings.ToLower(strings.TrimSpace(rawName))
			if name == "" {
				continue
			}
			tier, score := scoreName(q, qRunes, name, w)
			if tier == TierNone {
				continue
			}
			if best.Tier == TierNone || score > best.Score || (score == best.Score && tier > best.Tier) {
				best = MatchHit{
					ID:          cand.ID,
					MatchedName: name,
					Tier:        tier,
					Score:       score,
				}
			}
		}
		if best.Tier != TierNone {
			hits = append(hits, best)
		}
	}

	if len(hits) == 0 {
		return out
	}

	slices.SortStableFunc(hits, func(a, b MatchHit) int {
		if a.Score != b.Score {
			return b.Score - a.Score
		}
		if a.Tier != b.Tier {
			return int(b.Tier) - int(a.Tier)
		}
		return strings.Compare(a.ID, b.ID)
	})

	out.Candidates = hits
	if len(hits) == 1 {
		winner := hits[0]
		out.Winner = &winner
		return out
	}

	top, runner := hits[0], hits[1]
	// Unambiguous if top sits in a strictly higher tier OR clears runner-up by MinMargin.
	if top.Tier > runner.Tier || (top.Score-runner.Score) >= w.MinMargin {
		winner := top
		out.Winner = &winner
		return out
	}

	out.Ambiguous = true
	return out
}

func scoreName(q string, qRunes []rune, name string, w MatchWeights) (MatchTier, int) {
	if q == name {
		return TierExact, w.Exact
	}
	nRunes := []rune(name)
	if len(qRunes) > len(nRunes) {
		return TierNone, 0
	}

	// Prefix match: favor tighter coverage (fewer extra trailing letters).
	if strings.HasPrefix(name, q) {
		coverageBonus := (len(qRunes) * 40) / max(1, len(nRunes))
		return TierPrefix, w.Prefix + coverageBonus
	}

	// Ordered fuzzy subsequence match: favor word-start hits and tight spans.
	if bonus, ok := fuzzySubsequenceBonus(qRunes, nRunes); ok {
		return TierFuzzy, w.Fuzzy + bonus
	}

	// Has-all-letters (bag-of-letters containment): catches order-based typos like "ocnf" -> "config".
	// Require at least 2 letters so a random 1-letter query doesn't match every name containing that letter
	// unless it's a prefix or exact match.
	if len(qRunes) >= 2 && hasAllLetters(qRunes, nRunes) {
		coverageBonus := (len(qRunes) * 30) / max(1, len(nRunes))
		return TierAllLetters, w.AllLetters + coverageBonus
	}

	return TierNone, 0
}

func fuzzySubsequenceBonus(needle, hay []rune) (int, bool) {
	if len(needle) == 0 || len(needle) > len(hay) {
		return 0, false
	}
	best := -1 << 30
	found := false
	for start := 0; start <= len(hay)-len(needle); start++ {
		if hay[start] != needle[0] {
			continue
		}
		first := start
		last := start
		boundaries := 0
		if isBoundary(hay, start) {
			boundaries++
		}
		mi := 1
		for i := start + 1; i < len(hay) && mi < len(needle); i++ {
			if hay[i] == needle[mi] {
				if isBoundary(hay, i) {
					boundaries++
				}
				last = i
				mi++
			}
		}
		if mi == len(needle) {
			span := last - first + 1
			tightness := max(0, 30-(span-len(needle))*3)
			score := boundaries*8 + tightness
			if !found || score > best {
				best = score
				found = true
			}
		}
	}
	return best, found
}

func isBoundary(runes []rune, idx int) bool {
	if idx <= 0 {
		return true
	}
	p := runes[idx-1]
	return unicode.IsSpace(p) || p == '-' || p == '_' || p == ':' || p == '/' || p == '.'
}

func hasAllLetters(needle, hay []rune) bool {
	counts := make(map[rune]int, len(hay))
	for _, r := range hay {
		counts[r]++
	}
	for _, r := range needle {
		if counts[r] <= 0 {
			return false
		}
		counts[r]--
	}
	return true
}

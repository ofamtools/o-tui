// Package keymap implements data-driven modal key resolution (major modes,
// stackable minor modes, multi-key chords, `when` guards, ContextChain priority)
// and keyspace gap/clash analysis (AnalyzeGaps).
package keymap

import (
	"maps"
	"slices"
	"sort"
	"strings"
	"sync"

	okey "ofam.dev/o-tui/key"
)

// Binding maps a key sequence in a major or minor mode (optionally guarded by a
// `when` expression over Facts) to an action ID and optional static arguments.
type Binding struct {
	ID       string         `json:"id,omitempty"`
	Key      string         `json:"key"`
	Mode     string         `json:"mode,omitempty"` // "normal", "insert", "minor.<name>", "global"
	Action   string         `json:"action"`
	Label    string         `json:"label,omitempty"`
	When     string         `json:"when,omitempty"`
	Priority int            `json:"priority,omitempty"`
	Args     map[string]any `json:"args,omitempty"`
}

// Override adjusts or disables a default binding by ID, or adds a custom user binding.
type Override struct {
	Binding
	Disabled bool `json:"disabled,omitempty"`
	Builtin  bool `json:"builtin,omitempty"`
}

// Facts holds read-only UI context evaluated by Binding `when` predicates.
type Facts struct {
	MajorMode  string            `json:"majorMode,omitempty"`
	MinorModes []string          `json:"minorModes,omitempty"`
	Page       string            `json:"page,omitempty"`
	Flags      map[string]bool   `json:"flags,omitempty"`
	Strings    map[string]string `json:"strings,omitempty"`
}

// Flag returns a boolean fact by name.
func (f Facts) Flag(name string) bool {
	if f.Flags == nil {
		return false
	}
	return f.Flags[name]
}

// String returns a string fact by name (handling "page" and "majorMode" directly).
func (f Facts) String(name string) string {
	switch name {
	case "page":
		return f.Page
	case "majorMode":
		return f.MajorMode
	}
	if f.Strings == nil {
		return ""
	}
	return f.Strings[name]
}

// EvalWhen evaluates a boolean expression of `||` / `&&` clauses against Facts.
// Supports `flag`, `!flag`, `key==val`, and `key!=val`. Empty expressions are true.
func EvalWhen(expr string, f Facts) bool {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return true
	}
	for _, branch := range strings.Split(expr, "||") {
		if evalAnd(branch, f) {
			return true
		}
	}
	return false
}

func evalAnd(branch string, f Facts) bool {
	for _, raw := range strings.Split(branch, "&&") {
		clause := strings.TrimSpace(raw)
		if clause == "" {
			continue
		}
		if k, v, ok := strings.Cut(clause, "!="); ok {
			if f.String(strings.TrimSpace(k)) == strings.Trim(strings.TrimSpace(v), `"'`) {
				return false
			}
			continue
		}
		if k, v, ok := strings.Cut(clause, "=="); ok {
			if f.String(strings.TrimSpace(k)) != strings.Trim(strings.TrimSpace(v), `"'`) {
				return false
			}
			continue
		}
		if after, neg := strings.CutPrefix(clause, "!"); neg {
			if f.Flag(strings.TrimSpace(after)) {
				return false
			}
			continue
		}
		if !f.Flag(clause) {
			return false
		}
	}
	return true
}

// MatchResult describes the result of feeding one terminal key into a Resolver.
type MatchResult struct {
	Matched   bool
	Pending   bool
	Cancelled bool
	Binding   Binding
	Sequence  string
}

// Resolver evaluates Vim major modes, stackable minor modes, and multi-key chords.
// Strictly encapsulated: zero exported fields.
type Resolver struct {
	mu       sync.RWMutex
	bindings []Binding
	custom   []bool
	pending  []string
}

// NewResolver constructs a Resolver from default bindings and optional overrides.
func NewResolver(defaults []Binding, overrides []Override) *Resolver {
	r := &Resolver{}
	r.Reload(defaults, overrides)
	return r
}

// Reload replaces the Resolver's binding table atomically.
func (r *Resolver) Reload(defaults []Binding, overrides []Override) {
	type entry struct {
		binding Binding
		custom  bool
	}
	var list []entry
	byID := map[string]int{}
	add := func(b Binding, custom bool) {
		b.Key = normalizeSeq(b.Key)
		if b.Mode == "" {
			b.Mode = "normal"
		}
		if b.Priority <= 0 {
			b.Priority = 10
			if strings.HasPrefix(b.Mode, "minor.") {
				b.Priority = 60
			}
		}
		if b.Args != nil {
			b.Args = maps.Clone(b.Args)
		}
		if b.ID != "" {
			if i, exists := byID[b.ID]; exists {
				list[i] = entry{binding: b, custom: custom}
				return
			}
			byID[b.ID] = len(list)
		}
		list = append(list, entry{binding: b, custom: custom})
	}
	for _, b := range defaults {
		add(b, false)
	}
	for _, ov := range overrides {
		i, exists := byID[ov.ID]
		if ov.Disabled {
			if exists {
				list[i].binding.Key = ""
			}
			continue
		}
		b := ov.Binding
		if strings.TrimSpace(b.Key) == "" || strings.TrimSpace(b.Action) == "" {
			if exists && strings.TrimSpace(b.Key) == "" {
				list[i].binding.Key = ""
			}
			continue
		}
		if b.Label == "" {
			b.Label = b.Action
		}
		isCustom := !ov.Builtin
		if b.Priority <= 0 {
			if isCustom {
				b.Priority = 100
			} else if exists {
				b.Priority = list[i].binding.Priority
			}
		}
		add(b, isCustom)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.bindings = make([]Binding, 0, len(list))
	r.custom = make([]bool, 0, len(list))
	for _, e := range list {
		if e.binding.Key == "" {
			continue
		}
		r.bindings = append(r.bindings, e.binding)
		r.custom = append(r.custom, e.custom)
	}
	r.pending = r.pending[:0]
}

// AllBindings returns a snapshot copy of all loaded bindings.
func (r *Resolver) AllBindings() []Binding {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Binding, len(r.bindings))
	copy(out, r.bindings)
	return out
}

// Pending returns the active multi-key chord prefix, or empty when idle.
func (r *Resolver) Pending() string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return strings.Join(r.pending, " ")
}

// ResetPending clears any in-progress multi-key chord prefix.
func (r *Resolver) ResetPending() {
	r.mu.Lock()
	r.pending = r.pending[:0]
	r.mu.Unlock()
}

// ActiveBindings returns all bindings eligible under f, ordered by ContextChain rank.
func (r *Resolver) ActiveBindings(f Facts) []Binding {
	r.mu.RLock()
	defer r.mu.RUnlock()
	type scored struct {
		b      Binding
		rank   int
		custom bool
	}
	var out []scored
	for i, b := range r.bindings {
		if !modeMatches(b.Mode, f) || !EvalWhen(b.When, f) {
			continue
		}
		out = append(out, scored{b: b, rank: contextChainRank(b, r.custom[i]), custom: r.custom[i]})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].rank != out[j].rank {
			return out[i].rank < out[j].rank
		}
		return out[i].b.Priority > out[j].b.Priority
	})
	res := make([]Binding, len(out))
	for i, s := range out {
		res[i] = s.b
	}
	return res
}

// Match feeds one terminal key into the chord state machine under f.
func (r *Resolver) Match(k okey.Key, f Facts) MatchResult {
	tok := normalizeToken(k.Name)
	if tok == "" {
		return MatchResult{}
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	if len(r.pending) > 0 && tok == "esc" {
		r.pending = r.pending[:0]
		return MatchResult{Cancelled: true}
	}

	seqTokens := append(slices.Clone(r.pending), tok)
	seq := strings.Join(seqTokens, " ")
	prefix := seq + " "

	var best *Binding
	bestRank := 999
	bestPrio := -1
	hasLonger := false

	for i, b := range r.bindings {
		if !modeMatches(b.Mode, f) || !EvalWhen(b.When, f) {
			continue
		}
		if b.Key == seq {
			rank := contextChainRank(b, r.custom[i])
			if best == nil || rank < bestRank || (rank == bestRank && b.Priority > bestPrio) {
				cp := b
				best = &cp
				bestRank = rank
				bestPrio = b.Priority
			}
		} else if strings.HasPrefix(b.Key, prefix) {
			hasLonger = true
		}
	}

	if best != nil && !hasLonger {
		r.pending = r.pending[:0]
		return MatchResult{Matched: true, Binding: *best, Sequence: seq}
	}
	if hasLonger {
		r.pending = seqTokens
		return MatchResult{Pending: true, Sequence: seq}
	}
	r.pending = r.pending[:0]
	return MatchResult{Sequence: seq}
}

func modeMatches(mode string, f Facts) bool {
	if mode == "" || mode == "global" {
		return true
	}
	major := f.MajorMode
	if major == "" {
		major = "normal"
	}
	if mode == major {
		return true
	}
	return slices.Contains(f.MinorModes, mode)
}

func normalizeSeq(seq string) string {
	fields := strings.Fields(seq)
	for i, tok := range fields {
		fields[i] = normalizeToken(tok)
	}
	return strings.Join(fields, " ")
}

func normalizeToken(tok string) string {
	tok = strings.TrimSpace(tok)
	if len(tok) == 1 {
		return tok
	}
	return strings.ToLower(tok)
}

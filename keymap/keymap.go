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

// FactSource is the read-only UI context read by EvalWhenSource and Resolver.
// Facts implements FactSource directly; applications with typed Facts structs
// can implement FactSource without allocating maps per keystroke.
type FactSource interface {
	FactMajorMode() string
	FactMinorModes() []string
	FactPage() string
	FactFlag(name string) bool
	FactString(name string) string
	FactHasProp(name string) bool
	FactIsZero() bool
}

// PropTypeFactSource is an optional extension of FactSource for evaluating
// `hasPropType:<type>` predicates without breaking existing FactSource implementations.
type PropTypeFactSource interface {
	FactHasPropType(propType string) bool
}

// Facts holds read-only UI context evaluated by Binding `when` predicates.
type Facts struct {
	MajorMode        string            `json:"majorMode,omitempty"`
	MinorModes       []string          `json:"minorModes,omitempty"`
	Page             string            `json:"page,omitempty"`
	FocusedProps     []string          `json:"focusedProps,omitempty"`
	FocusedPropTypes []string          `json:"focusedPropTypes,omitempty"`
	Flags            map[string]bool   `json:"flags,omitempty"`
	Strings          map[string]string `json:"strings,omitempty"`
}

// Flag returns a boolean fact by name.
func (f Facts) Flag(name string) bool {
	if f.Flags != nil {
		if v, ok := f.Flags[name]; ok {
			return v
		}
	}
	if f.Strings != nil {
		return f.Strings[name] != ""
	}
	return false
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

func (f Facts) FactMajorMode() string         { return f.MajorMode }
func (f Facts) FactMinorModes() []string      { return f.MinorModes }
func (f Facts) FactPage() string              { return f.Page }
func (f Facts) FactFlag(name string) bool     { return f.Flag(name) }
func (f Facts) FactString(name string) string { return f.String(name) }
func (f Facts) FactHasProp(name string) bool {
	return slices.Contains(f.FocusedProps, name) || (f.Flags != nil && f.Flags["hasProp:"+name])
}
func (f Facts) FactHasPropType(propType string) bool {
	return slices.Contains(f.FocusedPropTypes, propType) || (f.Flags != nil && f.Flags["hasPropType:"+propType])
}
func (f Facts) FactIsZero() bool {
	return f.MajorMode == "" && len(f.MinorModes) == 0 && f.Page == "" && len(f.FocusedProps) == 0 && len(f.FocusedPropTypes) == 0 && len(f.Flags) == 0 && len(f.Strings) == 0
}

type modeOverrideFacts struct {
	inner FactSource
	major string
}

func (m modeOverrideFacts) FactMajorMode() string         { return m.major }
func (m modeOverrideFacts) FactMinorModes() []string      { return m.inner.FactMinorModes() }
func (m modeOverrideFacts) FactPage() string              { return m.inner.FactPage() }
func (m modeOverrideFacts) FactFlag(name string) bool     { return m.inner.FactFlag(name) }
func (m modeOverrideFacts) FactString(name string) string { return m.inner.FactString(name) }
func (m modeOverrideFacts) FactHasProp(name string) bool  { return m.inner.FactHasProp(name) }
func (m modeOverrideFacts) FactHasPropType(propType string) bool {
	if pt, ok := m.inner.(PropTypeFactSource); ok {
		return pt.FactHasPropType(propType)
	}
	return false
}
func (m modeOverrideFacts) FactIsZero() bool { return false }

type whenOp uint8

const (
	whenFlag whenOp = iota
	whenEq
	whenNeq
	whenMinor
	whenHasProp
	whenHasPropType
)

type whenClause struct {
	op  whenOp
	neg bool
	key string
	val string
}

var emptyFactSource FactSource = Facts{}

func parseWhenClause(clause string) whenClause {
	if k, v, ok := strings.Cut(clause, "!="); ok {
		return whenClause{
			op:  whenNeq,
			key: strings.TrimSpace(k),
			val: strings.Trim(strings.TrimSpace(v), `"'`),
		}
	}
	if k, v, ok := strings.Cut(clause, "=="); ok {
		return whenClause{
			op:  whenEq,
			key: strings.TrimSpace(k),
			val: strings.Trim(strings.TrimSpace(v), `"'`),
		}
	}
	neg := false
	if after, isNeg := strings.CutPrefix(clause, "!"); isNeg {
		neg = true
		clause = strings.TrimSpace(after)
	}
	if minor, ok := strings.CutPrefix(clause, "minor:"); ok {
		return whenClause{op: whenMinor, neg: neg, key: minor}
	}
	if prop, ok := strings.CutPrefix(clause, "hasProp:"); ok {
		return whenClause{op: whenHasProp, neg: neg, key: prop}
	}
	if propType, ok := strings.CutPrefix(clause, "hasPropType:"); ok {
		return whenClause{op: whenHasPropType, neg: neg, key: propType}
	}
	return whenClause{op: whenFlag, neg: neg, key: clause}
}

func compileWhen(expr string) [][]whenClause {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return nil
	}
	var branches [][]whenClause
	for {
		branch, rest, hasOr := strings.Cut(expr, "||")
		var ands []whenClause
		for {
			raw, andRest, hasAnd := strings.Cut(branch, "&&")
			if clause := strings.TrimSpace(raw); clause != "" {
				ands = append(ands, parseWhenClause(clause))
			}
			if !hasAnd {
				break
			}
			branch = andRest
		}
		branches = append(branches, ands)
		if !hasOr {
			break
		}
		expr = rest
	}
	return branches
}

func evalClause(c whenClause, f FactSource) bool {
	switch c.op {
	case whenNeq:
		return f.FactString(c.key) != c.val
	case whenEq:
		return f.FactString(c.key) == c.val
	case whenMinor:
		v := slices.Contains(f.FactMinorModes(), c.key)
		if c.neg {
			return !v
		}
		return v
	case whenHasProp:
		v := f.FactHasProp(c.key)
		if c.neg {
			return !v
		}
		return v
	case whenHasPropType:
		v := false
		if pt, ok := f.(PropTypeFactSource); ok {
			v = pt.FactHasPropType(c.key)
		}
		if c.neg {
			return !v
		}
		return v
	default:
		v := f.FactFlag(c.key)
		if c.neg {
			return !v
		}
		return v
	}
}

func evalCompiledWhen(branches [][]whenClause, f FactSource) bool {
	if len(branches) == 0 {
		return true
	}
	if f == nil {
		f = emptyFactSource
	}
	for _, ands := range branches {
		ok := true
		for _, c := range ands {
			if !evalClause(c, f) {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}

func evalClauseFacts(c whenClause, f *Facts) bool {
	switch c.op {
	case whenNeq:
		return f.String(c.key) != c.val
	case whenEq:
		return f.String(c.key) == c.val
	case whenMinor:
		v := slices.Contains(f.MinorModes, c.key)
		if c.neg {
			return !v
		}
		return v
	case whenHasProp:
		v := f.FactHasProp(c.key)
		if c.neg {
			return !v
		}
		return v
	case whenHasPropType:
		v := f.FactHasPropType(c.key)
		if c.neg {
			return !v
		}
		return v
	default:
		v := f.Flag(c.key)
		if c.neg {
			return !v
		}
		return v
	}
}

// EvalWhen evaluates a boolean expression of `||` / `&&` clauses against Facts.
// Supports `flag`, `!flag`, `key==val`, `key!=val`, `minor:<name>`, `hasProp:<name>`, and `hasPropType:<type>`.
func EvalWhen(expr string, f Facts) bool {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return true
	}
	for {
		branch, rest, hasOr := strings.Cut(expr, "||")
		if evalAndFacts(branch, &f) {
			return true
		}
		if !hasOr {
			return false
		}
		expr = rest
	}
}

func evalAndFacts(branch string, f *Facts) bool {
	for {
		raw, rest, hasAnd := strings.Cut(branch, "&&")
		if clause := strings.TrimSpace(raw); clause != "" {
			if !evalClauseFacts(parseWhenClause(clause), f) {
				return false
			}
		}
		if !hasAnd {
			return true
		}
		branch = rest
	}
}

// EvalWhenSource evaluates a `when` guard expression against any FactSource.
func EvalWhenSource(expr string, f FactSource) bool {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return true
	}
	if f == nil {
		f = emptyFactSource
	}
	for {
		branch, rest, hasOr := strings.Cut(expr, "||")
		if evalAnd(branch, f) {
			return true
		}
		if !hasOr {
			return false
		}
		expr = rest
	}
}

func evalAnd(branch string, f FactSource) bool {
	for {
		raw, rest, hasAnd := strings.Cut(branch, "&&")
		if clause := strings.TrimSpace(raw); clause != "" {
			if !evalClause(parseWhenClause(clause), f) {
				return false
			}
		}
		if !hasAnd {
			return true
		}
		branch = rest
	}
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
	whens    [][][]whenClause
	custom   []bool
	pending  []string
	keyCache map[string]string
}

// NewResolver constructs a Resolver from default bindings and optional overrides.
func NewResolver(defaults []Binding, overrides []Override) *Resolver {
	r := &Resolver{}
	r.Reload(defaults, overrides)
	return r
}

// Reload replaces the Resolver's binding table atomically while preserving any
// in-progress multi-key chord prefix across background refreshes.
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
			if IsPageMinorMode(b.Mode) {
				b.Priority = 50
			} else if strings.HasPrefix(b.Mode, "minor.") {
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
	list = slices.DeleteFunc(list, func(e entry) bool { return e.binding.Key == "" })

	sort.SliceStable(list, func(i, j int) bool {
		ri, rj := contextChainRank(list[i].binding, list[i].custom), contextChainRank(list[j].binding, list[j].custom)
		if ri != rj {
			return ri < rj
		}
		if list[i].binding.Priority != list[j].binding.Priority {
			return list[i].binding.Priority > list[j].binding.Priority
		}
		if list[i].binding.Key != list[j].binding.Key {
			return list[i].binding.Key < list[j].binding.Key
		}
		return list[i].binding.ID < list[j].binding.ID
	})

	bindings := make([]Binding, len(list))
	whens := make([][][]whenClause, len(list))
	custom := make([]bool, len(list))
	for i, e := range list {
		bindings[i] = e.binding
		whens[i] = compileWhen(e.binding.When)
		custom[i] = e.custom
	}

	r.mu.Lock()
	r.bindings = bindings
	r.whens = whens
	r.custom = custom
	r.keyCache = nil
	r.mu.Unlock()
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
	r.pending = nil
	r.mu.Unlock()
}

// Reset clears any in-progress multi-key chord prefix.
func (r *Resolver) Reset() { r.ResetPending() }

// ActiveBindings returns every winning binding eligible under f, ordered by ContextChain rank.
func (r *Resolver) ActiveBindings(f Facts) []Binding {
	return r.ActiveBindingsSource(f)
}

// ActiveBindingsSource returns every winning binding eligible under f, ordered by ContextChain rank.
func (r *Resolver) ActiveBindingsSource(f FactSource) []Binding {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.activeLocked(f)
}

// PendingBindings returns the deduplicated, precedence-sorted list of active
// multi-key bindings continuing prefix (or r.Pending() when prefix is empty).
func (r *Resolver) PendingBindings(prefix string, f Facts) []Binding {
	return r.PendingBindingsSource(prefix, f)
}

// PendingBindingsSource returns the deduplicated, precedence-sorted list of active
// multi-key bindings continuing prefix (or r.Pending() when prefix is empty).
// Returns nil when both prefix and r.Pending() are empty.
func (r *Resolver) PendingBindingsSource(prefix string, f FactSource) []Binding {
	prefix = normalizeSeq(prefix)
	r.mu.RLock()
	defer r.mu.RUnlock()
	if prefix == "" {
		prefix = strings.Join(r.pending, " ")
		if prefix == "" {
			return nil
		}
	}
	wantPrefix := prefix + " "
	active := r.activeLocked(f)
	var out []Binding
	for _, b := range active {
		if strings.HasPrefix(b.Key, wantPrefix) {
			out = append(out, b)
		}
	}
	return out
}

func (r *Resolver) activeLocked(f FactSource) []Binding {
	if f == nil {
		f = Facts{}
	}
	type matched struct {
		binding Binding
		custom  bool
		idx     int
	}
	var hits []matched
	for i, b := range r.bindings {
		if !modeMatchesWithCustom(b.Mode, r.custom[i], f) || !evalCompiledWhen(r.whens[i], f) {
			continue
		}
		hits = append(hits, matched{binding: b, custom: r.custom[i], idx: i})
	}
	minorModes := f.FactMinorModes()
	if len(minorModes) > 1 {
		minorRank := make(map[string]int, len(minorModes))
		for i, m := range minorModes {
			if _, exists := minorRank[m]; !exists {
				minorRank[m] = i
			}
		}
		sort.SliceStable(hits, func(i, j int) bool {
			hi, hj := hits[i], hits[j]
			ri, rj := contextChainRank(hi.binding, hi.custom), contextChainRank(hj.binding, hj.custom)
			if ri != rj {
				return ri < rj
			}
			if ri == 2 && !hi.custom && !hj.custom {
				mi, oki := minorRank[hi.binding.Mode]
				mj, okj := minorRank[hj.binding.Mode]
				if oki && okj && mi != mj {
					return mi < mj
				}
			}
			return hi.idx < hj.idx
		})
	}
	seenKey := make(map[string]struct{}, len(hits))
	out := make([]Binding, 0, len(hits))
	for _, h := range hits {
		if _, dup := seenKey[h.binding.Key]; dup {
			continue
		}
		seenKey[h.binding.Key] = struct{}{}
		out = append(out, h.binding)
	}
	return out
}

// Match feeds one terminal key into the chord state machine under f.
func (r *Resolver) Match(k okey.Key, f Facts) MatchResult {
	return r.FeedSource(normalizeToken(k.Name), f)
}

// Feed feeds a canonical key name into the chord state machine under f.
func (r *Resolver) Feed(keyName string, f Facts) MatchResult {
	return r.FeedSource(keyName, f)
}

// FeedSource feeds a canonical key name into the chord state machine against any FactSource.
func (r *Resolver) FeedSource(keyName string, f FactSource) MatchResult {
	tok := normalizeToken(keyName)
	if tok == "" {
		return MatchResult{}
	}
	if f == nil {
		f = Facts{}
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	if len(r.pending) > 0 && tok == "esc" {
		r.pending = nil
		return MatchResult{}
	}

	seqTokens := append(slices.Clone(r.pending), tok)
	seq := strings.Join(seqTokens, " ")
	prefix := seq + " "

	active := r.activeLocked(f)
	var exact *Binding
	hasPrefix := false
	for i := range active {
		b := active[i]
		if b.Key == seq {
			if exact == nil {
				cp := b
				exact = &cp
			}
		} else if strings.HasPrefix(b.Key, prefix) {
			hasPrefix = true
		}
	}

	if exact != nil && !hasPrefix {
		r.pending = nil
		return MatchResult{Matched: true, Binding: *exact, Sequence: seq}
	}
	if hasPrefix {
		r.pending = seqTokens
		return MatchResult{Pending: true, Sequence: seq}
	}
	if exact != nil {
		r.pending = nil
		return MatchResult{Matched: true, Binding: *exact, Sequence: seq}
	}
	if len(r.pending) > 0 {
		r.pending = nil
		return MatchResult{Cancelled: true, Sequence: seq}
	}
	return MatchResult{}
}

// HasCustomMatch reports whether keyName (alone or extending a pending chord) matches
// an active user-defined (non-builtin) binding for f.
func (r *Resolver) HasCustomMatch(keyName string, f Facts) bool {
	return r.HasCustomMatchSource(keyName, f)
}

// HasCustomMatchSource reports whether keyName matches an active non-builtin binding for f.
func (r *Resolver) HasCustomMatchSource(keyName string, f FactSource) bool {
	tok := normalizeToken(keyName)
	if tok == "" {
		return false
	}
	if f == nil {
		f = Facts{}
	}
	r.mu.RLock()
	defer r.mu.RUnlock()

	seqTokens := append(slices.Clone(r.pending), tok)
	seq := strings.Join(seqTokens, " ")
	prefix := seq + " "
	seenKey := map[string]struct{}{}
	for i, b := range r.bindings {
		if !modeMatchesWithCustom(b.Mode, r.custom[i], f) || !evalCompiledWhen(r.whens[i], f) {
			continue
		}
		if _, dup := seenKey[b.Key]; dup {
			continue
		}
		seenKey[b.Key] = struct{}{}
		if !r.custom[i] {
			continue
		}
		if b.Key == seq || strings.HasPrefix(b.Key, prefix) {
			return true
		}
	}
	return false
}

func modeMatches(mode string, f FactSource) bool {
	return modeMatchesWithCustom(mode, false, f)
}

func modeMatchesWithCustom(mode string, custom bool, f FactSource) bool {
	if mode == "" || mode == "global" {
		return true
	}
	major := f.FactMajorMode()
	if mode == major {
		return true
	}
	if pageID, ok := strings.CutPrefix(mode, "minor.page."); ok {
		if major != "normal" || f.FactFlag("overlayOpen") {
			return false
		}
		if slices.Contains(f.FactMinorModes(), mode) {
			return true
		}
		if IsSubPageMinorMode(mode) {
			return false
		}
		return !custom && f.FactPage() == pageID && f.FactString("pageModeOff") != mode
	}
	if strings.HasPrefix(mode, "minor.") {
		return (major == "normal" || major == "terminal" || (major == "picker" && f.FactString("overlayKind") == "tasks")) && slices.Contains(f.FactMinorModes(), mode)
	}
	return false
}

func normalizeSeq(seq string) string {
	fields := strings.Fields(strings.TrimSpace(seq))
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

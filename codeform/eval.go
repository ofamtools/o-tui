package codeform

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Token represents one prefix-free decoded unit from the user's code input.
type Token struct {
	Raw           string
	Start         int // rune start offset in Input
	End           int // rune end offset in Input (exclusive)
	Option        *Option
	Unknown       bool
	PendingPrefix bool
	Superseded    bool
	Conflict      bool
}

// FacetValue is the resolved value for a facet after token evaluation, inference, and defaults.
type FacetValue struct {
	Facet     string
	Value     string
	Values    []string // populated when Facet.Multi is true (and single-element slice otherwise)
	Label     string
	Code      string
	Explicit  bool
	Inferred  bool
	Defaulted bool
}

// OptionState describes the live visual/interactive state of one Option under the current Result.
type OptionState struct {
	Option               Option
	Active               bool
	Explicit             bool
	Inferred             bool
	Compatible           bool
	DimReason            string
	MatchesPendingPrefix bool
}

// Result is the complete, deterministic evaluation of an input string against a Compiled form.
type Result struct {
	Input         string
	Tokens        []Token
	PendingPrefix rune
	Values        map[string]FacetValue
	OrderedValues []FacetValue
	Options       []OptionState
	Unknowns      []Token
	Conflicts     []Token
	Valid         bool
}

// Eval decodes input left-to-right using prefix-free rules, resolves options (order-independently
// in ModeAbsolute or stage-by-stage in ModeStaged), propagates constraints and optional parent
// auto-inference, and computes live compatibility for every option.
func (c Compiled) Eval(input string) Result {
	res := Result{
		Input:  input,
		Values: make(map[string]FacetValue, len(c.facets)),
		Valid:  true,
	}

	rawTokens := c.tokenize(input)
	if len(rawTokens) > 0 && rawTokens[len(rawTokens)-1].PendingPrefix {
		r, _ := utf8.DecodeRuneInString(rawTokens[len(rawTokens)-1].Raw)
		res.PendingPrefix = r
	}

	// Resolve tokens against compiled options.
	explicitByFacet := make(map[string]int)          // facet -> token index of active explicit token
	explicitMulti := make(map[string]map[string]int) // facet -> value -> token index
	conflictByFacet := make(map[string]bool)
	stageIdx := 0

	for i := range rawTokens {
		tok := &rawTokens[i]
		if tok.PendingPrefix {
			continue
		}

		var (
			optIdx int
			ok     bool
		)
		if c.spec.Composition == ModeStaged {
			if stageIdx < len(c.facets) {
				fid := c.facets[stageIdx].ID
				optIdx, ok = c.byFacetCode[fid][tok.Raw]
				if ok {
					stageIdx++
				}
			}
		} else {
			optIdx, ok = c.byCode[tok.Raw]
		}
		if !ok {
			tok.Unknown = true
			res.Unknowns = append(res.Unknowns, *tok)
			res.Valid = false
			continue
		}

		opt := c.options[optIdx]
		optCopy := opt
		tok.Option = &optCopy
		facet := c.facetByID[opt.Facet]

		if facet.Multi {
			if explicitMulti[opt.Facet] == nil {
				explicitMulti[opt.Facet] = make(map[string]int)
			}
			if prevIdx, exists := explicitMulti[opt.Facet][opt.Value]; exists {
				if c.spec.Conflict == ConflictToggle {
					rawTokens[prevIdx].Superseded = true
					tok.Superseded = true
					delete(explicitMulti[opt.Facet], opt.Value)
				} else {
					rawTokens[prevIdx].Superseded = true
					explicitMulti[opt.Facet][opt.Value] = i
				}
			} else {
				explicitMulti[opt.Facet][opt.Value] = i
			}
			continue
		}

		// Single-choice facet conflict handling.
		if prevIdx, exists := explicitByFacet[opt.Facet]; exists {
			prevTok := &rawTokens[prevIdx]
			switch c.spec.Conflict {
			case ConflictError:
				if prevTok.Option != nil && prevTok.Option.Value != opt.Value {
					prevTok.Conflict = true
					tok.Conflict = true
					conflictByFacet[opt.Facet] = true
					res.Valid = false
				} else {
					prevTok.Superseded = true
					explicitByFacet[opt.Facet] = i
				}
			case ConflictToggle:
				if prevTok.Option != nil && prevTok.Option.Value == opt.Value {
					prevTok.Superseded = true
					tok.Superseded = true
					delete(explicitByFacet, opt.Facet)
				} else {
					prevTok.Superseded = true
					explicitByFacet[opt.Facet] = i
				}
			default: // ConflictReplace (last-wins)
				prevTok.Superseded = true
				explicitByFacet[opt.Facet] = i
			}
		} else {
			explicitByFacet[opt.Facet] = i
		}
	}

	res.Tokens = rawTokens
	for _, tok := range rawTokens {
		if tok.Conflict {
			res.Conflicts = append(res.Conflicts, tok)
		}
	}

	// Build explicit Values map.
	for _, f := range c.facets {
		if f.Multi {
			m := explicitMulti[f.ID]
			if len(m) == 0 {
				continue
			}
			var vals, labels, codes []string
			for _, opt := range c.options {
				if opt.Facet != f.ID {
					continue
				}
				if _, on := m[opt.Value]; on {
					vals = append(vals, opt.Value)
					labels = append(labels, opt.Label)
					codes = append(codes, opt.Code)
				}
			}
			res.Values[f.ID] = FacetValue{
				Facet:    f.ID,
				Value:    strings.Join(vals, ","),
				Values:   vals,
				Label:    strings.Join(labels, ", "),
				Code:     strings.Join(codes, ""),
				Explicit: true,
			}
			continue
		}
		if conflictByFacet[f.ID] {
			continue
		}
		if idx, exists := explicitByFacet[f.ID]; exists && rawTokens[idx].Option != nil {
			opt := rawTokens[idx].Option
			res.Values[f.ID] = FacetValue{
				Facet:    f.ID,
				Value:    opt.Value,
				Values:   []string{opt.Value},
				Label:    opt.Label,
				Code:     opt.Code,
				Explicit: true,
			}
		}
	}

	// Fixed-point auto-inference propagation (when AutoInfer is enabled).
	if c.spec.AutoInfer {
		c.propagateAutoInfer(res.Values)
	}

	// Compute live option compatibility against active (explicit + inferred) facets.
	res.Options = make([]OptionState, len(c.options))
	for i, opt := range c.options {
		st := OptionState{
			Option:     opt,
			Compatible: true,
		}
		if fv, has := res.Values[opt.Facet]; has {
			if slices.Contains(fv.Values, opt.Value) {
				st.Active = true
				st.Explicit = fv.Explicit
				st.Inferred = fv.Inferred
			}
		}
		if res.PendingPrefix != 0 {
			r, n := utf8.DecodeRuneInString(opt.Code)
			if r == res.PendingPrefix && n < len(opt.Code) {
				st.MatchesPendingPrefix = true
			}
		}
		if reason := c.incompatibilityReason(opt, res.Values); reason != "" {
			st.Compatible = false
			st.DimReason = reason
		}
		res.Options[i] = st
	}

	// Apply defaults for any still-unset facets (after compatibility calculation so defaults
	// never artificially dim unselected facets unless explicit/inferred).
	for _, f := range c.facets {
		if _, has := res.Values[f.ID]; has || f.Default == "" {
			continue
		}
		fv := FacetValue{
			Facet:     f.ID,
			Value:     f.Default,
			Values:    []string{f.Default},
			Label:     f.Default,
			Defaulted: true,
		}
		if idx, ok := c.byFacetValue[f.ID][f.Default]; ok {
			fv.Label = c.options[idx].Label
			fv.Code = c.options[idx].Code
		}
		res.Values[f.ID] = fv
	}

	// Populate OrderedValues in facet order.
	for _, f := range c.facets {
		if fv, has := res.Values[f.ID]; has {
			res.OrderedValues = append(res.OrderedValues, fv)
		}
	}

	return res
}

func (c Compiled) tokenize(input string) []Token {
	runes := []rune(input)
	var out []Token
	for i := 0; i < len(runes); {
		r := runes[i]
		if unicode.IsSpace(r) {
			i++
			continue
		}
		if c.prefixSet[r] {
			if i+1 < len(runes) && !unicode.IsSpace(runes[i+1]) {
				out = append(out, Token{
					Raw:   string(runes[i : i+2]),
					Start: i,
					End:   i + 2,
				})
				i += 2
			} else {
				out = append(out, Token{
					Raw:           string(r),
					Start:         i,
					End:           i + 1,
					PendingPrefix: true,
				})
				i++
			}
			continue
		}
		out = append(out, Token{
			Raw:   string(r),
			Start: i,
			End:   i + 1,
		})
		i++
	}
	return out
}

func (c Compiled) propagateAutoInfer(values map[string]FacetValue) {
	const maxRounds = 8
	for range maxRounds {
		changed := false
		// Snapshot active option indices.
		var active []Option
		for _, f := range c.facets {
			fv, has := values[f.ID]
			if !has || fv.Defaulted {
				continue
			}
			for _, val := range fv.Values {
				if idx, ok := c.byFacetValue[f.ID][val]; ok {
					active = append(active, c.options[idx])
				}
			}
		}

		// Candidate inferences: targetFacet -> set of suggested values.
		// Only infer when all active options agree on a single unambiguous value for targetFacet.
		proposed := make(map[string]map[string]bool)
		propose := func(facet, val string) {
			if _, already := values[facet]; already {
				return
			}
			if proposed[facet] == nil {
				proposed[facet] = make(map[string]bool)
			}
			proposed[facet][val] = true
		}

		for _, opt := range active {
			for tgtFacet, tgtVal := range opt.Implies {
				propose(tgtFacet, tgtVal)
			}
			for reqFacet, allowed := range opt.Requires {
				if len(allowed) == 1 {
					propose(reqFacet, allowed[0])
				}
			}
		}

		for tgtFacet, vals := range proposed {
			if len(vals) != 1 {
				continue
			}
			var sole string
			for v := range vals {
				sole = v
			}
			fv := FacetValue{
				Facet:    tgtFacet,
				Value:    sole,
				Values:   []string{sole},
				Label:    sole,
				Inferred: true,
			}
			if idx, ok := c.byFacetValue[tgtFacet][sole]; ok {
				fv.Label = c.options[idx].Label
				fv.Code = c.options[idx].Code
			}
			values[tgtFacet] = fv
			changed = true
		}
		if !changed {
			break
		}
	}
}

func (c Compiled) incompatibilityReason(opt Option, values map[string]FacetValue) string {
	// 1. Check opt.Requires against active values on OTHER facets.
	for reqFacet, allowed := range opt.Requires {
		if reqFacet == opt.Facet || len(allowed) == 0 {
			continue
		}
		fv, has := values[reqFacet]
		if !has || fv.Defaulted {
			continue
		}
		if !anyOverlap(fv.Values, allowed) {
			return strings.Join(allowed, "/")
		}
	}
	// 2. Check opt.Excludes against active values on OTHER facets.
	for exFacet, blocked := range opt.Excludes {
		if exFacet == opt.Facet || len(blocked) == 0 {
			continue
		}
		fv, has := values[exFacet]
		if !has || fv.Defaulted {
			continue
		}
		if anyOverlap(fv.Values, blocked) {
			return "not " + fv.Label
		}
	}
	// 3. Reverse check: does any active option on another facet require/exclude opt's facet?
	for fid, fv := range values {
		if fid == opt.Facet || fv.Defaulted {
			continue
		}
		for _, activeVal := range fv.Values {
			idx, ok := c.byFacetValue[fid][activeVal]
			if !ok {
				continue
			}
			activeOpt := c.options[idx]
			if allowed := activeOpt.Requires[opt.Facet]; len(allowed) > 0 && !slices.Contains(allowed, opt.Value) {
				return activeOpt.Label
			}
			if blocked := activeOpt.Excludes[opt.Facet]; len(blocked) > 0 && slices.Contains(blocked, opt.Value) {
				return "not " + activeOpt.Label
			}
		}
	}
	return ""
}

func anyOverlap(a, b []string) bool {
	for _, x := range a {
		if slices.Contains(b, x) {
			return true
		}
	}
	return false
}

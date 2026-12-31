// Package codeform implements configurable, prefix-free, order-independent coded forms,
// weighted unambiguous form-name matching, and a reusable multi-column keycap card-grid widget.
//
// In a coded form each finite option maps to a 1-rune code drawn from a configurable alphabet
// (default 52 ASCII letters a-zA-Z). When a form needs more than len(Alphabet) options, it
// sacrifices k letters as prefix leaders (like UTF-8 lead bytes or Vim's g/z/<leader>),
// expanding total unambiguous capacity by +(len(Alphabet)-1) options per sacrificed letter
// (52 -> 103 -> 154 -> ...).
package codeform

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// DefaultAlphabet is the 52-letter base code alphabet (a-z, A-Z).
const DefaultAlphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

// CompositionMode controls whether codes are evaluated order-independently (absolute)
// or sequentially by facet stage.
type CompositionMode string

const (
	// ModeAbsolute evaluates tokens independently of order (hna == nha == ahn).
	ModeAbsolute CompositionMode = "absolute"
	// ModeStaged evaluates tokens sequentially along facet order, allowing overlapping codes across stages.
	ModeStaged CompositionMode = "staged"
)

// ConflictMode controls what happens when two codes target the same single-choice facet.
type ConflictMode string

const (
	// ConflictReplace keeps the most recently typed code for the facet (hl -> l).
	ConflictReplace ConflictMode = "replace"
	// ConflictToggle clears an active code if typed again, and replaces if another code in the facet is typed.
	ConflictToggle ConflictMode = "toggle"
	// ConflictError marks both tokens as conflicting and invalidates the result until one is removed.
	ConflictError ConflictMode = "error"
)

// Facet groups mutually related options rendered inside one bordered card.
type Facet struct {
	ID      string
	Label   string
	Tone    string
	Multi   bool
	Default string
	Order   int
}

// Option describes one finite selectable choice inside a coded form.
type Option struct {
	Code     string
	Facet    string
	Value    string
	Label    string
	Tone     string
	Requires map[string][]string
	Excludes map[string][]string
	Implies  map[string]string
}

// Spec is the pure data definition of a coded form.
type Spec struct {
	ID          string
	Title       string
	Triggers    []string
	Alphabet    string
	Prefixes    []rune
	Composition CompositionMode
	Conflict    ConflictMode
	AutoInfer   bool
	Facets      []Facet
	Options     []Option
}

// Compiled is the normalized, validated, prefix-free runtime representation of a Spec.
type Compiled struct {
	spec          Spec
	alphabet      []rune
	alphabetSet   map[rune]bool
	prefixes      []rune
	prefixSet     map[rune]bool
	facets        []Facet
	facetByID     map[string]Facet
	options       []Option
	byCode        map[string]int            // ModeAbsolute lookup: code -> index in options
	byFacetCode   map[string]map[string]int // ModeStaged lookup: facet -> code -> index in options
	byFacetValue  map[string]map[string]int // facet -> value -> index in options
	validationErr []string
}

// CapacityFor computes the total number of unambiguous 1-key and 2-key codes for an alphabet
// of size baseLen with prefixCount sacrificed prefix leaders:
// (baseLen - prefixCount) + prefixCount*baseLen = baseLen + prefixCount*(baseLen - 1).
func CapacityFor(baseLen, prefixCount int) int {
	if baseLen <= 0 {
		return 0
	}
	if prefixCount < 0 {
		prefixCount = 0
	}
	if prefixCount > baseLen {
		prefixCount = baseLen
	}
	return (baseLen - prefixCount) + prefixCount*baseLen
}

// RequiredPrefixes returns the minimum number of sacrificed prefix leaders needed to fit
// optionCount options inside an alphabet of size baseLen.
func RequiredPrefixes(baseLen, optionCount int) int {
	if baseLen <= 1 || optionCount <= baseLen {
		return 0
	}
	gain := baseLen - 1
	extra := optionCount - baseLen
	k := (extra + gain - 1) / gain
	if k > baseLen {
		return baseLen
	}
	return k
}

// Compile normalizes a Spec, validates prefix-free invariants, auto-sacrifices prefix leaders
// when options exceed alphabet size, and auto-assigns mnemonic codes for any uncoded options.
func Compile(spec Spec) Compiled {
	c := Compiled{
		spec:         cloneSpec(spec),
		alphabetSet:  make(map[rune]bool),
		prefixSet:    make(map[rune]bool),
		facetByID:    make(map[string]Facet),
		byCode:       make(map[string]int),
		byFacetCode:  make(map[string]map[string]int),
		byFacetValue: make(map[string]map[string]int),
	}

	if c.spec.Composition == "" {
		c.spec.Composition = ModeAbsolute
	}
	if c.spec.Conflict == "" {
		c.spec.Conflict = ConflictReplace
	}

	rawAlpha := c.spec.Alphabet
	if strings.TrimSpace(rawAlpha) == "" {
		rawAlpha = DefaultAlphabet
	}
	for _, r := range rawAlpha {
		if unicode.IsSpace(r) || c.alphabetSet[r] {
			continue
		}
		c.alphabet = append(c.alphabet, r)
		c.alphabetSet[r] = true
	}
	if len(c.alphabet) == 0 {
		for _, r := range DefaultAlphabet {
			c.alphabet = append(c.alphabet, r)
			c.alphabetSet[r] = true
		}
	}
	c.spec.Alphabet = string(c.alphabet)

	// Normalize facets: start with declared facets, then auto-add any facet referenced by options.
	for i, f := range c.spec.Facets {
		if f.ID == "" {
			continue
		}
		if f.Label == "" {
			f.Label = f.ID
		}
		if f.Order == 0 {
			f.Order = i + 1
		}
		if _, exists := c.facetByID[f.ID]; !exists {
			c.facets = append(c.facets, f)
			c.facetByID[f.ID] = f
		}
	}
	for _, opt := range c.spec.Options {
		if opt.Facet == "" {
			continue
		}
		if _, exists := c.facetByID[opt.Facet]; !exists {
			f := Facet{
				ID:    opt.Facet,
				Label: opt.Facet,
				Order: len(c.facets) + 1,
			}
			c.facets = append(c.facets, f)
			c.facetByID[f.ID] = f
		}
	}
	slices.SortStableFunc(c.facets, func(a, b Facet) int {
		if a.Order != b.Order {
			return a.Order - b.Order
		}
		return strings.Compare(a.ID, b.ID)
	})
	c.spec.Facets = slices.Clone(c.facets)

	// Register explicit prefix leaders and any leader implied by 2-rune pinned codes.
	addPrefix := func(r rune) {
		if r == 0 || c.prefixSet[r] {
			return
		}
		c.prefixSet[r] = true
		c.prefixes = append(c.prefixes, r)
	}
	for _, r := range c.spec.Prefixes {
		addPrefix(r)
	}
	pinnedSingle := make(map[rune]bool)
	for _, opt := range c.spec.Options {
		runes := []rune(strings.TrimSpace(opt.Code))
		switch len(runes) {
		case 1:
			pinnedSingle[runes[0]] = true
		case 2:
			addPrefix(runes[0])
		}
	}

	// Auto-sacrifice additional prefix leaders if ModeAbsolute has more options than current capacity.
	if c.spec.Composition == ModeAbsolute {
		need := RequiredPrefixes(len(c.alphabet), len(c.spec.Options))
		if len(c.prefixes) < need {
			// Prefer sacrificing letters near the end of the alphabet that aren't pinned 1-char codes.
			for i := len(c.alphabet) - 1; i >= 0 && len(c.prefixes) < need; i-- {
				r := c.alphabet[i]
				if !c.prefixSet[r] && !pinnedSingle[r] {
					addPrefix(r)
				}
			}
			for i := len(c.alphabet) - 1; i >= 0 && len(c.prefixes) < need; i-- {
				r := c.alphabet[i]
				if !c.prefixSet[r] {
					addPrefix(r)
				}
			}
		}
	}
	c.spec.Prefixes = slices.Clone(c.prefixes)

	// Prepare options and validate/register pinned codes first.
	c.options = make([]Option, len(c.spec.Options))
	copy(c.options, c.spec.Options)

	usedGlobal := make(map[string]bool)
	usedByFacet := make(map[string]map[string]bool)

	markUsed := func(facet, code string) {
		usedGlobal[code] = true
		if usedByFacet[facet] == nil {
			usedByFacet[facet] = make(map[string]bool)
		}
		usedByFacet[facet][code] = true
	}
	isUsed := func(facet, code string) bool {
		if c.spec.Composition == ModeStaged {
			return usedByFacet[facet][code]
		}
		return usedGlobal[code]
	}

	for i := range c.options {
		opt := &c.options[i]
		opt.Code = strings.TrimSpace(opt.Code)
		if opt.Label == "" {
			opt.Label = opt.Value
		}
		if opt.Code == "" {
			continue
		}
		runes := []rune(opt.Code)
		if len(runes) > 2 {
			c.validationErr = append(c.validationErr, "code "+opt.Code+" exceeds 2 runes")
			continue
		}
		if len(runes) == 1 && c.prefixSet[runes[0]] {
			c.validationErr = append(c.validationErr, "1-rune code "+opt.Code+" collides with sacrificed prefix leader")
		}
		if isUsed(opt.Facet, opt.Code) {
			c.validationErr = append(c.validationErr, "duplicate code "+opt.Code)
		}
		markUsed(opt.Facet, opt.Code)
	}

	// Auto-assign codes for any options without a pinned code.
	for i := range c.options {
		opt := &c.options[i]
		if opt.Code != "" {
			continue
		}
		code := c.allocateCode(opt.Facet, opt.Label, opt.Value, isUsed)
		if code == "" {
			c.validationErr = append(c.validationErr, "no available code slot for option "+opt.Facet+"="+opt.Value)
			continue
		}
		opt.Code = code
		markUsed(opt.Facet, code)
	}

	// Build fast lookup indices.
	for i, opt := range c.options {
		if opt.Code != "" {
			if _, exists := c.byCode[opt.Code]; !exists {
				c.byCode[opt.Code] = i
			}
			if c.byFacetCode[opt.Facet] == nil {
				c.byFacetCode[opt.Facet] = make(map[string]int)
			}
			if _, exists := c.byFacetCode[opt.Facet][opt.Code]; !exists {
				c.byFacetCode[opt.Facet][opt.Code] = i
			}
		}
		if c.byFacetValue[opt.Facet] == nil {
			c.byFacetValue[opt.Facet] = make(map[string]int)
		}
		if _, exists := c.byFacetValue[opt.Facet][opt.Value]; !exists {
			c.byFacetValue[opt.Facet][opt.Value] = i
		}
	}
	c.spec.Options = slices.Clone(c.options)
	return c
}

func (c *Compiled) allocateCode(facet, label, val string, isUsed func(facet, code string) bool) string {
	// 1. Mnemonic 1-rune candidates from label and value (lowercase first, then uppercase).
	var candidates []rune
	for _, src := range []string{label, val} {
		for _, r := range src {
			if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
				continue
			}
			lo := unicode.ToLower(r)
			up := unicode.ToUpper(r)
			candidates = append(candidates, lo, up)
		}
	}
	for _, r := range candidates {
		if !c.alphabetSet[r] || c.prefixSet[r] {
			continue
		}
		code := string(r)
		if !isUsed(facet, code) {
			return code
		}
	}
	// 2. Any free 1-rune slot in alphabet (not a prefix leader).
	for _, r := range c.alphabet {
		if c.prefixSet[r] {
			continue
		}
		code := string(r)
		if !isUsed(facet, code) {
			return code
		}
	}
	// 3. Mnemonic 2-rune prefixed slot: <prefix><mnemonic>.
	for _, pre := range c.prefixes {
		for _, r := range candidates {
			if !c.alphabetSet[r] {
				continue
			}
			code := string([]rune{pre, r})
			if !isUsed(facet, code) {
				return code
			}
		}
	}
	// 4. Any free 2-rune prefixed slot: <prefix><alphabet>.
	for _, pre := range c.prefixes {
		for _, r := range c.alphabet {
			code := string([]rune{pre, r})
			if !isUsed(facet, code) {
				return code
			}
		}
	}
	return ""
}

// Spec returns a defensive copy of the compiled Spec (including auto-assigned codes and prefixes).
func (c Compiled) Spec() Spec { return cloneSpec(c.spec) }

// Alphabet returns the normalized alphabet runes.
func (c Compiled) Alphabet() []rune { return slices.Clone(c.alphabet) }

// SacrificedPrefixes returns the active prefix leader runes.
func (c Compiled) SacrificedPrefixes() []rune { return slices.Clone(c.prefixes) }

// IsPrefix reports whether r is a sacrificed prefix leader.
func (c Compiled) IsPrefix(r rune) bool { return c.prefixSet[r] }

// Capacity returns the total unambiguous option slots supported by the current alphabet and prefixes.
func (c Compiled) Capacity() int { return CapacityFor(len(c.alphabet), len(c.prefixes)) }

// Facets returns the ordered facet definitions.
func (c Compiled) Facets() []Facet { return slices.Clone(c.facets) }

// Options returns all compiled options with their final assigned codes.
func (c Compiled) Options() []Option { return slices.Clone(c.options) }

// OptionByCode looks up an option by its exact code string.
func (c Compiled) OptionByCode(code string) (Option, bool) {
	idx, ok := c.byCode[code]
	if !ok {
		return Option{}, false
	}
	return c.options[idx], true
}

// OptionsByPrefix returns all 2-rune options that begin with the sacrificed prefix leader.
func (c Compiled) OptionsByPrefix(leader rune) []Option {
	if leader == 0 || !c.prefixSet[leader] {
		return nil
	}
	var out []Option
	for _, opt := range c.options {
		r, n := utf8.DecodeRuneInString(opt.Code)
		if r == leader && n < len(opt.Code) {
			out = append(out, opt)
		}
	}
	return out
}

// FacetOptions returns all options belonging to facetID.
func (c Compiled) FacetOptions(facetID string) []Option {
	var out []Option
	for _, opt := range c.options {
		if opt.Facet == facetID {
			out = append(out, opt)
		}
	}
	return out
}

// ValidationErrors returns any non-empty schema/code collision diagnostics.
func (c Compiled) ValidationErrors() []string { return slices.Clone(c.validationErr) }

func cloneSpec(s Spec) Spec {
	out := s
	out.Triggers = slices.Clone(s.Triggers)
	out.Prefixes = slices.Clone(s.Prefixes)
	out.Facets = slices.Clone(s.Facets)
	out.Options = make([]Option, len(s.Options))
	for i, opt := range s.Options {
		o := opt
		if opt.Requires != nil {
			o.Requires = make(map[string][]string, len(opt.Requires))
			for k, v := range opt.Requires {
				o.Requires[k] = slices.Clone(v)
			}
		}
		if opt.Excludes != nil {
			o.Excludes = make(map[string][]string, len(opt.Excludes))
			for k, v := range opt.Excludes {
				o.Excludes[k] = slices.Clone(v)
			}
		}
		if opt.Implies != nil {
			o.Implies = make(map[string]string, len(opt.Implies))
			for k, v := range opt.Implies {
				o.Implies[k] = v
			}
		}
		out.Options[i] = o
	}
	return out
}

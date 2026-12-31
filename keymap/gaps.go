package keymap

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

// GapReport summarizes a live normal-mode keyspace: reserved globals, open key
// budget, minor-mode encroachments on globals, and chord prefix occlusions.
type GapReport struct {
	GlobalReserved     []string            `json:"globalReserved"`
	GlobalPrefixes     []string            `json:"globalPrefixes"`
	OpenLower          []string            `json:"openLower"`
	MinorOnlyLower     []string            `json:"minorOnlyLower"`
	OpenUpper          []string            `json:"openUpper"`
	MinorOnlyUpper     []string            `json:"minorOnlyUpper"`
	OpenSymbols        []string            `json:"openSymbols"`
	OpenCtrl           []string            `json:"openCtrl"`
	OpenAlt            []string            `json:"openAlt"`
	OpenFunction       []string            `json:"openFunction"`
	PrefixBudgets      []PrefixBudget      `json:"prefixBudgets"`
	MinorEncroachments []MinorEncroachment `json:"minorEncroachments"`
	PrefixOcclusions   []PrefixOcclusion   `json:"prefixOcclusions"`
}

// PrefixBudget reports saturation and free 2nd-key slots under one chord prefix.
type PrefixBudget struct {
	Prefix     string   `json:"prefix"`
	UsedCount  int      `json:"usedCount"`
	FreeLower  []string `json:"freeLower"`
	FreeUpper  []string `json:"freeUpper"`
	FreeDigits []string `json:"freeDigits"`
}

// MinorEncroachment records a minor-mode binding that shadows a global key or prefix.
type MinorEncroachment struct {
	Mode      string `json:"mode"`
	Key       string `json:"key"`
	Action    string `json:"action"`
	Conflicts string `json:"conflicts"`
}

// PrefixOcclusion records a shorter binding occluded by a longer chord in a co-occurring mode.
type PrefixOcclusion struct {
	ShortKey    string `json:"shortKey"`
	ShortAction string `json:"shortAction"`
	ShortMode   string `json:"shortMode"`
	LongKey     string `json:"longKey"`
	LongAction  string `json:"longAction"`
	LongMode    string `json:"longMode"`
}

// GapOptions configures shell-reserved keys, prefixes, and mode rules for AnalyzeGaps.
type GapOptions struct {
	ShellGlobalKeys      []string
	ShellGlobalPrefixes  []string
	ShellPrefixSubkeys   map[string][]string
	ExcludeVTCtrlAliases bool
	MaxFunctionKey       int
	LivePaneMode         string
}

// AnalyzeGaps inspects bindings and computes reserved globals, open key budget,
// minor-mode encroachments, and chord prefix occlusions.
func AnalyzeGaps(bindings []Binding, opts GapOptions) GapReport {
	globalSingle := map[string]string{}
	globalPrefixes := map[string]bool{}
	allPrefixes := map[string]map[string]bool{}
	minorKeys := map[string][]Binding{}
	usedFn := map[string]bool{}

	for _, k := range opts.ShellGlobalKeys {
		globalSingle[k] = "shell"
	}
	for _, p := range opts.ShellGlobalPrefixes {
		globalPrefixes[p] = true
		if allPrefixes[p] == nil {
			allPrefixes[p] = map[string]bool{}
		}
	}
	for p, subs := range opts.ShellPrefixSubkeys {
		if allPrefixes[p] == nil {
			allPrefixes[p] = map[string]bool{}
		}
		for _, sub := range subs {
			allPrefixes[p][sub] = true
		}
	}

	isGlobalNormal := func(b Binding) bool {
		return (b.Mode == "" || b.Mode == "normal" || b.Mode == "global") && !IsPageScopedWhen(b.When)
	}

	for _, b := range bindings {
		tokens := strings.Fields(b.Key)
		if len(tokens) == 0 {
			continue
		}
		first := tokens[0]
		if strings.HasPrefix(first, "f") && len(first) >= 2 && first[1] >= '1' && first[1] <= '9' {
			usedFn[first] = true
		}
		if len(tokens) >= 2 && (b.Mode == "" || b.Mode == "normal" || b.Mode == "global" || strings.HasPrefix(b.Mode, "minor.")) {
			if allPrefixes[first] == nil {
				allPrefixes[first] = map[string]bool{}
			}
			allPrefixes[first][tokens[1]] = true
		}
		if isGlobalNormal(b) {
			if len(tokens) == 1 {
				if _, exists := globalSingle[first]; !exists {
					globalSingle[first] = b.Action
				}
			} else {
				globalPrefixes[first] = true
			}
		} else if strings.HasPrefix(b.Mode, "minor.") {
			minorKeys[first] = append(minorKeys[first], b)
		}
	}

	report := GapReport{
		GlobalReserved: sortedKeys(globalSingle),
		GlobalPrefixes: sortedBoolKeys(globalPrefixes),
	}
	isGlobalTaken := func(k string) bool {
		_, s := globalSingle[k]
		return s || globalPrefixes[k]
	}

	for r := 'a'; r <= 'z'; r++ {
		k := string(r)
		if !isGlobalTaken(k) {
			if len(minorKeys[k]) > 0 {
				report.MinorOnlyLower = append(report.MinorOnlyLower, k)
			} else {
				report.OpenLower = append(report.OpenLower, k)
			}
		}
	}
	for r := 'A'; r <= 'Z'; r++ {
		k := string(r)
		if !isGlobalTaken(k) {
			if len(minorKeys[k]) > 0 {
				report.MinorOnlyUpper = append(report.MinorOnlyUpper, k)
			} else {
				report.OpenUpper = append(report.OpenUpper, k)
			}
		}
	}
	symbols := []string{
		"`", "~", "!", "@", "#", "$", "%", "^", "&", "*", "(", ")", "-", "_", "=", "+",
		"[", "{", "]", "}", `\`, "|", ";", ":", "'", `"`, ",", "<", ".", ">", "/", "?",
	}
	for _, s := range symbols {
		if !isGlobalTaken(s) && len(minorKeys[s]) == 0 {
			report.OpenSymbols = append(report.OpenSymbols, s)
		}
	}
	vtAlias := map[rune]bool{'c': true, 'h': true, 'j': true, 'm': true}
	for r := 'a'; r <= 'z'; r++ {
		if opts.ExcludeVTCtrlAliases && vtAlias[r] {
			continue
		}
		k := "ctrl+" + string(r)
		if !isGlobalTaken(k) && len(minorKeys[k]) == 0 {
			report.OpenCtrl = append(report.OpenCtrl, k)
		}
	}
	for r := 'a'; r <= 'z'; r++ {
		k := "alt+" + string(r)
		if !isGlobalTaken(k) && len(minorKeys[k]) == 0 {
			report.OpenAlt = append(report.OpenAlt, k)
		}
	}
	maxFn := opts.MaxFunctionKey
	if maxFn <= 0 {
		maxFn = 12
	}
	for i := 1; i <= maxFn; i++ {
		k := fmt.Sprintf("f%d", i)
		if !usedFn[k] && !isGlobalTaken(k) {
			report.OpenFunction = append(report.OpenFunction, k)
		}
	}

	for _, p := range sortedMapKeys(allPrefixes) {
		used := allPrefixes[p]
		pb := PrefixBudget{Prefix: p, UsedCount: len(used)}
		for r := 'a'; r <= 'z'; r++ {
			k := string(r)
			if !used[k] {
				pb.FreeLower = append(pb.FreeLower, k)
			}
		}
		for r := 'A'; r <= 'Z'; r++ {
			k := string(r)
			if !used[k] {
				pb.FreeUpper = append(pb.FreeUpper, k)
			}
		}
		for r := '0'; r <= '9'; r++ {
			k := string(r)
			if !used[k] {
				pb.FreeDigits = append(pb.FreeDigits, k)
			}
		}
		report.PrefixBudgets = append(report.PrefixBudgets, pb)
	}

	seenEnc := map[string]bool{}
	for _, b := range bindings {
		if !strings.HasPrefix(b.Mode, "minor.") || (opts.LivePaneMode != "" && b.Mode == opts.LivePaneMode) {
			continue
		}
		tokens := strings.Fields(b.Key)
		if len(tokens) != 1 {
			continue
		}
		first := tokens[0]
		conflict := ""
		if globalPrefixes[first] {
			conflict = "global prefix " + first + " <x>"
		} else if act, ok := globalSingle[first]; ok {
			conflict = "global " + act
		}
		if conflict == "" {
			continue
		}
		sig := b.Mode + "|" + b.Key + "|" + b.Action
		if seenEnc[sig] {
			continue
		}
		seenEnc[sig] = true
		report.MinorEncroachments = append(report.MinorEncroachments, MinorEncroachment{
			Mode:      b.Mode,
			Key:       b.Key,
			Action:    b.Action,
			Conflicts: conflict,
		})
	}
	sort.Slice(report.MinorEncroachments, func(i, j int) bool {
		if report.MinorEncroachments[i].Mode != report.MinorEncroachments[j].Mode {
			return report.MinorEncroachments[i].Mode < report.MinorEncroachments[j].Mode
		}
		return report.MinorEncroachments[i].Key < report.MinorEncroachments[j].Key
	})

	seenOcc := map[string]bool{}
	for _, shortB := range bindings {
		if shortB.Key == "" {
			continue
		}
		prefix := shortB.Key + " "
		for _, longB := range bindings {
			if !strings.HasPrefix(longB.Key, prefix) {
				continue
			}
			if !modesCanCoOccur(shortB.Mode, longB.Mode, opts.LivePaneMode) {
				continue
			}
			sig := shortB.Mode + "|" + shortB.Key + "->" + longB.Mode + "|" + longB.Key
			if seenOcc[sig] {
				continue
			}
			seenOcc[sig] = true
			report.PrefixOcclusions = append(report.PrefixOcclusions, PrefixOcclusion{
				ShortKey:    shortB.Key,
				ShortAction: shortB.Action,
				ShortMode:   shortB.Mode,
				LongKey:     longB.Key,
				LongAction:  longB.Action,
				LongMode:    longB.Mode,
			})
		}
	}
	sort.Slice(report.PrefixOcclusions, func(i, j int) bool {
		if report.PrefixOcclusions[i].ShortKey != report.PrefixOcclusions[j].ShortKey {
			return report.PrefixOcclusions[i].ShortKey < report.PrefixOcclusions[j].ShortKey
		}
		return report.PrefixOcclusions[i].LongKey < report.PrefixOcclusions[j].LongKey
	})
	return report
}

func modesCanCoOccur(a, b, livePaneMode string) bool {
	if a == "" {
		a = "normal"
	}
	if b == "" {
		b = "normal"
	}
	if a == b || a == "global" || b == "global" {
		return true
	}
	isNormalMinor := func(m string) bool {
		return strings.HasPrefix(m, "minor.") && (livePaneMode == "" || m != livePaneMode)
	}
	if (a == "normal" && isNormalMinor(b)) || (b == "normal" && isNormalMinor(a)) {
		return true
	}
	if livePaneMode != "" && ((a == "terminal" && b == livePaneMode) || (b == "terminal" && a == livePaneMode)) {
		return true
	}
	return false
}

// ToolClash describes one non-blocking keybinding conflict for a tool minor mode.
type ToolClash struct {
	Mode, Key, Action, Conflicts, Suggested string
}

// ToolRemaps returns the keys that stored bindings of toolMode assign to actions of a tool
// where the tool itself declares different keys.
func ToolRemaps(toolMode string, stored, toolBindings []Binding) map[string]string {
	out := map[string]string{}
	for _, b := range stored {
		if b.Mode == toolMode && b.Action != "" && b.Key != "" &&
			!slices.ContainsFunc(toolBindings, func(own Binding) bool { return own.Action == b.Action && own.Key == b.Key }) {
			out[b.Action] = b.Key
		}
	}
	return out
}

// AnalyzeToolClashes runs AnalyzeGaps against existing bindings plus toolBindings
// normalized into toolMode (applying remapped overrides) and returns conflicts with suggested open keys.
func AnalyzeToolClashes(toolMode string, existing, toolBindings []Binding, remapped map[string]string, opts GapOptions) []ToolClash {
	all := slices.DeleteFunc(slices.Clone(existing), func(b Binding) bool { return b.Mode == toolMode })
	for _, tb := range toolBindings {
		mode := tb.Mode
		if mode == "" || mode == "normal" {
			mode = toolMode
		}
		key := tb.Key
		if ov := remapped[tb.Action]; ov != "" {
			key = ov
		}
		all = append(all, Binding{ID: tb.ID, Key: key, Mode: mode, Action: tb.Action, When: tb.When, Label: tb.Label})
	}
	rep := AnalyzeGaps(all, opts)
	open := slices.Concat(rep.OpenLower, rep.OpenUpper, rep.OpenAlt, rep.OpenFunction)
	pick := func(i int) string {
		if i < len(open) {
			return open[i]
		}
		return ""
	}
	var out []ToolClash
	for _, e := range rep.MinorEncroachments {
		if e.Mode == toolMode {
			out = append(out, ToolClash{Mode: e.Mode, Key: e.Key, Action: e.Action, Conflicts: e.Conflicts, Suggested: pick(len(out))})
		}
	}
	for _, o := range rep.PrefixOcclusions {
		if o.ShortMode == toolMode {
			out = append(out, ToolClash{Mode: o.ShortMode, Key: o.ShortKey, Action: o.ShortAction, Conflicts: "occludes " + o.LongKey + " (" + o.LongAction + ")", Suggested: pick(len(out))})
		}
	}
	return out
}

func sortedKeys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

func sortedBoolKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k, ok := range m {
		if ok {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	return out
}

func sortedMapKeys(m map[string]map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

package keymap

import "strings"

// CanMeet reports whether some state of the app makes both bindings apply.
// For each pair of `||` branches it builds the state that both ask for and lets EvalWhen judge it.
func CanMeet(a, b Binding) bool {
	if strings.HasPrefix(a.Mode, "minor.") && strings.HasPrefix(b.Mode, "minor.") && a.Mode != b.Mode {
		aPage, bPage := IsPageMinorMode(a.Mode), IsPageMinorMode(b.Mode)
		switch {
		case !aPage && !bPage:
			// Two distinct noun minor modes cannot meet.
			return false
		case aPage && bPage:
			ownerA, okA := PageMinorModeOwner(a.Mode)
			ownerB, okB := PageMinorModeOwner(b.Mode)
			if !okA || !okB || ownerA != ownerB {
				// Two distinct pages cannot meet.
				return false
			}
			if IsSubPageMinorMode(a.Mode) && IsSubPageMinorMode(b.Mode) {
				// Two distinct sibling sub-page modes on the same page never co-occur.
				return false
			}
			// Parent page minor mode and its child sub-page minor mode CAN co-occur.
		}
		// A page (or sub-page) minor mode and a noun minor mode CAN meet on that page.
	}
	for _, x := range strings.Split(a.When, "||") {
		for _, y := range strings.Split(b.When, "||") {
			f := factsFor(x+"&&"+y, a.Mode, b.Mode)
			if modeMatches(a.Mode, f) && modeMatches(b.Mode, f) && EvalWhenSource(x, f) && EvalWhenSource(y, f) {
				return true
			}
		}
	}
	return false
}

// ShadowsCleanly reports whether a and b sit at strictly different ContextChain
// precedence tiers so one deterministically shadows the other as intentional
// fallback rather than an ambiguous same-ring clash:
//   - strictly different ContextChain rings (BindingScope(a) != BindingScope(b)),
//   - a sub-page minor mode (minor.page.<page>.<region>) shadowing its parent
//     page minor mode (minor.page.<page>), or
//   - a rank-1 focus/live/finding binding shadowing a lower-rank binding.
func ShadowsCleanly(a, b Binding) bool {
	if BindingScope(a) != BindingScope(b) {
		return true
	}
	if isSubPageParentPair(a.Mode, b.Mode) {
		return true
	}
	ra, rb := contextChainRank(a, false), contextChainRank(b, false)
	return (ra == 1 && rb > 1) || (rb == 1 && ra > 1)
}

func isSubPageParentPair(a, b string) bool {
	if IsSubPageMinorMode(a) == IsSubPageMinorMode(b) {
		return false
	}
	ownerA, okA := PageMinorModeOwner(a)
	ownerB, okB := PageMinorModeOwner(b)
	return okA && okB && ownerA == ownerB
}

// factsFor constructs a synthetic Facts satisfying positive clauses and modes.
// When clauses contradict each other, only one wins and the other fails EvalWhen.
func factsFor(clauses string, modes ...string) Facts {
	f := Facts{
		MajorMode: "normal",
		Flags:     map[string]bool{},
		Strings:   map[string]string{},
	}
	for _, mode := range modes {
		if pageID, ok := PageMinorModeOwner(mode); ok {
			f.MinorModes = append(f.MinorModes, mode)
			f.Page = pageID
		} else if kind, minor := strings.CutPrefix(mode, "minor."); minor {
			f.MinorModes = append(f.MinorModes, mode)
			fk, _, _ := strings.Cut(kind, ".")
			f.Strings["focusedKind"] = fk
		} else if mode != "" && mode != "global" && mode != "normal" {
			f.MajorMode = mode
		}
	}
	knownString := func(name string) bool {
		switch name {
		case "page", "majorMode", "dotKind", "dotId", "focusedKind", "focusedId", "overlayKind":
			return true
		}
		return false
	}
	getStr := func(name string) string {
		switch name {
		case "page":
			return f.Page
		case "majorMode":
			return f.MajorMode
		default:
			return f.Strings[name]
		}
	}
	setStr := func(name, val string) {
		switch name {
		case "page":
			f.Page = val
		case "majorMode":
			f.MajorMode = val
		default:
			f.Strings[name] = val
		}
	}
	for _, clause := range strings.Split(clauses, "&&") {
		clause = strings.TrimSpace(clause)
		if clause == "" || strings.HasPrefix(clause, "!") || strings.Contains(clause, "!=") {
			continue
		}
		name, want, equals := strings.Cut(clause, "==")
		name, want = strings.TrimSpace(name), strings.Trim(strings.TrimSpace(want), `"'`)
		if minor, isMinor := strings.CutPrefix(name, "minor:"); isMinor {
			f.MinorModes = append(f.MinorModes, minor)
			continue
		}
		if prop, isProp := strings.CutPrefix(name, "hasProp:"); isProp {
			f.FocusedProps = append(f.FocusedProps, prop)
			continue
		}
		if propType, isPropType := strings.CutPrefix(name, "hasPropType:"); isPropType {
			f.FocusedPropTypes = append(f.FocusedPropTypes, propType)
			continue
		}
		switch {
		case knownString(name) && equals:
			if (name != "focusedKind" || f.Strings["focusedKind"] == "") && (name != "page" || f.Page == "") {
				setStr(name, want)
			}
		case knownString(name):
			if getStr(name) == "" {
				setStr(name, "any")
			}
		case equals:
			f.Strings[name] = want
		case f.Strings[name] == "":
			f.Flags[name] = true
			f.Strings[name] = "true"
		}
	}
	f.Flags["hasFocus"] = f.Strings["focusedKind"] != ""
	f.Flags["overlayOpen"] = f.Strings["overlayKind"] != ""
	return f
}

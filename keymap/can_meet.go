package keymap

import "strings"

// CanMeet reports whether some state of the app makes both bindings apply.
// For each pair of `||` branches it builds the state that both ask for and lets EvalWhen judge it.
func CanMeet(a, b Binding) bool {
	if strings.HasPrefix(a.Mode, "minor.") && strings.HasPrefix(b.Mode, "minor.") && a.Mode != b.Mode {
		// Two distinct noun minor modes or two distinct page minor modes cannot meet;
		// a page minor mode and a noun minor mode CAN meet on that page.
		if IsPageMinorMode(a.Mode) == IsPageMinorMode(b.Mode) {
			return false
		}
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

// factsFor constructs a synthetic Facts satisfying positive clauses and modes.
// When clauses contradict each other, only one wins and the other fails EvalWhen.
func factsFor(clauses string, modes ...string) Facts {
	f := Facts{
		MajorMode: "normal",
		Flags:     map[string]bool{},
		Strings:   map[string]string{},
	}
	for _, mode := range modes {
		if pageID, ok := strings.CutPrefix(mode, "minor.page."); ok {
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

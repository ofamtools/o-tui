package codeform

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/pill"
	"ofam.dev/o-tui/screen"
)

// SessionMode switches the coded form drawer between entering codes and rebinding letters/prefixes.
type SessionMode string

const (
	SessionUse  SessionMode = "use"
	SessionEdit SessionMode = "edit"
)

// Hit zone kinds emitted by Draw so callers can handle direct clicks on pills, mode toggles, and prefixes.
const (
	HitKindOption = "codeform_option"
	HitKindMode   = "codeform_mode"
	HitKindPrefix = "codeform_prefix"
	HitKindCard   = "codeform_card"
)

// Session holds the strictly encapsulated interactive state of an active coded form.
type Session struct {
	compiled      Compiled
	input         string
	mode          SessionMode
	focusedFacet  int
	focusedOption int
	awaitRebind   bool
	lastNotice    string
	cachedInput   string
	cachedValid   bool
	cachedResult  Result
}

// NewSession constructs an interactive Session for spec in the given initial mode (defaults to SessionUse).
func NewSession(spec Spec, initialMode SessionMode) *Session {
	if initialMode != SessionEdit {
		initialMode = SessionUse
	}
	return &Session{
		compiled: Compile(spec),
		mode:     initialMode,
	}
}

// SetSpec compiles and installs a new Spec, preserving the current input string.
func (s *Session) SetSpec(spec Spec) {
	s.compiled = Compile(spec)
	s.cachedValid = false
	s.clampFocus()
}

// Compiled returns the current compiled form definition.
func (s *Session) Compiled() Compiled { return s.compiled }

// Spec returns a defensive copy of the current Spec (including any live rebindings).
func (s *Session) Spec() Spec { return s.compiled.Spec() }

// Mode returns SessionUse or SessionEdit.
func (s *Session) Mode() SessionMode { return s.mode }

// SetMode switches between SessionUse and SessionEdit.
func (s *Session) SetMode(m SessionMode) {
	if m != SessionEdit {
		m = SessionUse
	}
	s.mode = m
	s.awaitRebind = false
	s.lastNotice = ""
	s.clampFocus()
}

// ToggleMode flips between SessionUse and SessionEdit and returns the new mode.
func (s *Session) ToggleMode() SessionMode {
	if s.mode == SessionEdit {
		s.SetMode(SessionUse)
	} else {
		s.SetMode(SessionEdit)
	}
	return s.mode
}

// Input returns the current raw coded input string (e.g. "hna").
func (s *Session) Input() string { return s.input }

// SetInput replaces the current raw coded input string.
func (s *Session) SetInput(raw string) {
	if s.input == raw {
		return
	}
	s.input = raw
	s.cachedValid = false
}

// Clear empties the coded input buffer.
func (s *Session) Clear() {
	s.SetInput("")
	s.awaitRebind = false
	s.lastNotice = ""
}

// AwaitingRebind reports whether SessionEdit is waiting for a new key to rebind the focused option.
func (s *Session) AwaitingRebind() bool { return s.mode == SessionEdit && s.awaitRebind }

// Notice returns any short status/feedback line from the last edit operation.
func (s *Session) Notice() string { return s.lastNotice }

// Result returns the evaluated Result for the current input (cached across frames).
func (s *Session) Result() Result {
	if s.cachedValid && s.cachedInput == s.input {
		return s.cachedResult
	}
	s.cachedResult = s.compiled.Eval(s.input)
	s.cachedInput = s.input
	s.cachedValid = true
	return s.cachedResult
}

// TypeRune processes one typed character in either SessionUse (append code) or SessionEdit (rebind focused option).
// Reports whether the underlying Spec was mutated (so the host can persist it).
func (s *Session) TypeRune(r rune) (specChanged bool) {
	if r == 0 {
		return false
	}
	if s.mode == SessionEdit {
		return s.RebindFocused(string(r))
	}
	s.input += string(r)
	s.cachedValid = false
	s.lastNotice = ""
	return false
}

// Backspace removes the last rune from the coded input buffer. Reports true if input changed.
func (s *Session) Backspace() bool {
	if s.mode == SessionEdit {
		if s.awaitRebind {
			s.awaitRebind = false
			s.lastNotice = ""
			return true
		}
		return false
	}
	if s.input == "" {
		return false
	}
	_, sz := utf8.DecodeLastRuneInString(s.input)
	s.input = s.input[:len(s.input)-sz]
	s.cachedValid = false
	return true
}

// ClickOption applies (in SessionUse) or focuses (in SessionEdit) an option by its code or "facet=value" id.
func (s *Session) ClickOption(codeOrKey string) bool {
	opt, idx := s.findOption(codeOrKey)
	if idx < 0 {
		return false
	}
	s.focusOptionIndex(idx)
	if s.mode == SessionEdit {
		s.awaitRebind = true
		s.lastNotice = fmt.Sprintf("Type new letter for %s (%s)", opt.Label, opt.Code)
		return true
	}
	if opt.Code == "" {
		return false
	}
	// If already active and ConflictToggle/single-click off desired, toggle it out; else append its code.
	res := s.Result()
	if res.PendingPrefix != 0 {
		// Drop dangling prefix before inserting full clicked code.
		s.Backspace()
	}
	if fv, has := res.Values[opt.Facet]; has && fv.Explicit && slices.Contains(fv.Values, opt.Value) {
		// Remove this option's active token from input for clean toggle-on-click.
		var kept strings.Builder
		for _, tok := range res.Tokens {
			if tok.Superseded {
				continue
			}
			if tok.Option != nil && tok.Option.Facet == opt.Facet && tok.Option.Value == opt.Value {
				continue
			}
			kept.WriteString(tok.Raw)
		}
		s.SetInput(kept.String())
		return true
	}
	s.SetInput(s.input + opt.Code)
	return true
}

// MoveFocus moves keyboard focus in SessionEdit (or pill inspection) by (dx facet columns, dy option rows).
func (s *Session) MoveFocus(dx, dy int) {
	facets := s.compiled.Facets()
	if len(facets) == 0 {
		return
	}
	if dx != 0 {
		s.focusedFacet = (s.focusedFacet + dx + len(facets)) % len(facets)
		s.focusedOption = 0
	}
	opts := s.compiled.FacetOptions(facets[s.focusedFacet].ID)
	if dy != 0 && len(opts) > 0 {
		s.focusedOption = (s.focusedOption + dy + len(opts)) % len(opts)
	}
	s.awaitRebind = false
	s.clampFocus()
}

// FocusedFacet returns the currently focused facet index in SessionEdit.
func (s *Session) FocusedFacet() int { return s.focusedFacet }

// FocusedOption returns the currently focused option in SessionEdit (if any).
func (s *Session) FocusedOption() (Option, bool) {
	facets := s.compiled.Facets()
	if s.focusedFacet < 0 || s.focusedFacet >= len(facets) {
		return Option{}, false
	}
	opts := s.compiled.FacetOptions(facets[s.focusedFacet].ID)
	if s.focusedOption < 0 || s.focusedOption >= len(opts) {
		return Option{}, false
	}
	return opts[s.focusedOption], true
}

// RebindFocused assigns newCode to the currently focused option, clearing any colliding code
// on another option (so it auto-re-allocates cleanly) and recompiling the form.
func (s *Session) RebindFocused(newCode string) bool {
	target, ok := s.FocusedOption()
	if !ok {
		return false
	}
	code := strings.TrimSpace(newCode)
	runes := []rune(code)
	if len(runes) == 0 || len(runes) > 2 {
		s.lastNotice = "Code must be 1 or 2 characters"
		return false
	}
	if len(runes) == 1 && s.compiled.IsPrefix(runes[0]) {
		s.lastNotice = fmt.Sprintf("'%c' is a sacrificed prefix leader (type 2 keys or un-sacrifice it)", runes[0])
		return false
	}

	spec := s.compiled.Spec()
	for i := range spec.Options {
		opt := &spec.Options[i]
		if opt.Facet == target.Facet && opt.Value == target.Value {
			opt.Code = code
			continue
		}
		if spec.Composition != ModeStaged && opt.Code == code {
			opt.Code = "" // let Compile re-allocate displaced option cleanly
		} else if spec.Composition == ModeStaged && opt.Facet == target.Facet && opt.Code == code {
			opt.Code = ""
		}
	}
	s.compiled = Compile(spec)
	s.cachedValid = false
	s.awaitRebind = false
	s.lastNotice = fmt.Sprintf("Rebound %s → %s", target.Label, code)
	return true
}

// TogglePrefixLeader sacrifices or releases r as a prefix leader (+51 / -51 slots) and recompiles.
func (s *Session) TogglePrefixLeader(r rune) bool {
	if r == 0 {
		return false
	}
	spec := s.compiled.Spec()
	idx := slices.Index(spec.Prefixes, r)
	if idx >= 0 {
		spec.Prefixes = slices.Delete(spec.Prefixes, idx, idx+1)
		// Clear 2-rune codes using this leader so Compile reassigns them.
		for i := range spec.Options {
			first, n := utf8.DecodeRuneInString(spec.Options[i].Code)
			if first == r && n < len(spec.Options[i].Code) {
				spec.Options[i].Code = ""
			}
		}
		s.lastNotice = fmt.Sprintf("Released prefix leader '%c'", r)
	} else {
		spec.Prefixes = append(spec.Prefixes, r)
		// Clear any 1-rune code using r so Compile reassigns it cleanly.
		for i := range spec.Options {
			if spec.Options[i].Code == string(r) {
				spec.Options[i].Code = ""
			}
		}
		s.lastNotice = fmt.Sprintf("Sacrificed '%c' as prefix leader (+%d slots)", r, max(0, len(s.compiled.Alphabet())-1))
	}
	s.compiled = Compile(spec)
	s.cachedValid = false
	return true
}

func (s *Session) findOption(codeOrKey string) (Option, int) {
	for i, opt := range s.compiled.Options() {
		if opt.Code == codeOrKey || (opt.Facet+"="+opt.Value) == codeOrKey {
			return opt, i
		}
	}
	return Option{}, -1
}

func (s *Session) focusOptionIndex(globalIdx int) {
	opts := s.compiled.Options()
	if globalIdx < 0 || globalIdx >= len(opts) {
		return
	}
	target := opts[globalIdx]
	for fi, f := range s.compiled.Facets() {
		if f.ID != target.Facet {
			continue
		}
		s.focusedFacet = fi
		fOpts := s.compiled.FacetOptions(f.ID)
		for oi, o := range fOpts {
			if o.Value == target.Value {
				s.focusedOption = oi
				return
			}
		}
	}
}

func (s *Session) clampFocus() {
	facets := s.compiled.Facets()
	if len(facets) == 0 {
		s.focusedFacet, s.focusedOption = 0, 0
		return
	}
	if s.focusedFacet < 0 {
		s.focusedFacet = 0
	}
	if s.focusedFacet >= len(facets) {
		s.focusedFacet = len(facets) - 1
	}
	opts := s.compiled.FacetOptions(facets[s.focusedFacet].ID)
	if len(opts) == 0 {
		s.focusedOption = 0
		return
	}
	if s.focusedOption < 0 {
		s.focusedOption = 0
	}
	if s.focusedOption >= len(opts) {
		s.focusedOption = len(opts) - 1
	}
}

// DrawStyle configures rendering of the multi-column coded form card grid.
type DrawStyle struct {
	Scope       string // screen.HitZone scope
	MinCardW    int    // minimum width per facet card (default 22)
	MaxCols     int    // maximum columns in the card grid (default 4)
	ShowFooter  bool   // render bottom hint / prefix / notice strip
	FooterHint  string // optional custom footer text
	Background  vt.Color
	CardBG      vt.Color
	FocusedLive bool // whether keyboard focus is currently live on this widget
}

func normalizeDrawStyle(st DrawStyle, pal screen.Palette) DrawStyle {
	if st.MinCardW <= 0 {
		st.MinCardW = 22
	}
	if st.MaxCols <= 0 {
		st.MaxCols = 4
	}
	if st.Background.IsDefault() {
		st.Background = pal.Bg
	}
	if st.CardBG.IsDefault() {
		st.CardBG = pal.Surface
	}
	return st
}

// Layout describes the measured geometry returned by Draw.
type Layout struct {
	Cols   int
	Height int
	Cards  []screen.Rect
}

// Height computes the vertical rows needed to paint the multi-column card grid for width areaW.
func Height(areaW int, sess *Session, style DrawStyle, pal screen.Palette) int {
	if sess == nil || areaW < 12 {
		return 0
	}
	st := normalizeDrawStyle(style, pal)
	_, _, totalH := measureGrid(areaW, sess, st)
	return totalH
}

// Draw renders the multi-column bordered facet card grid with wrapped, clickable keycap pills,
// live compatibility dimming, distinct auto-inferred styling, and pending-prefix highlighting.
func Draw(s *screen.Screen, area screen.Rect, sess *Session, style DrawStyle, pal screen.Palette) Layout {
	if s == nil || sess == nil || area.W < 12 || area.H < 3 {
		return Layout{}
	}
	st := normalizeDrawStyle(style, pal)
	cols, rowHeights, totalH := measureGrid(area.W, sess, st)
	facets := sess.Compiled().Facets()
	if len(facets) == 0 || cols == 0 {
		return Layout{}
	}

	res := sess.Result()
	byFacet := make(map[string][]OptionState, len(facets))
	for _, os := range res.Options {
		byFacet[os.Option.Facet] = append(byFacet[os.Option.Facet], os)
	}
	focusedOpt, hasFocusOpt := sess.FocusedOption()
	editMode := sess.Mode() == SessionEdit
	focusedFacet := sess.FocusedFacet()

	const gapX = 1
	cardW := max(10, (area.W-(cols-1)*gapX)/cols)
	pillStyle := pill.Style{
		Variant:       pill.VariantInline,
		Brackets:      false,
		Gap:           1,
		LineGap:       0,
		RowBG:         st.CardBG,
		AllowTruncate: true,
	}

	var layout Layout
	layout.Cols = cols
	layout.Height = min(area.H, totalH)

	y := area.Y
	for rowIdx, rowH := range rowHeights {
		if y >= area.Y+area.H {
			break
		}
		drawH := min(rowH, area.Y+area.H-y)
		if drawH < 3 {
			break
		}
		for col := 0; col < cols; col++ {
			fi := rowIdx*cols + col
			if fi >= len(facets) {
				break
			}
			f := facets[fi]
			x := area.X + col*(cardW+gapX)
			w := cardW
			if col == cols-1 {
				w = max(w, area.X+area.W-x)
			}
			cardRect := screen.Rect{X: x, Y: y, W: w, H: drawH}
			layout.Cards = append(layout.Cards, cardRect)

			cardFocused := st.FocusedLive && editMode && focusedFacet == fi
			borderFG := pal.Border
			if cardFocused {
				borderFG = pal.Focus
			} else if fv, has := res.Values[f.ID]; has && (fv.Explicit || fv.Inferred) {
				borderFG = pill.NonFocusColor(pal.SemanticColor(f.Tone), pal.Cyan, pal)
			}
			s.DrawBox(cardRect, borderFG, st.CardBG, true)

			// Embedded card title on top border.
			titleFG := pal.Text
			if f.Tone != "" {
				titleFG = pill.NonFocusColor(pal.SemanticColor(f.Tone), pal.Text, pal)
			}
			if cardFocused {
				titleFG = pal.Focus
			}
			title := " " + f.Label + " "
			if fv, has := res.Values[f.ID]; has && fv.Inferred {
				title = " " + f.Label + " (inferred) "
			}
			s.DrawTruncated(cardRect.X+2, cardRect.Y, max(0, cardRect.W-4), title, titleFG, st.CardBG, vt.AttrBold)

			// Build wrapped clickable keycap pills for this facet.
			fStates := byFacet[f.ID]
			pills := make([]pill.Pill, 0, len(fStates))
			for _, os := range fStates {
				isFocusedPill := st.FocusedLive && editMode && hasFocusOpt &&
					focusedOpt.Facet == os.Option.Facet && focusedOpt.Value == os.Option.Value
				pills = append(pills, optionPill(os, f.Tone, st.Scope, isFocusedPill))
			}

			inner := screen.Rect{
				X: cardRect.X + 2,
				Y: cardRect.Y + 1,
				W: max(1, cardRect.W-4),
				H: max(1, cardRect.H-2),
			}
			pill.DrawWrapped(s, inner, pills, pillStyle, pal)
		}
		y += drawH
	}

	// Optional footer row: prefix leaders, mode toggle pill, and live notice/hint.
	if st.ShowFooter && y < area.Y+area.H {
		drawFooter(s, area.X, y, area.W, sess, res, st, pal)
	}

	return layout
}

func optionPill(os OptionState, facetTone, scope string, focused bool) pill.Pill {
	tone := os.Option.Tone
	if tone == "" {
		tone = facetTone
	}
	if tone == "" {
		tone = "cyan"
	}

	var label string
	switch {
	case os.Explicit:
		label = fmt.Sprintf("[%s] %s ★", os.Option.Code, os.Option.Label)
	case os.Inferred:
		label = fmt.Sprintf("(%s) %s", os.Option.Code, os.Option.Label)
	case !os.Compatible:
		label = fmt.Sprintf("·%s· %s", os.Option.Code, os.Option.Label)
	default:
		label = fmt.Sprintf("[%s] %s", os.Option.Code, os.Option.Label)
	}

	p := pill.Pill{
		Label:      label,
		Tone:       tone,
		Focused:    focused,
		Emphasized: os.Explicit || os.MatchesPendingPrefix,
		Muted:      !os.Compatible && !os.Active && !os.MatchesPendingPrefix,
		Hit: screen.HitZone{
			Scope: scope,
			Kind:  HitKindOption,
			ID:    os.Option.Facet + "=" + os.Option.Value,
		},
	}
	if os.Inferred && !os.Explicit {
		p.Tone = "amber"
	}
	return p
}

func drawFooter(s *screen.Screen, x, y, w int, sess *Session, res Result, st DrawStyle, pal screen.Palette) {
	maxX := x + w
	curX := x

	// Clickable mode pill (USE | EDIT).
	mode := sess.Mode()
	modeLabel := "USE"
	modeTone := "emerald"
	if mode == SessionEdit {
		modeLabel = "EDIT CODES"
		modeTone = "amber"
	}
	curX = pill.Draw(s, curX, y, maxX, pill.Pill{
		Label:      modeLabel,
		Tone:       modeTone,
		Emphasized: true,
		Hit:        screen.HitZone{Scope: st.Scope, Kind: HitKindMode, ID: string(mode)},
	}, pill.Style{Variant: pill.VariantBadge, RowBG: st.Background}, pal)
	curX++

	// Prefix leader badges (highlighting active pending prefix).
	for _, pre := range sess.Compiled().SacrificedPrefixes() {
		if curX >= maxX-6 {
			break
		}
		active := res.PendingPrefix == pre
		curX = pill.Draw(s, curX, y, maxX, pill.Pill{
			Label:      fmt.Sprintf("%c·", pre),
			Tone:       "violet",
			Emphasized: active,
			Hit:        screen.HitZone{Scope: st.Scope, Kind: HitKindPrefix, ID: string(pre)},
		}, pill.Style{Variant: pill.VariantInline, RowBG: st.Background}, pal)
		curX++
	}

	// Status / notice / hint text.
	msg := sess.Notice()
	msgFG := pal.Muted
	if res.PendingPrefix != 0 {
		msg = fmt.Sprintf("Prefix '%c' active — type continuation key", res.PendingPrefix)
		msgFG = pill.NonFocusColor(pal.Violet, pal.Cyan, pal)
	} else if len(res.Unknowns) > 0 {
		msg = fmt.Sprintf("Unknown code: %s", res.Unknowns[0].Raw)
		msgFG = pill.NonFocusColor(pal.Rose, pal.Amber, pal)
	} else if len(res.Conflicts) > 0 {
		msg = fmt.Sprintf("Conflict on %s", res.Conflicts[0].Raw)
		msgFG = pill.NonFocusColor(pal.Rose, pal.Amber, pal)
	} else if msg == "" {
		msg = st.FooterHint
	}
	if msg != "" && curX < maxX {
		s.DrawTruncated(curX, y, maxX-curX, msg, msgFG, st.Background, 0)
	}
}

func measureGrid(areaW int, sess *Session, st DrawStyle) (cols int, rowHeights []int, totalH int) {
	facets := sess.Compiled().Facets()
	if len(facets) == 0 || areaW < 12 {
		return 0, nil, 0
	}
	const gapX = 1
	cols = min(len(facets), min(st.MaxCols, max(1, (areaW+gapX)/(st.MinCardW+gapX))))
	cardW := max(10, (areaW-(cols-1)*gapX)/cols)
	innerW := max(4, cardW-4)

	res := sess.Result()
	byFacet := make(map[string][]OptionState, len(facets))
	for _, os := range res.Options {
		byFacet[os.Option.Facet] = append(byFacet[os.Option.Facet], os)
	}
	pillStyle := pill.Style{
		Variant:       pill.VariantInline,
		Gap:           1,
		AllowTruncate: true,
	}

	numRows := (len(facets) + cols - 1) / cols
	rowHeights = make([]int, numRows)
	for r := 0; r < numRows; r++ {
		maxLines := 1
		for c := 0; c < cols; c++ {
			fi := r*cols + c
			if fi >= len(facets) {
				break
			}
			f := facets[fi]
			fStates := byFacet[f.ID]
			pills := make([]pill.Pill, 0, len(fStates))
			for _, os := range fStates {
				pills = append(pills, optionPill(os, f.Tone, "", false))
			}
			lines := max(1, pill.MeasureWrapped(pills, innerW, pillStyle))
			if lines > maxLines {
				maxLines = lines
			}
		}
		rowHeights[r] = maxLines + 2 // top & bottom box borders
		totalH += rowHeights[r]
	}
	if st.ShowFooter {
		totalH++
	}
	return cols, rowHeights, totalH
}

// SummaryPills builds pill.Pill items representing the currently resolved facet values
// (explicit, auto-inferred, and optionally defaulted) for embedding in a single-line header.
func SummaryPills(res Result, includeDefaults bool) []pill.Pill {
	var out []pill.Pill
	for _, fv := range res.OrderedValues {
		if fv.Defaulted && !includeDefaults {
			continue
		}
		p := pill.Pill{
			Label:      fv.Label,
			Tone:       "cyan",
			Emphasized: fv.Explicit,
			Muted:      fv.Defaulted,
		}
		if fv.Inferred {
			p.Label = "(" + fv.Label + ")"
			p.Tone = "amber"
		}
		out = append(out, p)
	}
	return out
}

# ofam.dev/o-tui — API Reference

Generated stripped-down Go API summary for agents (`apidoc`).

## `ofam.dev/o-tui/actionbar` (`package actionbar`)

Package actionbar renders mouse-friendly contextual action bars with two interactive presentations — expanded clickable buttons (ModeButtons) and compact hoverable action dots...

### Constants
```go
const (
	HitKindAction		= "actionbar_action"
	HitKindMenu		= "actionbar_menu"
	HitKindModeToggle	= "actionbar_mode"
	HitKindContext		= "actionbar_context"
)
```

### Functions
- `func ContextMeterTone(pct, warnPct, critPct int) string` — ContextMeterTone picks emerald / amber / rose for pct using caller thresholds.
- `func Draw(s *screen.Screen, area screen.Rect, mode Mode, items []Item, hoveredID string, hover HoverInfo, meter *ContextMeter, st Style, pal screen.Palette) int` — Draw paints the mouse action bar inside area (1-row horizontal strip), returning the ending X column.
- `func DrawContextMeter(s *screen.Screen, x, y, maxX int, m ContextMeter, bg vt.Color, pal screen.Palette) int` — DrawContextMeter paints a color-coded, clickable, hoverable agent context-usage gauge pill.
- `func MeasureContextMeter(m ContextMeter) int` — MeasureContextMeter returns the terminal cell width of m when rendered via DrawContextMeter.

### Types
#### `type ContextMeter`
ContextMeter configures an optional right-aligned context-window fill gauge pill.
```go
type ContextMeter struct {
	Label		string
	UsedText	string
	Percent		int
	WarnPct		int
	CritPct		int
	BarWidth	int
	Hovered		bool
	Hit		screen.HitZone
}
```

#### `type HoverInfo`
HoverInfo describes what the pointer is currently hovering over for the designated readout area.
```go
type HoverInfo struct {
	Glyph		string
	Label		string
	Description	string
	Key		string
	Tone		string
}
```

#### `type Item`
Item describes one contextual action rendered as either a button or a compact hoverable dot.
```go
type Item struct {
	ID		string
	Label		string
	Description	string
	Key		string
	Glyph		string
	Tone		string
	Hit		screen.HitZone
}
```

#### `type Mode`
Mode selects how the mouse action bar presents contextual actions.
```go
type Mode string
```
- `func ParseMode(raw string) Mode` — ParseMode normalizes a setting string into ModeOff, ModeButtons, or ModeDots.

#### `type Style`
Style configures the actionbar presentation without hardcoded policy constants.
```go
type Style struct {
	Scope			string
	RowBG			vt.Color
	MenuLabel		string
	MenuHit			screen.HitZone
	MenuHovered		bool
	ModeToggleLabel		string
	ModeToggleHit		screen.HitZone
	ModeToggleHovered	bool
	IdleHoverPrompt		string
	MaxDots			int
	MaxButtons		int
}
```


## `ofam.dev/o-tui/codeform` (`package codeform`)

Package codeform implements configurable, prefix-free, order-independent coded forms, weighted unambiguous form-name matching, and a reusable multi-column keycap card-grid widget.

### Constants
```go
const (
	HitKindOption	= "codeform_option"
	HitKindMode	= "codeform_mode"
	HitKindPrefix	= "codeform_prefix"
	HitKindCard	= "codeform_card"
)
const DefaultAlphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
```

### Functions
- `func CapacityFor(baseLen, prefixCount int) int` — CapacityFor computes the total number of unambiguous 1-key and 2-key codes for an alphabet of size baseLen with prefixCount sacrificed prefix leaders: (baseLen - prefixCount) + ...
- `func Height(areaW int, sess *Session, style DrawStyle, pal screen.Palette) int` — Height computes the vertical rows needed to paint the multi-column card grid for width areaW.
- `func RequiredPrefixes(baseLen, optionCount int) int` — RequiredPrefixes returns the minimum number of sacrificed prefix leaders needed to fit optionCount options inside an alphabet of size baseLen.
- `func SummaryPills(res Result, includeDefaults bool) []pill.Pill` — SummaryPills builds pill.Pill items representing the currently resolved facet values (explicit, auto-inferred, and optionally defaulted) for embedding in a single-line header.

### Types
#### `type Compiled`
Compiled is the normalized, validated, prefix-free runtime representation of a Spec.
```go
type Compiled struct {
	// contains filtered or unexported fields
}
```
- `func Compile(spec Spec) Compiled` — Compile normalizes a Spec, validates prefix-free invariants, auto-sacrifices prefix leaders when options exceed alphabet size, and auto-assigns mnemonic codes for any uncoded op...
- `func (c Compiled) Alphabet() []rune` — Alphabet returns the normalized alphabet runes.
- `func (c Compiled) Capacity() int` — Capacity returns the total unambiguous option slots supported by the current alphabet and prefixes.
- `func (c Compiled) Eval(input string) Result` — Eval decodes input left-to-right using prefix-free rules, resolves options (order-independently in ModeAbsolute or stage-by-stage in ModeStaged), propagates constraints and opti...
- `func (c Compiled) FacetOptions(facetID string) []Option` — FacetOptions returns all options belonging to facetID.
- `func (c Compiled) Facets() []Facet` — Facets returns the ordered facet definitions.
- `func (c Compiled) IsPrefix(r rune) bool` — IsPrefix reports whether r is a sacrificed prefix leader.
- `func (c Compiled) OptionByCode(code string) (Option, bool)` — OptionByCode looks up an option by its exact code string.
- `func (c Compiled) Options() []Option` — Options returns all compiled options with their final assigned codes.
- `func (c Compiled) OptionsByPrefix(leader rune) []Option` — OptionsByPrefix returns all 2-rune options that begin with the sacrificed prefix leader.
- `func (c Compiled) SacrificedPrefixes() []rune` — SacrificedPrefixes returns the active prefix leader runes.
- `func (c Compiled) Spec() Spec` — Spec returns a defensive copy of the compiled Spec (including auto-assigned codes and prefixes).
- `func (c Compiled) ValidationErrors() []string` — ValidationErrors returns any non-empty schema/code collision diagnostics.

#### `type CompositionMode`
CompositionMode controls whether codes are evaluated order-independently (absolute) or sequentially by facet stage.
```go
type CompositionMode string
```

#### `type ConflictMode`
ConflictMode controls what happens when two codes target the same single-choice facet.
```go
type ConflictMode string
```

#### `type DrawStyle`
DrawStyle configures rendering of the multi-column coded form card grid.
```go
type DrawStyle struct {
	Scope		string
	MinCardW	int
	MaxCols		int
	ShowFooter	bool
	FooterHint	string
	Background	vt.Color
	CardBG		vt.Color
	FocusedLive	bool
}
```

#### `type Facet`
Facet groups mutually related options rendered inside one bordered card.
```go
type Facet struct {
	ID	string
	Label	string
	Tone	string
	Multi	bool
	Default	string
	Order	int
}
```

#### `type FacetValue`
FacetValue is the resolved value for a facet after token evaluation, inference, and defaults.
```go
type FacetValue struct {
	Facet		string
	Value		string
	Values		[]string
	Label		string
	Code		string
	Explicit	bool
	Inferred	bool
	Defaulted	bool
}
```

#### `type FormCandidate`
FormCandidate represents one coded form and its matchable names (slug, trigger tags, aliases).
```go
type FormCandidate struct {
	ID	string
	Names	[]string
}
```

#### `type Layout`
Layout describes the measured geometry returned by Draw.
```go
type Layout struct {
	Cols	int
	Height	int
	Cards	[]screen.Rect
}
```
- `func Draw(s *screen.Screen, area screen.Rect, sess *Session, style DrawStyle, pal screen.Palette) Layout` — Draw renders the multi-column bordered facet card grid with wrapped, clickable keycap pills, live compatibility dimming, distinct auto-inferred styling, and pending-prefix highl...

#### `type MatchHit`
MatchHit records the best match achieved by one FormCandidate.
```go
type MatchHit struct {
	ID		string
	MatchedName	string
	Tier		MatchTier
	Score		int
}
```

#### `type MatchOutcome`
MatchOutcome reports the result of matching a query before ':' against all forms. Winner is non-nil ONLY when one candidate unambiguously wins.
```go
type MatchOutcome struct {
	Query		string
	Winner		*MatchHit
	Ambiguous	bool
	Candidates	[]MatchHit
}
```
- `func MatchForm(query string, candidates []FormCandidate, weights MatchWeights) MatchOutcome` — MatchForm resolves a form selector query (e.g.

#### `type MatchTier`
MatchTier ranks how a query matched a form's trigger/slug/alias name.
```go
type MatchTier int
```
- `func (t MatchTier) String() string` — String returns a human-readable tier label.

#### `type MatchWeights`
MatchWeights configures the scoring weights and unambiguity margin for MatchForm. Zero values fall back to DefaultMatchWeights().
```go
type MatchWeights struct {
	Exact		int
	Prefix		int
	Fuzzy		int
	AllLetters	int
	MinMargin	int
}
```
- `func DefaultMatchWeights() MatchWeights` — DefaultMatchWeights returns the default weighted matcher configuration.

#### `type Option`
Option describes one finite selectable choice inside a coded form.
```go
type Option struct {
	Code		string
	Facet		string
	Value		string
	Label		string
	Tone		string
	Requires	map[string][]string
	Excludes	map[string][]string
	Implies		map[string]string
}
```

#### `type OptionState`
OptionState describes the live visual/interactive state of one Option under the current Result.
```go
type OptionState struct {
	Option			Option
	Active			bool
	Explicit		bool
	Inferred		bool
	Compatible		bool
	DimReason		string
	MatchesPendingPrefix	bool
}
```

#### `type Result`
Result is the complete, deterministic evaluation of an input string against a Compiled form.
```go
type Result struct {
	Input		string
	Tokens		[]Token
	PendingPrefix	rune
	Values		map[string]FacetValue
	OrderedValues	[]FacetValue
	Options		[]OptionState
	Unknowns	[]Token
	Conflicts	[]Token
	Valid		bool
}
```

#### `type Session`
Session holds the strictly encapsulated interactive state of an active coded form.
```go
type Session struct {
	// contains filtered or unexported fields
}
```
- `func NewSession(spec Spec, initialMode SessionMode) *Session` — NewSession constructs an interactive Session for spec in the given initial mode (defaults to SessionUse).
- `func (s *Session) AwaitingRebind() bool` — AwaitingRebind reports whether SessionEdit is waiting for a new key to rebind the focused option.
- `func (s *Session) Backspace() bool` — Backspace removes the last rune from the coded input buffer. Reports true if input changed.
- `func (s *Session) Clear()` — Clear empties the coded input buffer.
- `func (s *Session) ClickOption(codeOrKey string) bool` — ClickOption applies (in SessionUse) or focuses (in SessionEdit) an option by its code or "facet=value" id.
- `func (s *Session) Compiled() Compiled` — Compiled returns the current compiled form definition.
- `func (s *Session) FocusedFacet() int` — FocusedFacet returns the currently focused facet index in SessionEdit.
- `func (s *Session) FocusedOption() (Option, bool)` — FocusedOption returns the currently focused option in SessionEdit (if any).
- `func (s *Session) Input() string` — Input returns the current raw coded input string (e.g. "hna").
- `func (s *Session) Mode() SessionMode` — Mode returns SessionUse or SessionEdit.
- `func (s *Session) MoveFocus(dx, dy int)` — MoveFocus moves keyboard focus in SessionEdit (or pill inspection) by (dx facet columns, dy option rows).
- `func (s *Session) Notice() string` — Notice returns any short status/feedback line from the last edit operation.
- `func (s *Session) RebindFocused(newCode string) bool` — RebindFocused assigns newCode to the currently focused option, clearing any colliding code on another option (so it auto-re-allocates cleanly) and recompiling the form.
- `func (s *Session) Result() Result` — Result returns the evaluated Result for the current input (cached across frames).
- `func (s *Session) SetInput(raw string)` — SetInput replaces the current raw coded input string.
- `func (s *Session) SetMode(m SessionMode)` — SetMode switches between SessionUse and SessionEdit.
- `func (s *Session) SetSpec(spec Spec)` — SetSpec compiles and installs a new Spec, preserving the current input string.
- `func (s *Session) Spec() Spec` — Spec returns a defensive copy of the current Spec (including any live rebindings).
- `func (s *Session) ToggleMode() SessionMode` — ToggleMode flips between SessionUse and SessionEdit and returns the new mode.
- `func (s *Session) TogglePrefixLeader(r rune) bool` — TogglePrefixLeader sacrifices or releases r as a prefix leader (+51 / -51 slots) and recompiles.
- `func (s *Session) TypeRune(r rune) (specChanged bool)` — TypeRune processes one typed character in either SessionUse (append code) or SessionEdit (rebind focused option).

#### `type SessionMode`
SessionMode switches the coded form drawer between entering codes and rebinding letters/prefixes.
```go
type SessionMode string
```

#### `type Spec`
Spec is the pure data definition of a coded form.
```go
type Spec struct {
	ID		string
	Title		string
	Triggers	[]string
	Alphabet	string
	Prefixes	[]rune
	Composition	CompositionMode
	Conflict	ConflictMode
	AutoInfer	bool
	Facets		[]Facet
	Options		[]Option
}
```

#### `type Token`
Token represents one prefix-free decoded unit from the user's code input.
```go
type Token struct {
	Raw		string
	Start		int
	End		int
	Option		*Option
	Unknown		bool
	PendingPrefix	bool
	Superseded	bool
	Conflict	bool
}
```


## `ofam.dev/o-tui/colorpick` (`package colorpick`)

Package colorpick provides a visual color swatch grid picker supporting both semantic palette token names and TrueColor #RRGGBB hex codes with live custom hex input and contrast...

### Functions
- `func ContrastFG(bg vt.Color, pal screen.Palette) vt.Color` — ContrastFG chooses a high-contrast dark or light foreground color for text drawn over bg.
- `func HexOfColor(c vt.Color) string` — HexOfColor formats an RGB vt.Color as "#RRGGBB" (falling back to "#94A3B8" for non-RGB colors).
- `func NormalizeHex(raw string) (string, bool)` — NormalizeHex parses "#RGB" or "#RRGGBB" (with or without leading '#') into uppercase "#RRGGBB".
- `func SwatchColor(sw Swatch, hexMode bool, pal screen.Palette) vt.Color` — SwatchColor resolves sw to a TrueColor vt.Color under pal (preferring sw.Hex in hexMode, or pal.SemanticColor(sw.Name) in semantic mode).

### Types
#### `type Cancelled`
Cancelled is emitted when the user closes the color picker without picking.
```go
type Cancelled struct {
}
```

#### `type DrawFilterBarFunc`
DrawFilterBarFunc paints a custom filter bar row inside [x, x+w) at y. When nil in DrawOptions, Picker renders a built-in filter bar.
```go
type DrawFilterBarFunc func(scr *screen.Screen, x, y, w int, editing bool, buf *textedit.Buffer, matched, total int, pal screen.Palette)
```

#### `type DrawOptions`
DrawOptions configures one frame of Picker.Draw.
```go
type DrawOptions struct {
	Live		bool
	Filter		FilterFunc
	DrawFilterBar	DrawFilterBarFunc
}
```

#### `type Event`
Event is a sealed outcome returned by Picker.Command or Picker.Click.
```go
type Event interface {
	// contains filtered or unexported methods
}
```

#### `type FilterFunc`
FilterFunc reports whether sw matches query. Returning nil from Options or SetFilter uses the built-in fuzzy searchbox matcher over Swatch Name, Hex, and Group.
```go
type FilterFunc func(query string, sw Swatch) bool
```

#### `type KeyBinding`
KeyBinding describes one default key binding for the color picker.
```go
type KeyBinding struct {
	Key	string
	Mode	string
	When	string
	Command	string
}
```
- `func DefaultKeys(hexMode bool) []KeyBinding` — DefaultKeys returns the standard color picker key bindings.

#### `type Options`
Options configures a new color Picker.
```go
type Options struct {
	Title		string
	Current		string
	HexMode		bool
	ExtraOptions	[]string
	Swatches	[]Swatch
}
```

#### `type Picked`
Picked is emitted when the user confirms a semantic color name or "#RRGGBB" hex value.
```go
type Picked struct {
	Value string
}
```

#### `type Picker`
Picker holds the strictly encapsulated state of a visual color swatch picker.
```go
type Picker struct {
	// contains filtered or unexported fields
}
```
- `func New(opts Options) *Picker` — New creates a color Picker configured by opts.
- `func (p *Picker) Caret() int` — Caret returns the rune offset of the active input buffer cursor.
- `func (p *Picker) Click(kind string, index int, double bool) Event` — Click handles a mouse click on a picker hit zone, confirming on double-click.
- `func (p *Picker) Columns() int` — Columns returns the active swatch grid column count.
- `func (p *Picker) Command(name string) Event` — Command executes a named picker command ("normal", "filter", "hex_input", "confirm_hex", "left", "right", "up", "down", "first", "last", "confirm", "close").
- `func (p *Picker) Count() int` — Count returns the number of swatches matching the current filter.
- `func (p *Picker) Current() string` — Current returns the initially selected color value.
- `func (p *Picker) Cursor() host.Cursor` — Cursor describes the swatch grid cursor for standard navigation bindings.
- `func (p *Picker) Draw(scr *screen.Screen, area screen.Rect, pal screen.Palette, opts DrawOptions)` — Draw paints the color picker into area on scr using pal without mutating Picker state.
- `func (p *Picker) Edit(op string) bool` — Edit applies a readline editing operation (or moves swatch focus on previous/next while filtering).
- `func (p *Picker) EditText() string` — EditText returns the text of the active input buffer (hex buffer or filter buffer).
- `func (p *Picker) Editing() bool` — Editing reports whether text input (filter or hex entry) is active.
- `func (p *Picker) Filtered() []Swatch` — Filtered returns a copy of the swatches matching the active filter.
- `func (p *Picker) HexError() string` — HexError returns the latest custom hex validation error, or "".
- `func (p *Picker) HexInput() bool` — HexInput reports whether custom #RRGGBB hex entry is active.
- `func (p *Picker) HexMode() bool` — HexMode reports whether the picker returns TrueColor #RRGGBB hex codes.
- `func (p *Picker) Query() string` — Query returns the current filter query string.
- `func (p *Picker) ReplaceBeforeCaret(back int, text string)` — ReplaceBeforeCaret atomically replaces back runes before the caret in the active buffer.
- `func (p *Picker) Select(index int)` — Select moves the cursor to swatch index.
- `func (p *Picker) Selected() (Swatch, bool)` — Selected returns the currently focused swatch, if any.
- `func (p *Picker) SetFilter(fn FilterFunc)` — SetFilter installs a custom swatch filter (nil restores the built-in fuzzy filter).
- `func (p *Picker) Settle(w, h int)` — Settle updates viewport dimensions and clamps grid cursor and scroll offset.
- `func (p *Picker) TextLen() int` — TextLen returns the rune length of the active input buffer.
- `func (p *Picker) Title() string` — Title returns the picker's title.
- `func (p *Picker) TopRow() int` — TopRow returns the 0-based index of the first visible swatch grid row.
- `func (p *Picker) Total() int` — Total returns the unfiltered number of swatches.
- `func (p *Picker) Type(r rune) bool` — Type delivers a typed rune while editing (filter or custom hex input).
- `func (p *Picker) Wheel(delta int)` — Wheel moves the swatch cursor vertically by delta grid rows.

#### `type Swatch`
Swatch is one selectable color entry in the visual color picker.
```go
type Swatch struct {
	Name	string
	Hex	string
	Group	string
}
```
- `func ExtraHexSwatches() []Swatch` — ExtraHexSwatches returns a copy of the built-in surface, light, and accent hex swatches.
- `func SemanticSwatches() []Swatch` — SemanticSwatches returns a copy of the built-in semantic palette token swatches.


## `ofam.dev/o-tui/composer` (`package composer`)

Package composer provides a multi-line prompt editor with prompt history, keyed drafts, generic metadata slots, expand/collapse modes, and rich inline pill rendering.

### Constants
```go
const (
	ExpandInsert	= "insert"	// stay 1 line in normal mode; expand only while Typing (default)
	ExpandFocus	= "focus"	// stay 1 line when unfocused; expand when focused (normal or insert)
	ExpandAlways	= "always"	// expand whenever content spans multiple lines (still 1 line if single-line/empty)
)
```

### Functions
- `func DrawCompactRichLine(sc *screen.Screen, x, y, w int, text string, fg, badgeFG, bg vt.Color, attrs vt.Attr, pal screen.Palette, pills Pills)` — DrawCompactRichLine renders a single compact line (with "(+NL)" when text spans multiple lines) and styles inline tokens as compact pills.
- `func DrawCompactRichOverflow(sc *screen.Screen, x, y, w int, line RichLine, extra int, fg, badgeFG, bg vt.Color, attrs vt.Attr, pal screen.Palette)` — DrawCompactRichOverflow renders an already-wrapped RichLine with a trailing "… (+NL)" overflow badge.
- `func DrawCompactRichPreview(sc *screen.Screen, x, y, w int, first string, extra int, fg, badgeFG, bg vt.Color, attrs vt.Attr, pal screen.Palette, pills Pills)` — DrawCompactRichPreview renders a collapsed first-line preview with optional "(+NL)" badge, displaying inline tokens as compact pills.
- `func DrawRichLine(sc *screen.Screen, x, y, w int, line RichLine, fg, bg vt.Color, attrs vt.Attr, pal screen.Palette) int` — DrawRichLine renders a single RichLine, styling inline pills with a semantic non-Focus badge.

### Types
#### `type Box`
Box holds one composer's editable prompt, history, keyed drafts, and generic metadata slots.
```go
type Box struct {
	// contains filtered or unexported fields
}
```
- `func New() *Box` — New creates an empty composer Box.
- `func (b *Box) CanUndo() bool`
- `func (b *Box) Caret() (at, textLen int)`
- `func (b *Box) ClampNormal()`
- `func (b *Box) Clear()`
- `func (b *Box) ClearDraft(key string)`
- `func (b *Box) ClearMeta(key string)` — ClearMeta empties a metadata slot and marks it as explicitly cleared.
- `func (b *Box) Draft(key string) string`
- `func (b *Box) Draw(sc *screen.Screen, area screen.Rect, pal screen.Palette, info Info) int` — Draw paints the composer at the top of area on sc using pal and returns the rows used.
- `func (b *Box) Edit(op string) bool` — Edit applies a readline operation, stepping prompt history on previous/next.
- `func (b *Box) Height(contentW int, compact bool) int` — Height is the box height in terminal rows for contentW columns under default settings.
- `func (b *Box) HeightFor(contentW int, info Info) int` — HeightFor is the box height in terminal rows for contentW columns under info's expansion rules.
- `func (b *Box) History() []string` — History returns a copy of recent prompts up to the configured history limit.
- `func (b *Box) Insert(text string)`
- `func (b *Box) Keep() Kept` — Keep snapshots the composer's metadata, cleared flags, caret, and keyed drafts.
- `func (b *Box) Len() int`
- `func (b *Box) Load(text string, history []string)` — Load restores a saved draft text and prompt history.
- `func (b *Box) Meta(key string) string` — Meta returns the value stored in a named metadata slot (empty string if unset).
- `func (b *Box) MetaCleared(key string) bool` — MetaCleared reports whether a metadata slot was explicitly cleared by the user.
- `func (b *Box) RecordHistory(text string)` — RecordHistory appends a non-empty prompt unless it duplicates the latest entry.
- `func (b *Box) ReplaceBeforeCaret(back int, text string)` — ReplaceBeforeCaret atomically replaces back runes before the cursor with text.
- `func (b *Box) ResetAfterSubmit(clearText bool, clearMetaKeys ...string)` — ResetAfterSubmit optionally clears the prompt text and resets the listed metadata keys.
- `func (b *Box) ResetMeta(key string)` — ResetMeta empties a metadata slot and resets its explicitly-cleared flag.
- `func (b *Box) Return(to Kept)` — Return restores metadata, cleared flags, caret, and keyed drafts from to.
- `func (b *Box) SaveDraft(key string)`
- `func (b *Box) Set(text string)`
- `func (b *Box) SetMaxHistory(n int)` — SetMaxHistory sets the maximum number of retained history entries (must be > 0).
- `func (b *Box) SetMeta(key, val string)` — SetMeta stores a trimmed value in a named metadata slot and clears its explicitly-cleared flag.
- `func (b *Box) SetMetaRaw(key, val string)` — SetMetaRaw stores val verbatim in a named metadata slot and clears its explicitly-cleared flag.
- `func (b *Box) StepHistory(delta int) bool` — StepHistory walks backward (delta < 0) or forward (delta > 0) through saved prompts.
- `func (b *Box) Text() string`
- `func (b *Box) TextAroundCaret() (before, after string)` — TextAroundCaret returns the buffer text strictly before and after the current cursor.
- `func (b *Box) Type(r rune)`
- `func (b *Box) VimMotion(key string, count int) (consumed, enterInsert bool)` — VimMotion applies a normal-mode Vim motion or edit to the prompt buffer.

#### `type FooterPill`
FooterPill describes one labeled status/selector pill rendered along the composer's bottom strip.
```go
type FooterPill struct {
	Prefix		string
	Value		string
	Fallback	string
	Limit		int
	Tone		string
	Color		vt.Color
	Hit		screen.HitZone
}
```

#### `type Info`
Info supplies display configuration, mode flags, inline pills, and footer pills for drawing Box.
```go
type Info struct {
	Typing			bool
	Focused			bool
	Compact			bool
	ExpandMode		string
	DisableCompactFields	bool
	DisableVisualLines	bool
	Pills			Pills
	Placeholder		string
	Hint			string
	NormalBadge		string
	InsertBadge		string
	FooterPills		[]FooterPill
	HideFooter		bool
	MaxVisibleLines		int
}
```

#### `type Kept`
Kept captures transient composer state (metadata slots, caret offset, keyed drafts) for persistence across restarts or page reloads.
```go
type Kept struct {
	Meta	map[string]string	`json:"meta,omitempty"`
	Cleared	map[string]bool		`json:"cleared,omitempty"`
	Caret	int			`json:"caret,omitempty"`
	Drafts	map[string]string	`json:"drafts,omitempty"`
}
```

#### `type Pills`
Pills resolves inline pill tokens in editable text. The zero value renders text as-is.
```go
type Pills struct {
	// contains filtered or unexported fields
}
```
- `func DefaultPills() Pills` — DefaultPills returns a Pills resolver with standard @/path file attachment pills enabled.
- `func NewPills(finders ...TokenFinder) Pills` — NewPills creates a Pills resolver composed from one or more TokenFinders.
- `func (p Pills) Plain(text string) string` — Plain replaces inline pill tokens in text with their display labels.
- `func (p Pills) Tokens(text string) []Token` — Tokens collects non-overlapping inline tokens across all configured finders in rune order.
- `func (p Pills) WithFinder(fn TokenFinder) Pills` — WithFinder returns a copy of p with fn appended.

#### `type RichLine`
RichLine is one wrapped display row mixing plain text and compact inline pills.
```go
type RichLine struct {
	Segments []TextSegment
}
```
- `func WrapRichInput(text string, cursor, width int, pills Pills) ([]RichLine, int, int)` — WrapRichInput wraps editable text to width columns, projecting inline pill tokens as compact pills while keeping the underlying text buffer unchanged.

#### `type TextSegment`
TextSegment is a single styled run within a RichLine.
```go
type TextSegment struct {
	Text	string
	IsPill	bool
	Raw	string
	Tone	string
}
```

#### `type Token`
Token describes one inline pill span inside an editable text buffer (such as an @/path file attachment or an app-defined inline reference). Start and End are rune offsets.
```go
type Token struct {
	Start	int
	End	int
	Raw	string
	Path	string
	Label	string
	Tone	string
}
```
- `func FindFileTokens(text string) []Token` — FindFileTokens locates all whitespace-delimited @/<abs_path> or @~/<path> tokens in text and returns them as bracketed inline pill Tokens.

#### `type TokenFinder`
TokenFinder locates inline pill tokens inside text.
```go
type TokenFinder func(text string) []Token
```


## `ofam.dev/o-tui/confirm` (`package confirm`)

Package confirm is a reusable confirmation dialog for destructive or guarded actions, focusing Cancel by default so an accidental Enter stays safe, with optional settle delay, s...

### Types
#### `type Accepted`
Accepted is emitted when the user confirms the action.
```go
type Accepted struct {
}
```

#### `type Cancelled`
Cancelled is emitted when the user cancels the confirmation dialog.
```go
type Cancelled struct {
}
```

#### `type Dialog`
Dialog holds the private state of an open confirmation dialog.
```go
type Dialog struct {
	// contains filtered or unexported fields
}
```
- `func New(o Options) *Dialog` — New creates a confirmation Dialog with Cancel selected by default unless DefaultConfirm is set on a non-destructive confirmation.
- `func (d *Dialog) Accent(pal screen.Palette) vt.Color` — Accent is the colour of the dialog's border, badge and focused confirm button.
- `func (d *Dialog) Choice() int`
- `func (d *Dialog) Click(kind string, index int)` — Click handles a mouse click on a dialog hit zone.
- `func (d *Dialog) Command(name string) Event` — Command handles one named command ("confirm", "cancel", "submit", "toggle") and returns Accepted, Cancelled, Status, or nil.
- `func (d *Dialog) Confirming() bool`
- `func (d *Dialog) Cursor() host.Cursor` — Cursor describes the dialog's scrollable body cursor when Long, or its 2-button choice cursor.
- `func (d *Dialog) Draw(scr *screen.Screen, box screen.Rect, pal screen.Palette)` — Draw paints the confirmation dialog into box on scr using pal, registering modal choice hit zones.
- `func (d *Dialog) Height(w int) int` — Height is how many lines a box of this width needs to show the whole text.
- `func (d *Dialog) LineCount() int`
- `func (d *Dialog) Long() bool` — Long reports whether the dialog body requires scrolling at its current size.
- `func (d *Dialog) Place(w, h int)` — Place updates the dialog's viewport dimensions and re-wraps text if width changed.
- `func (d *Dialog) Placed() bool` — Placed reports whether the dialog knows its viewport dimensions.
- `func (d *Dialog) Pressed(key string, now time.Time)` — Pressed records every key press before the dialog handles it. Repeating the same key requires twice the settle duration to guard against key-repeat accidents.
- `func (d *Dialog) Rows() int` — Rows reports how many body lines are currently visible.
- `func (d *Dialog) Select(index int)` — Select scrolls the body when Long, or chooses a button index otherwise.
- `func (d *Dialog) SetChoice(idx int)`
- `func (d *Dialog) Shown(now time.Time)` — Shown records when the dialog first appeared on screen. Only the first call counts.
- `func (d *Dialog) StepChoice(step int)`
- `func (d *Dialog) Toggle()`
- `func (d *Dialog) Top() int`
- `func (d *Dialog) Unread() bool` — Unread reports whether part of the body text has never been visible on screen.

#### `type Event`
Event is an outcome returned by Dialog.Command.
```go
type Event interface {
	// contains filtered or unexported methods
}
```

#### `type KeyBinding`
KeyBinding describes one default normal-mode key binding for a confirmation dialog.
```go
type KeyBinding struct {
	Key	string
	Mode	string
	Command	string
}
```
- `func DefaultKeys() []KeyBinding` — DefaultKeys returns the standard confirmation dialog key bindings.

#### `type Options`
Options configures a new confirmation Dialog.
```go
type Options struct {
	Title		string
	Badge		string
	TargetLabel	string
	TargetMeta	string
	TargetIcon	string
	TargetColor	string
	Body		string
	ConfirmLabel	string
	CancelLabel	string
	HardDanger	bool
	DefaultConfirm	bool

	Settle	time.Duration

	ByChoice	bool
}
```

#### `type Status`
Status is emitted when confirmation is blocked (unread text, settle delay, or ByChoice).
```go
type Status struct {
	Text string
}
```


## `ofam.dev/o-tui/contextmenu` (`package contextmenu`)

Package contextmenu renders a reusable right-click-style popover menu pairing a multi-column action grid (compact 2-character colored tiles up to 6+ columns, or expanded multi-c...

### Constants
```go
const (
	HitKindItem	= "ctxmenu_item"
	HitKindMode	= "ctxmenu_mode"
	HitKindClose	= "ctxmenu_close"
	HitKindBody	= "ctxmenu_body"
)
```

### Functions
- `func Draw(s *screen.Screen, bounds screen.Rect, m *Menu, scope string, pal screen.Palette) screen.Rect` — Draw renders the multi-column Context Menu popover and its Dashboard-style side Inspector inside bounds, returning the final placed popover screen.Rect.
- `func TileText(it Item, tileWidth int) string` — TileText formats the compact 2-char (or TileWidth-char) face of an action tile.

### Types
#### `type Config`
Config configures a Menu without hardcoded policy constants.
```go
type Config struct {
	Title		string
	TargetLabel	string
	TargetBadge	string
	TargetTone	string
	Mode		StyleMode
	TileCols	int
	ButtonCols	int
	TileWidth	int
	InspectorSide	InspectorSide
	AnchorX		int
	AnchorY		int
	Items		[]Item
}
```

#### `type InspectorSide`
InspectorSide places the live hover Inspector panel on the right or left of the action grid.
```go
type InspectorSide string
```
- `func ParseInspectorSide(raw string) InspectorSide` — ParseInspectorSide normalizes a setting string into InspectorRight or InspectorLeft.

#### `type Item`
Item represents one contextual action inside the menu grid.
```go
type Item struct {
	ID		string
	Label		string
	Description	string
	Glyph		string
	Code		string
	Key		string
	Group		string
	GroupCue	string
	GroupTone	string
	Tone		string
	Destructive	bool
}
```

#### `type Menu`
Menu holds the strictly encapsulated interactive state of an open context menu popover.
```go
type Menu struct {
	// contains filtered or unexported fields
}
```
- `func New(cfg Config) *Menu` — New constructs an interactive context Menu from cfg.
- `func (m *Menu) ActiveItem() (Item, int, bool)` — ActiveItem returns the item currently shown in the Dashboard-style Inspector (the hovered item takes priority over keyboard focus so pointer exploration is instant).
- `func (m *Menu) Anchor() (int, int)` — Anchor returns the menu's optional anchor coordinates (-1, -1 when centered).
- `func (m *Menu) ButtonCols() int` — ButtonCols returns the configured button column count.
- `func (m *Menu) Count() int` — Count returns the number of items in the menu.
- `func (m *Menu) Cursor() int` — Cursor returns the active keyboard focus index.
- `func (m *Menu) Hovered() int` — Hovered returns the currently mouse-hovered item index, or -1 if none.
- `func (m *Menu) InspectorSide() InspectorSide` — InspectorSide returns InspectorRight or InspectorLeft.
- `func (m *Menu) ItemAt(idx int) (Item, bool)` — ItemAt returns the item at idx if in range.
- `func (m *Menu) Items() []Item` — Items returns a defensive copy of all action items.
- `func (m *Menu) Mode() StyleMode` — Mode returns ModeTiles or ModeButtons.
- `func (m *Menu) Move(dx, dy int)` — Move moves keyboard focus in the multi-column grid by (dx columns, dy rows).
- `func (m *Menu) Rect() screen.Rect` — Rect returns the last rendered outer bounding rectangle of the popover.
- `func (m *Menu) Scroll(delta int)` — Scroll adjusts the visible grid row offset by delta.
- `func (m *Menu) ScrollRow() int` — ScrollRow returns the current top visible grid line offset.
- `func (m *Menu) SelectedItem() (Item, bool)` — SelectedItem returns the currently focused item (or hovered if clicked).
- `func (m *Menu) SetHovered(idx int) bool` — SetHovered updates the hovered item index and reports whether it changed.
- `func (m *Menu) SetMode(mode StyleMode)` — SetMode switches between ModeTiles and ModeButtons.
- `func (m *Menu) TargetBadge() string` — TargetBadge returns the focused row/record kind/status badge shown in the Inspector.
- `func (m *Menu) TargetLabel() string` — TargetLabel returns the focused row/record label shown in the Inspector.
- `func (m *Menu) TargetTone() string` — TargetTone returns the semantic color token for the target record.
- `func (m *Menu) TileCols() int` — TileCols returns the configured tile column count.
- `func (m *Menu) TileWidth() int` — TileWidth returns the configured inner character width of each compact tile.
- `func (m *Menu) Title() string` — Title returns the menu header title.
- `func (m *Menu) ToggleMode() StyleMode` — ToggleMode flips between ModeTiles and ModeButtons and returns the new mode.

#### `type StyleMode`
StyleMode switches the action grid between compact 2-char colored tiles and expanded labeled buttons.
```go
type StyleMode string
```
- `func ParseStyleMode(raw string) StyleMode` — ParseStyleMode normalizes a setting string into ModeTiles or ModeButtons.


## `ofam.dev/o-tui/editor` (`package editor`)

Package editor provides a multi-file, multi-lens structured text editor built on ofam.dev/o-edit/modal and ofam.dev/o-edit/structdoc: JSON as an editable tree or table, CSV/TSV ...

### Types
#### `type Back`
Back requests leaving the editor (e.g. after :q or :wq once saved).
```go
type Back struct {
}
```

#### `type Choice`
Choice is one selectable option inside a Pick event.
```go
type Choice struct {
	ID, Label, Detail, Badge, Color string
}
```

#### `type Copy`
Copy copies Text to the clipboard with a human description What.
```go
type Copy struct {
	Text	string
	What	string
}
```

#### `type Editor`
Editor holds the strictly encapsulated state of open files, active lens, search box, and settings. Leaving a file preserves unsaved edits in memory.
```go
type Editor struct {
	// contains filtered or unexported fields
}
```
- `func New(opts Options) *Editor` — New creates an Editor configured by opts. A zero opts.Settings uses DefaultSettings(); call ApplySettings explicitly to disable every boolean setting.
- `func (e *Editor) ApplySettings(s Settings)` — ApplySettings updates behavioral settings and syncs them into the active file/lens.
- `func (e *Editor) Click(kind string, index, sub int) []Event` — Click handles a mouse click on a painted editor hit zone.
- `func (e *Editor) Column(step int) []Event` — Column steps horizontally (column in table view, fold/descend in tree view).
- `func (e *Editor) Command(name string, count int, arg string) []Event` — Command executes a named editor or lens command.
- `func (e *Editor) CursorPos() modal.Pos` — CursorPos returns the 0-based (line, col) cursor position in the active file's text editor.
- `func (e *Editor) Dirty() []string` — Dirty returns the paths of all open files with unsaved modifications.
- `func (e *Editor) Draw(scr *screen.Screen, area screen.Rect, pal screen.Palette, live bool)` — Draw paints the editor (header, active lens body, and footer) into area on scr using pal.
- `func (e *Editor) Edit(op string) []Event` — Edit applies a readline editing operation to the Vim modal text editor.
- `func (e *Editor) Facts() Facts` — Facts returns a pure read-only snapshot of editor state for keymaps and host chrome.
- `func (e *Editor) FileWritten(in FileWritten) []Event` — FileWritten reports the result of a host file write operation.
- `func (e *Editor) Form() Form` — Form returns the detected document format of the active file, or "".
- `func (e *Editor) HasFile() bool` — HasFile reports whether any file is currently open.
- `func (e *Editor) InsertText(text string) []Event` — InsertText inserts pasted text into the active text view.
- `func (e *Editor) Leave() []Event` — Leave flushes any pending draft immediately when the user navigates away or closes the window.
- `func (e *Editor) OpenFile(in FileRead) []Event` — OpenFile opens or switches to a file delivered by the host.
- `func (e *Editor) Path() string` — Path returns the path of the active file, or "".
- `func (e *Editor) Press(name string, r rune) []Event` — Press forwards a raw key press to the Vim modal text editor.
- `func (e *Editor) ReplaceText(back int, text string) []Event` — ReplaceText replaces back runes before the caret in text view with text.
- `func (e *Editor) Search(in searchbox.Input) []Event` — Search delivers a searchbox input event, updating text search or structured lens filtering.
- `func (e *Editor) SearchText() string` — SearchText returns the current query in the editor's search box.
- `func (e *Editor) Select(index int) []Event` — Select moves the active lens cursor to row index.
- `func (e *Editor) SetFilter(f Filter)` — SetFilter installs an external compiled Filter for tree, table, and outline lenses. Pass a zero Filter to restore the built-in fuzzy matcher over the search box.
- `func (e *Editor) SetPreview(fn PreviewFunc)` — SetPreview updates the optional Markdown preview layout hook (nil restores reader.DefaultLayout).
- `func (e *Editor) Settle(w, h, scrolloff int)` — Settle updates viewport dimensions and scrolloff for the active lens.
- `func (e *Editor) Text() string` — Text returns the full current text buffer of the active file, or "".
- `func (e *Editor) Type(r rune) []Event` — Type delivers a single typed rune to the Vim modal text editor.
- `func (e *Editor) View() View` — View returns the active lens view of the current file, or "".
- `func (e *Editor) Wheel(delta int) []Event` — Wheel scrolls the active lens by delta steps.

#### `type Event`
Event is a sealed side-effect requested by Editor for the host to perform.
```go
type Event interface {
	// contains filtered or unexported methods
}
```

#### `type Facts`
Facts is a pure read-only snapshot of Editor state for keymaps and host chrome.
```go
type Facts struct {
	Open		bool
	View		View
	Form		Form
	Changed		bool
	Path		string
	Scope		string
	Across		int
	HasAcross	bool
	TakesKeys	bool
	Editing		bool
	Caret		int
	TextLen		int
	EditText	string
	Search		searchbox.State
	Cursor		host.Cursor
}
```

#### `type FileRead`
FileRead delivers file contents (and optional recovered draft) to Editor.OpenFile.
```go
type FileRead struct {
	Path		string
	Text		string
	Stamp		string
	HasDraft	bool
	Draft		string
	DraftOf		string
	Err		error
}
```

#### `type FileWritten`
FileWritten reports the outcome of a host WriteFile effect to Editor.FileWritten.
```go
type FileWritten struct {
	Path	string
	Stamp	string
	Changed	bool
	Err	error
}
```

#### `type Filter`
Filter pairs a searchbox.Matcher with a cache key identifying its mode and query. When Matcher is nil, Editor uses a built-in fuzzy searchbox.SimpleMatcher over its search box.
```go
type Filter struct {
	Key	string
	Matcher	searchbox.Matcher
}
```

#### `type Form`
Form identifies the detected document format of an open file.
```go
type Form string
```
- `func DetectForm(path string) Form` — DetectForm returns the document Form inferred from a file's extension.

#### `type KeepDraft`
KeepDraft asks the host to save or forget an unsaved draft for Path.
```go
type KeepDraft struct {
	Path	string
	Text	string
	Of	string
	Forget	bool
}
```

#### `type Key`
Key is one terminal key press forwarded to or passed back from the editor.
```go
type Key struct {
	Name	string
	Rune	rune
}
```

#### `type KeyBinding`
KeyBinding describes one default editor key binding.
```go
type KeyBinding struct {
	Key		string
	Mode		string
	When		string
	Command		string
	EndsCount	bool
}
```
- `func DefaultKeys() []KeyBinding` — DefaultKeys returns the standard key bindings for all editor views and insert mode.

#### `type Mode`
Mode notifies the host whether text insert mode is active.
```go
type Mode struct {
	Insert bool
}
```

#### `type Options`
Options configures a new Editor.
```go
type Options struct {
	Settings	Settings
	EmptyLines	[]string
	Preview		PreviewFunc
}
```

#### `type Pass`
Pass returns keys the Vim text editor did not consume so the host can resolve them.
```go
type Pass struct {
	Keys []Key
}
```

#### `type Pick`
Pick requests a choice picker dialog whose chosen ID should be returned via Command(Arg, 0, id).
```go
type Pick struct {
	Title	string
	Hint	string
	Arg	string
	Choices	[]Choice
}
```

#### `type PreviewFunc`
PreviewFunc lays out Markdown text for width columns in preview view. When nil, Editor uses reader.DefaultLayout.
```go
type PreviewFunc func(text string, width int, pal screen.Palette) reader.Content
```

#### `type Prompt`
Prompt requests a text-entry dialog whose submitted text should be returned via Command(Arg, 0, answer).
```go
type Prompt struct {
	Title	string
	Body	string
	Hint	string
	Initial	string
	Arg	string
}
```

#### `type ReadFile`
ReadFile asks the host to reload Path from disk and deliver it via OpenFile.
```go
type ReadFile struct {
	Path string
}
```

#### `type Settings`
Settings configures behavioral preferences for an Editor.
```go
type Settings struct {
	VimKeys		bool
	Wrap		bool
	LineNumbers	bool
	StructureFirst	bool
	ScrollPastEnd	bool
}
```
- `func DefaultSettings() Settings` — DefaultSettings returns Settings with wrapping, line numbers, and structure-first enabled.

#### `type Status`
Status displays a status or error message.
```go
type Status struct {
	Text	string
	IsErr	bool
}
```

#### `type View`
View identifies one lens onto an open file.
```go
type View string
```

#### `type WriteFile`
WriteFile asks the host to persist Text to Path, checking Stamp Of unless Force is true.
```go
type WriteFile struct {
	Path	string
	Text	string
	Of	string
	Force	bool
}
```


## `ofam.dev/o-tui/fb` (`package fb`)

Package fb puts grids of cells on the screen of internal/render, which writes only what changed. It is the one part of the engine that knows that screen.

### Types
#### `type Framebuffer`
```go
type Framebuffer interface {
	Resize(size value.Size)
	Size() value.Size
	Blit(at value.Rect, grid value.CellGrid)
	BlitLayer(layer int, at value.Rect, grid value.CellGrid)
	ClearLayer(layer int)
	SetCursor(spec value.CursorSpec)
	DirtyRegions() []value.Rect	// what has to be blitted again
	Flush(w io.Writer) (int, error)	// one synchronized write, only what changed
	Reset()
}
```
- `func New(size value.Size) Framebuffer` — New is a framebuffer with a screen of its own.
- `func On(screen *screen.Screen) Framebuffer` — On draws on a screen that somebody else began and will flush.


## `ofam.dev/o-tui/formnav` (`package formnav`)

Package formnav provides a domain-agnostic form focus-ring navigator and save-intent policy engine shared across create, edit, and inline modal forms.

### Constants
```go
const (
	ActionCreate	= "create"
	ActionUpdate	= "update"
	ActionSaveAsNew	= "save_as_new"
	ActionCancel	= "cancel"
)
```

### Types
#### `type Nav`
Nav manages an ordered focus ring over form fields (0..FieldCount-1) followed by dynamic action button IDs. Strictly encapsulated.
```go
type Nav struct {
	// contains filtered or unexported fields
}
```
- `func New(fieldCount int, actions []string) *Nav` — New constructs a Nav starting at stop 0 with fieldCount fields and the given action IDs.
- `func (n *Nav) Actions() []string` — Actions returns a copy of the current ordered action button IDs.
- `func (n *Nav) AtAction() (string, bool)` — AtAction returns the focused action button ID and true when focus is on an action button.
- `func (n *Nav) AtField() (int, bool)` — AtField returns the focused field index and true when focus is on a form field.
- `func (n *Nav) FieldCount() int` — FieldCount returns the current number of form field stops.
- `func (n *Nav) FocusAction(id string) bool` — FocusAction moves focus to the action button with the given ID and reports whether it was found.
- `func (n *Nav) FocusField(i int) bool` — FocusField moves focus to field index i when 0 <= i < FieldCount and reports success.
- `func (n *Nav) FocusFirst()` — FocusFirst resets focus to stop 0 (the first form field when fields exist).
- `func (n *Nav) Index() int` — Index returns the current 0-based stop index across fields and actions.
- `func (n *Nav) Next() bool` — Next advances focus to the next stop, wrapping from the last action back to field 0. It reports whether focus moved to a different stop.
- `func (n *Nav) Prev() bool` — Prev moves focus to the previous stop, wrapping from field 0 back to the last action. It reports whether focus moved to a different stop.
- `func (n *Nav) Sync(fieldCount int, actions []string)` — Sync updates the form's field count and dynamic action buttons while keeping focus valid.
- `func (n *Nav) Total() int` — Total returns the total number of focus stops (fields + actions).

#### `type SaveState`
SaveState captures whether a form is editing an existing record and which parts changed.
```go
type SaveState struct {
	Editing		bool
	TitleChanged	bool
	OtherChanged	bool
}
```
- `func (s SaveState) Actions() []string` — Actions returns the ordered action button IDs for the current SaveState.
- `func (s SaveState) Dirty() bool` — Dirty reports whether any tracked field differs from the original record.
- `func (s SaveState) PrimaryActionID() string` — PrimaryActionID returns "update" when editing an existing record, or "create" otherwise.
- `func (s SaveState) PrimaryActionLabel() string` — PrimaryActionLabel returns "Update" when editing an existing record, or "Create" otherwise.
- `func (s SaveState) ShowSaveAsNew() bool` — ShowSaveAsNew reports whether the secondary "+ Save as New" action should be shown.

#### `type WriteDecision`
WriteDecision expands a WriteKind into explicit intent predicates for callers.
```go
type WriteDecision struct {
	Kind		WriteKind
	NeedsConfirm	bool
	Rejected	bool
	CreatesNew	bool
	Overwrites	bool
}
```
- `func DecisionOf(kind WriteKind) WriteDecision` — DecisionOf converts a WriteKind into a structured WriteDecision.
- `func EvaluatePrimaryClick(state SaveState, guardEnabled bool) WriteDecision` — EvaluatePrimaryClick evaluates activating the primary Create/Update button as a WriteDecision.
- `func EvaluateWrite(state SaveState, force bool, guardEnabled bool) WriteDecision` — EvaluateWrite evaluates a write command (:w / :w!) and returns a structured WriteDecision.

#### `type WriteKind`
WriteKind classifies the save action a form should execute.
```go
type WriteKind int
```
- `func ResolvePrimaryClick(state SaveState, guardEnabled bool) WriteKind` — ResolvePrimaryClick determines the save intent when activating the primary Create/Update button.
- `func ResolveWrite(state SaveState, force bool, guardEnabled bool) WriteKind` — ResolveWrite determines the save intent for an explicit write command (:w or :w!).
- `func (k WriteKind) String() string` — String returns a stable identifier for k.


## `ofam.dev/o-tui/grid` (`package grid`)

Package grid provides reusable terminal table/grid layout and cell painting: content-aware column sizing, horizontal viewport windowing, focus scopes (cell/row/column), tree/out...

### Constants
```go
const (
	MinWidth	= 8	// minimum column width in terminal cells
	EvenWidth	= 10	// minimum even-split width from which columns share width equally
	PlainWidth	= 18	// default plain column width
	Step		= 8	// width delta for widen/narrow commands
)
const (
	Cell	= "cell"
	Row	= "row"
	Column	= "column"
)
const Gutter = 1 + screen.StarGutterWidth
```

### Functions
- `func Clamp(v, lo, hi int) int` — Clamp bounds v to [lo, hi].
- `func NextScope(scope string) string` — NextScope cycles Cell -> Row -> Column -> Cell.
- `func Offset(widths []int, body, col, offset int) int` — Offset returns the first visible column index so that col stays in view without leaving unused trailing space on the right when earlier columns can fill it.
- `func OneLine(text string) string` — OneLine collapses line breaks into visible " ↵ " markers and tabs into spaces for single-row cell display.
- `func ScopeLabel(scope string) string` — ScopeLabel returns the compact badge text for scope ("CELL", "ROW", "COL").
- `func Wrap(text string, w, lines int) []string` — Wrap breaks text into at most lines rows of w terminal cells, truncating with "…" if clipped.

### Types
#### `type Fit`
Fit describes column width preferences and content measurements for Widths.
```go
type Fit struct {
	Body		int
	Even		bool
	AutoExpand	bool
	FocusCol	int
	HasFocus	bool
	Plain		func(col int) int
	Chosen		func(col int) int
	Wide		func(col int) bool
	Content		func(col int) int
}
```
- `func (f Fit) Widths(n int) []int` — Widths computes the cell width of n columns, each including one trailing spacing cell.

#### `type Head`
Head describes one rendered column header cell.
```go
type Head struct {
	Text	string
	FG	vt.Color
}
```

#### `type Line`
Line identifies one row passed to Look.Line.
```go
type Line struct {
	Index	int
	ID	string
	Starred	bool
}
```

#### `type Look`
Look configures the geometry, visible columns, focus target, and scope for painting a grid.
```go
type Look struct {
	X, W	int
	View	View
	Row	int
	Col	int
	Scope	string
	Focused	bool
}
```
- `func (l Look) Header(scr *screen.Screen, pal screen.Palette, y int, head func(col int) Head)` — Header paints the column header row at y on scr using pal.
- `func (l Look) Line(scr *screen.Screen, pal screen.Palette, y int, row Line, value func(col int) Value)` — Line paints one grid row at y on scr using pal and registers row and cell hit zones.

#### `type Value`
Value describes the content and optional tree/outline prefix markers of one grid cell.
```go
type Value struct {
	Text		string
	FG		vt.Color
	Attrs		vt.Attr
	Column		string
	Before, Mark	string
	MarkFG		vt.Color
}
```

#### `type View`
View describes the horizontally visible columns and their allocated widths.
```go
type View struct {
	Cols, Widths	[]int
	Left, Right	bool
}
```
- `func Visible(widths []int, body, start int) View` — Visible computes the horizontal slice of columns starting at start that fit in body cells. A partially visible trailing column is included when at least MinWidth cells remain.


## `ofam.dev/o-tui/host` (`package host`)

Package host runs a declarative page whose layout is a views.ViewRecord.

### Constants
```go
const (
	// DefaultHeadingSpaceBefore is the universal blank-line margin above a heading component.
	DefaultHeadingSpaceBefore	= 1
	// DefaultHeadingSpaceAfter is the universal blank-line margin below a heading component.
	DefaultHeadingSpaceAfter	= 1
	// DefaultHeadingHeight is the default vertical height of a heading (before + line + after).
	DefaultHeadingHeight	= DefaultHeadingSpaceBefore + 1 + DefaultHeadingSpaceAfter
)
const Rows = "rows"
```

### Functions
- `func ExpandComponents(p views.ViewPart) views.ViewPart` — ExpandComponents rewrites reusable declarative view components (such as "heading" / "header") into primitive o-tui ViewParts before compilation.
- `func Flag(name string, on bool) value.Field` — Flag returns a boolean field for declarative view binding.
- `func ReadKept(kept json.RawMessage, into any) bool` — ReadKept decodes a persisted JSON payload into into. Fields whose JSON type changed are left untouched; returns false only when the payload cannot be decoded at all.
- `func Text(name, text string) value.Field` — Text returns a plain text field for declarative view binding.
- `func Toned(name, text, tone string) value.Field` — Toned returns a text field carrying a semantic tone token.
- `func Words(name string, all ...Word) value.Field` — Words encodes a sequence of styled Word spans as a list field for views.

### Types
#### `type Arrange`
Arrange constructs the collection presenter for the lines: presenter.NewList, NewTable or NewOutline.
```go
type Arrange func(value.Loaded[presenter.Dataset], value.RegionState, presenter.Shape) presenter.CollectionPresenter
```

#### `type Canvas`
Canvas is one frame's drawing target for Host.Draw.
```go
type Canvas struct {
	Screen	*screen.Screen
	Area	screen.Rect
	Palette	screen.Palette
	Live	bool

	OnText	func(renderer.PlacedText)

	OnMark	func(line int, ref value.Ref, at screen.Rect)

	User	any
}
```

#### `type Click`
Click reports a click on a painted hit zone. Double triggers Command{Name: "open"} when unhandled.
```go
type Click struct {
	Kind	string
	ID	string
	Index	int
	Sub	int
	X, Y	int
	Double	bool
}
```

#### `type Command`
Command is a named host or page operation (for example "open" on double-click).
```go
type Command struct {
	Name	string
	N	int
	Arg	string
}
```

#### `type Cursor`
Cursor describes the host's list or grid cursor and visible viewport bounds.
```go
type Cursor struct {
	At, Size, Chrome, RowHeight	int
	Columns				int
	ViewTop, ViewBottom		int
	HasViewport			bool
	InHistory			bool
}
```

#### `type CustomIntent`
CustomIntent wraps a caller-defined intent value so Spec.Do handles it inside Host.Do's Refresh -> Spec.Do -> Refresh -> settle lifecycle.
```go
type CustomIntent struct {
	Value any
}
```

#### `type Effect`
Effect is a side-effect returned by Spec.Do and forwarded out of Host.Do.
```go
type Effect any
```

#### `type Facts`
Facts describes the host's current cursor, viewport, and focused line index.
```go
type Facts struct {
	Cursor		Cursor
	Line		int
	HasFocused	bool
}
```

#### `type Host`
Host holds the strictly encapsulated runtime state of one declarative page.
```go
type Host struct {
	// contains filtered or unexported fields
}
```
- `func New(spec Spec) *Host` — New compiles the view record in spec and initializes a Host. A malformed view record panics immediately so page tests catch view defects.
- `func (h *Host) Area(canvas string) (at value.Rect, ok bool)` — Area returns the laid-out rectangle of a named canvas at the size of the last Settle.
- `func (h *Host) At() int` — At returns the index of the focused row among the currently listed rows.
- `func (h *Host) Current() (int, bool)` — Current returns the index of the focused line among the lines of the last Reading.
- `func (h *Host) Do(in Intent, s Snapshot) []Effect` — Do runs Refresh -> Spec.Do -> built-in navigation (if unhandled) -> Refresh -> settle.
- `func (h *Host) Draw(c Canvas, s Snapshot)` — Draw lays out, paints, blits, registers hit zones, and invokes custom painters on c.
- `func (h *Host) Facts(s Snapshot) Facts` — Facts reports the current cursor, viewport bounds, and focused line index.
- `func (h *Host) Focus(key string) bool` — Focus moves the cursor to the line with Key == key, reporting whether it is currently listed.
- `func (h *Host) Folded() (out []string)` — Folded returns the sorted list of toggled fold keys.
- `func (h *Host) Keep(s Snapshot, own ...value.Field) value.Fields` — Keep encodes the cursor position, folded keys, and caller-supplied fields for session persistence.
- `func (h *Host) Listed() []int` — Listed returns the Reading.Lines indices of every currently listed row, whether visible or scrolled out.
- `func (h *Host) Open(key string) bool` — Open reports whether children under key are currently shown.
- `func (h *Host) Place(s Snapshot) presenter.Kept` — Place captures the current cursor key, index, and top scroll offset for persistence.
- `func (h *Host) Refresh(s Snapshot)` — Refresh re-reads the page when Stamp changed (or when Stamp is nil).
- `func (h *Host) Reset()` — Reset returns the cursor to the first line while preserving folded state.
- `func (h *Host) Resume(raw json.RawMessage, s Snapshot)` — Resume restores cursor position and folded state from JSON produced by Keep.
- `func (h *Host) Return(to presenter.Kept, s Snapshot)` — Return restores a previously captured cursor position.
- `func (h *Host) ScrollTop(top int)` — ScrollTop positions the first visible row directly (used by line-viewport hosts).
- `func (h *Host) Select(row int)` — Select moves the cursor to listed row index row.
- `func (h *Host) SetOpen(key string, open bool)` — SetOpen sets whether children under key are shown.
- `func (h *Host) Show(key, inside string, s Snapshot)` — Show refreshes the page with the cursor on key. If key is not listed, it opens inside and tries again.
- `func (h *Host) Size() (w, hi int)` — Size returns the width and height from the last Settle or initial Draw.
- `func (h *Host) WakeAt() time.Time` — WakeAt returns the next scheduled self-refresh timestamp from the last Reading.

#### `type Intent`
Intent is an input delivered to Host.Do.
```go
type Intent interface {
	// contains filtered or unexported methods
}
```

#### `type JumpRoot`
JumpRoot steps across section or root boundaries by Delta steps.
```go
type JumpRoot struct {
	Delta int
}
```

#### `type Line`
Line is one row of a page. Its Key distinguishes it from the others and stays the same after an update.
```go
type Line struct {
	Key	string
	HitID	string
	Section	string
	Heading	bool
	Height	int
	Under	int
	Pinned	bool

	Above, Below	int
	Active		func() int
	Caret		*int
	Values		func() []value.Field
}
```

#### `type Painter`
Painter draws a named canvas region that Go renders directly inside a declarative view.
```go
type Painter func(Place)
```

#### `type Place`
Place is the geometry, styling, and row context passed to a Painter. Line is -1 outside the list, and Back is the background color painted behind Clip.
```go
type Place struct {
	Canvas		Canvas
	Snapshot	Snapshot
	Rect		screen.Rect
	Clip		screen.Rect
	Line		int
	Focused		bool
	Active		bool
	Back		vt.Color
	Fore		vt.Color
	Attrs		vt.Attr
}
```

#### `type Reading`
Reading is what a page has to show. Values is asked for each frame, since relative timestamps such as "3m ago" can change with time alone.
```go
type Reading struct {
	Values	func() []value.Field
	Lines	[]Line
	Away	bool
	Pins	int
	Wake	time.Time
}
```

#### `type Select`
Select moves the cursor to row Index.
```go
type Select struct {
	Index int
}
```

#### `type Settle`
Settle reports the available viewport size and Vim-style scrolloff margin.
```go
type Settle struct {
	W, H		int
	Covered		bool
	Scrolloff	int
}
```

#### `type Snapshot`
Snapshot is the read-only environment passed to Host during Refresh, Do, Facts, Draw, and cursor persistence. A nil Snapshot is valid and leaves scroll-past-end unchanged.
```go
type Snapshot interface {
	ScrollPastEnd() bool
}
```

#### `type Spec`
Spec configures one declarative Host.
```go
type Spec struct {
	View	[]byte
	Arrange	Arrange

	HeadingLines, Gap	int
	Sticky			bool
	Outline			presenter.OutlineRules
	MinW, MinH		int
	Chrome			int
	Tall			bool
	Margin			bool
	Stays			bool

	Stamp	func(Snapshot) string
	Read	func(Snapshot) Reading

	Do		func(Intent, Snapshot) ([]Effect, bool)
	Painters	map[string]Painter
	Moved		func()
	Scope		string
}
```

#### `type StaticSnapshot`
StaticSnapshot is a simple Snapshot value with a fixed scroll-past-end preference.
```go
type StaticSnapshot struct {
	PastEnd bool
}
```
- `func (s StaticSnapshot) ScrollPastEnd() bool` — ScrollPastEnd reports whether lists should scroll past the last row up to scrolloff.

#### `type Wheel`
Wheel reports a mouse-wheel scroll over the page (negative = up, positive = down).
```go
type Wheel struct {
	Delta	int
	Kind	string
	ID	string
	X, Y	int
}
```

#### `type Word`
Word is a styled span in a multi-color text run.
```go
type Word struct {
	Text, Tone, Weight	string
	Bold, Cut		bool
}
```


## `ofam.dev/o-tui/input` (`package input`)

Package input is a reusable text-entry dialog with scrollable context (title, body, hint) above a divider and a wrapped multi-line Vim/Readline editor with inline pill support.

### Constants
```go
const (
	ExpandInsert	= composer.ExpandInsert	// stay 1 line in normal mode; expand in insert mode as text grows (default)
	ExpandFocus	= composer.ExpandFocus	// expand when focused (normal or insert) as text grows
	ExpandAlways	= composer.ExpandAlways	// expand whenever content spans multiple lines (still 1 line if single-line/empty)
)
```

### Types
#### `type Cancelled`
Cancelled is emitted when the user cancels the dialog.
```go
type Cancelled struct {
	Text string
}
```

#### `type Dialog`
Dialog holds the private state of a text-entry prompt dialog.
```go
type Dialog struct {
	// contains filtered or unexported fields
}
```
- `func New(ask Prompt) *Dialog` — New creates a Dialog starting in insert mode with ask.Text loaded.
- `func (d *Dialog) Caret() int` — Caret returns the current rune offset of the cursor.
- `func (d *Dialog) CaretMotion(key string, count int) (consumed, enterInsert bool)` — CaretMotion executes a Vim normal-mode motion or edit and switches to insert mode when requested.
- `func (d *Dialog) Command(name string) Event` — Command handles one named command ("normal", "newline", "space", "submit", "cancel").
- `func (d *Dialog) Cursor() host.Cursor` — Cursor describes the scrollable context cursor when in normal mode (zero when editing).
- `func (d *Dialog) Draw(s *screen.Screen, box screen.Rect, pal screen.Palette, opts Options)` — Draw paints the input dialog inside box on s using pal and opts.
- `func (d *Dialog) Edit(op string) bool` — Edit applies a readline editing operation (e.g. "start", "end", "kill-start", "newline").
- `func (d *Dialog) Editing() bool` — Editing reports whether the dialog is currently in insert mode.
- `func (d *Dialog) EditorHeight(width, maxH int, opts Options) int` — EditorHeight returns how many terminal rows the editor box occupies for width columns within at most maxH available rows.
- `func (d *Dialog) InsertText(s string)` — InsertText inserts s at the current cursor position.
- `func (d *Dialog) Len() int` — Len returns the buffer length in runes.
- `func (d *Dialog) ReplaceBeforeCaret(back int, text string)` — ReplaceBeforeCaret atomically replaces back runes before the cursor with text.
- `func (d *Dialog) Select(index int)` — Select scrolls the context section to line index.
- `func (d *Dialog) Settle(w, h int, visualLines bool)` — Settle updates layout dimensions and visual-line wrapping, clamping context scroll.
- `func (d *Dialog) Text() string` — Text returns the verbatim underlying text buffer content.
- `func (d *Dialog) TextAroundCaret() (before, after string)` — TextAroundCaret returns the text strictly before and after the current cursor position.
- `func (d *Dialog) Title() string` — Title returns the prompt's title.
- `func (d *Dialog) Top() int` — Top returns the first visible line index of the context section.
- `func (d *Dialog) Type(r rune)` — Type inserts a single rune at the current cursor position.

#### `type Event`
Event is an outcome returned by Dialog.Command.
```go
type Event interface {
	// contains filtered or unexported methods
}
```

#### `type KeyBinding`
KeyBinding describes one default dialog key binding.
```go
type KeyBinding struct {
	Key	string
	Mode	string
	When	string
	Command	string
	Caret	string
}
```
- `func DefaultKeys() []KeyBinding` — DefaultKeys returns the standard input dialog key bindings (insert + normal mode + paste enter).

#### `type Options`
Options configures frame-level editor rendering and opt-out behaviors.
```go
type Options struct {
	CompactFields	bool
	VisualLines	bool
	Pills		composer.Pills
}
```
- `func DefaultOptions() Options` — DefaultOptions returns Options with compact fields, visual lines, and file pills enabled.

#### `type Prompt`
Prompt configures the dialog's title, supporting context, initial text, and expansion mode.
```go
type Prompt struct {
	Title		string
	Body		string
	Hint		string
	Text		string
	Placeholder	string
	ExpandMode	string
}
```

#### `type Submitted`
Submitted is emitted when the user submits the dialog text.
```go
type Submitted struct {
	Text string
}
```


## `ofam.dev/o-tui/key` (`package key`)

### Constants
```go
const (
	KeyboardProtocolEnable	= "\x1b[>4;2m\x1b[>1u"
	KeyboardProtocolDisable	= "\x1b[<u\x1b[>4;0m"
)
const PasteText = "paste_text"
```

### Types
#### `type Decoder`
Decoder reads the input of a terminal and keeps the text of a paste apart from the keys. One paste can take many reads.
```go
type Decoder struct {
	// contains filtered or unexported fields
}
```
- `func (d *Decoder) Decode(data []byte, silent time.Duration) []Key` — Decode returns the keys in data, which the terminal sent after it was silent for a time.

#### `type Key`
Key is an immutable decoded terminal key or mouse event.
```go
type Key struct {
	Name	string
	Rune	rune
	Raw	[]byte
	Mouse	MouseEvent
}
```
- `func DecodeKeys(buf []byte) []Key` — DecodeKeys parses a raw terminal read buffer into zero or more Key events. Preserves exact raw bytes so terminal passthrough mode forwards sequences verbatim.
- `func MouseClick(x, y int) Key` — MouseClick builds a left-click Key event at 0-based cell coordinates (x, y).
- `func MouseWheel(x, y int, up bool) Key` — MouseWheel builds a mouse wheel scroll Key event at 0-based cell coordinates (x, y).
- `func ParseKey(token string) (Key, error)` — ParseKey converts a single canonical key token (e.g.
- `func ParseKeySequence(tokens []string, text string) ([]Key, error)` — ParseKeySequence converts optional literal text (typed verbatim) followed by named key tokens (each token may contain space-separated chords like "g 3" or "j j enter") into a sl...
- `func Typed(k Key) Key` — Typed returns k as typed text sees it: shift+space counts as a space rune even when the terminal decoded it with Rune == 0.
- `func (k Key) IsMouse() bool` — IsMouse reports whether k is a decoded mouse event.
- `func (k Key) LegacyRaw() []byte` — LegacyRaw returns bytes suitable for forwarding to a child PTY running in legacy keyboard mode (Kitty level 0).
- `func (k Key) NewLine() bool` — NewLine reports whether k is enter with a modifier: a new line in programs that can tell it from enter alone.
- `func (k Key) Pressed() (name string, char rune)` — Pressed is the name of the key and the character that it types, or 0.
- `func (k Key) RawFor(p Protocol) []byte` — RawFor returns the bytes that a terminal would send for the key to a program that asked for p. It is nil if the program must not see the key.

#### `type MouseEvent`
MouseEvent is an immutable decoded terminal mouse event in 0-based cell coordinates.
```go
type MouseEvent struct {
	Kind	MouseKind
	Button	int
	X	int
	Y	int
	Shift	bool
	Alt	bool
	Ctrl	bool
}
```

#### `type MouseKind`
MouseKind identifies the type of terminal mouse event decoded from SGR/X10 input.
```go
type MouseKind uint8
```

#### `type Protocol`
Protocol is the form in which a program asked for its keys: flags of the kitty keyboard protocol, or else a level of xterm's modifyOtherKeys.
```go
type Protocol struct {
	Kitty	int
	Modify	int
}
```


## `ofam.dev/o-tui/keymap` (`package keymap`)

Package keymap implements data-driven modal key resolution (major modes, stackable minor modes, multi-key chords, `when` guards, ContextChain priority) and keyspace gap/clash an...

### Functions
- `func CanMeet(a, b Binding) bool` — CanMeet reports whether some state of the app makes both bindings apply. For each pair of `||` branches it builds the state that both ask for and lets EvalWhen judge it.
- `func CompactKey(key string) string` — CompactKey formats a key sequence for tight pills (`ctrl+m` -> `^m`, `ctrl+a d` -> `^a d`). Non-letter ctrl keys (such as `ctrl+right`) and other modifiers are preserved verbatim.
- `func EvalWhen(expr string, f Facts) bool` — EvalWhen evaluates a boolean expression of `||` / `&&` clauses against Facts.
- `func EvalWhenSource(expr string, f FactSource) bool` — EvalWhenSource evaluates a `when` guard expression against any FactSource.
- `func IsPageMinorMode(mode string) bool` — IsPageMinorMode reports whether mode is a per-page or sub-page minor mode (`minor.page.<pageId>` or `minor.page.<pageId>.<region>`), distinct from the `minor.page` noun minor mo...
- `func IsPageScopedWhen(expr string) bool` — IsPageScopedWhen reports whether a When expression constrains the active page or tab.
- `func IsSubPageMinorMode(mode string) bool` — IsSubPageMinorMode reports whether mode is a focused sub-region minor mode beneath a page (`minor.page.<pageId>.<region>`, 4+ dot segments).
- `func PageMinorModeOwner(mode string) (pageID string, ok bool)` — PageMinorModeOwner returns the owning page ID for both page-wide (`minor.page.<pageId>`) and sub-page (`minor.page.<pageId>.<region>`) minor modes.
- `func ScopeLabel(s Scope) string` — ScopeLabel returns the human-readable name for a ContextChain ring.
- `func ShadowsCleanly(a, b Binding) bool` — ShadowsCleanly reports whether a and b sit at strictly different ContextChain precedence tiers so one deterministically shadows the other as intentional fallback rather than an ...
- `func ToolRemaps(toolMode string, stored, toolBindings []Binding) map[string]string` — ToolRemaps returns the keys that stored bindings of toolMode assign to actions of a tool where the tool itself declares different keys.

### Types
#### `type Binding`
Binding maps a key sequence in a major or minor mode (optionally guarded by a `when` expression over Facts) to an action ID and optional static arguments.
```go
type Binding struct {
	ID		string		`json:"id,omitempty"`
	Key		string		`json:"key"`
	Mode		string		`json:"mode,omitempty"`
	Action		string		`json:"action"`
	Label		string		`json:"label,omitempty"`
	When		string		`json:"when,omitempty"`
	Priority	int		`json:"priority,omitempty"`
	Args		map[string]any	`json:"args,omitempty"`
}
```

#### `type FactSource`
FactSource is the read-only UI context read by EvalWhenSource and Resolver.
```go
type FactSource interface {
	FactMajorMode() string
	FactMinorModes() []string
	FactPage() string
	FactFlag(name string) bool
	FactString(name string) string
	FactHasProp(name string) bool
	FactIsZero() bool
}
```

#### `type Facts`
Facts holds read-only UI context evaluated by Binding `when` predicates.
```go
type Facts struct {
	MajorMode		string			`json:"majorMode,omitempty"`
	MinorModes		[]string		`json:"minorModes,omitempty"`
	Page			string			`json:"page,omitempty"`
	FocusedProps		[]string		`json:"focusedProps,omitempty"`
	FocusedPropTypes	[]string		`json:"focusedPropTypes,omitempty"`
	Flags			map[string]bool		`json:"flags,omitempty"`
	Strings			map[string]string	`json:"strings,omitempty"`
}
```
- `func (f Facts) FactFlag(name string) bool`
- `func (f Facts) FactHasProp(name string) bool`
- `func (f Facts) FactHasPropType(propType string) bool`
- `func (f Facts) FactIsZero() bool`
- `func (f Facts) FactMajorMode() string`
- `func (f Facts) FactMinorModes() []string`
- `func (f Facts) FactPage() string`
- `func (f Facts) FactString(name string) string`
- `func (f Facts) Flag(name string) bool` — Flag returns a boolean fact by name.
- `func (f Facts) String(name string) string` — String returns a string fact by name (handling "page" and "majorMode" directly).

#### `type GapOptions`
GapOptions configures shell-reserved keys, prefixes, and mode rules for AnalyzeGaps.
```go
type GapOptions struct {
	ShellGlobalKeys		[]string
	ShellGlobalPrefixes	[]string
	ShellPrefixSubkeys	map[string][]string
	ExcludeVTCtrlAliases	bool
	MaxFunctionKey		int
	LivePaneMode		string
}
```

#### `type GapReport`
GapReport summarizes a live normal-mode keyspace: reserved globals, open key budget, minor-mode encroachments on globals, and chord prefix occlusions.
```go
type GapReport struct {
	GlobalReserved		[]string		`json:"globalReserved"`
	GlobalPrefixes		[]string		`json:"globalPrefixes"`
	OpenLower		[]string		`json:"openLower"`
	MinorOnlyLower		[]string		`json:"minorOnlyLower"`
	OpenUpper		[]string		`json:"openUpper"`
	MinorOnlyUpper		[]string		`json:"minorOnlyUpper"`
	OpenSymbols		[]string		`json:"openSymbols"`
	OpenCtrl		[]string		`json:"openCtrl"`
	OpenAlt			[]string		`json:"openAlt"`
	OpenFunction		[]string		`json:"openFunction"`
	PrefixBudgets		[]PrefixBudget		`json:"prefixBudgets"`
	MinorEncroachments	[]MinorEncroachment	`json:"minorEncroachments"`
	PrefixOcclusions	[]PrefixOcclusion	`json:"prefixOcclusions"`
}
```
- `func AnalyzeGaps(bindings []Binding, opts GapOptions) GapReport` — AnalyzeGaps inspects bindings and computes reserved globals, open key budget, minor-mode encroachments, and chord prefix occlusions.

#### `type MatchResult`
MatchResult describes the result of feeding one terminal key into a Resolver.
```go
type MatchResult struct {
	Matched		bool
	Pending		bool
	Cancelled	bool
	Binding		Binding
	Sequence	string
}
```

#### `type MinorEncroachment`
MinorEncroachment records a minor-mode binding that shadows a global key or prefix.
```go
type MinorEncroachment struct {
	Mode		string	`json:"mode"`
	Key		string	`json:"key"`
	Action		string	`json:"action"`
	Conflicts	string	`json:"conflicts"`
}
```

#### `type Override`
Override adjusts or disables a default binding by ID, or adds a custom user binding.
```go
type Override struct {
	Binding
	Disabled	bool	`json:"disabled,omitempty"`
	Builtin		bool	`json:"builtin,omitempty"`
}
```

#### `type PrefixBudget`
PrefixBudget reports saturation and free 2nd-key slots under one chord prefix.
```go
type PrefixBudget struct {
	Prefix		string		`json:"prefix"`
	UsedCount	int		`json:"usedCount"`
	FreeLower	[]string	`json:"freeLower"`
	FreeUpper	[]string	`json:"freeUpper"`
	FreeDigits	[]string	`json:"freeDigits"`
}
```

#### `type PrefixOcclusion`
PrefixOcclusion records a shorter binding occluded by a longer chord in a co-occurring mode.
```go
type PrefixOcclusion struct {
	ShortKey	string	`json:"shortKey"`
	ShortAction	string	`json:"shortAction"`
	ShortMode	string	`json:"shortMode"`
	LongKey		string	`json:"longKey"`
	LongAction	string	`json:"longAction"`
	LongMode	string	`json:"longMode"`
}
```

#### `type PropTypeFactSource`
PropTypeFactSource is an optional extension of FactSource for evaluating `hasPropType:<type>` predicates without breaking existing FactSource implementations.
```go
type PropTypeFactSource interface {
	FactHasPropType(propType string) bool
}
```

#### `type Resolver`
Resolver evaluates Vim major modes, stackable minor modes, and multi-key chords. Strictly encapsulated: zero exported fields.
```go
type Resolver struct {
	// contains filtered or unexported fields
}
```
- `func NewResolver(defaults []Binding, overrides []Override) *Resolver` — NewResolver constructs a Resolver from default bindings and optional overrides.
- `func (r *Resolver) ActiveBindings(f Facts) []Binding` — ActiveBindings returns every winning binding eligible under f, ordered by ContextChain rank.
- `func (r *Resolver) ActiveBindingsSource(f FactSource) []Binding` — ActiveBindingsSource returns every winning binding eligible under f, ordered by ContextChain rank.
- `func (r *Resolver) AllBindings() []Binding` — AllBindings returns a snapshot copy of all loaded bindings.
- `func (r *Resolver) CompactKey(key string) string` — CompactKey formats a key sequence for compact UI pills (`ctrl+m` -> `^m`).
- `func (r *Resolver) Feed(keyName string, f Facts) MatchResult` — Feed feeds a canonical key name into the chord state machine under f.
- `func (r *Resolver) FeedSource(keyName string, f FactSource) MatchResult` — FeedSource feeds a canonical key name into the chord state machine against any FactSource.
- `func (r *Resolver) HasCustomMatch(keyName string, f Facts) bool` — HasCustomMatch reports whether keyName (alone or extending a pending chord) matches an active user-defined (non-builtin) binding for f.
- `func (r *Resolver) HasCustomMatchSource(keyName string, f FactSource) bool` — HasCustomMatchSource reports whether keyName matches an active non-builtin binding for f.
- `func (r *Resolver) KeyFor(action, mode string, f Facts) string` — KeyFor returns the live configured key for action in mode (`""` = f.MajorMode or "normal"), preferring enabled user overrides and primary (arg-less) bindings.
- `func (r *Resolver) KeyForSource(action, mode string, f FactSource) string` — KeyForSource returns the live configured key for action in mode against any FactSource.
- `func (r *Resolver) Match(k okey.Key, f Facts) MatchResult` — Match feeds one terminal key into the chord state machine under f.
- `func (r *Resolver) Pending() string` — Pending returns the active multi-key chord prefix, or empty when idle.
- `func (r *Resolver) PendingBindings(prefix string, f Facts) []Binding` — PendingBindings returns the deduplicated, precedence-sorted list of active multi-key bindings continuing prefix (or r.Pending() when prefix is empty).
- `func (r *Resolver) PendingBindingsSource(prefix string, f FactSource) []Binding` — PendingBindingsSource returns the deduplicated, precedence-sorted list of active multi-key bindings continuing prefix (or r.Pending() when prefix is empty).
- `func (r *Resolver) Reload(defaults []Binding, overrides []Override)` — Reload replaces the Resolver's binding table atomically while preserving any in-progress multi-key chord prefix across background refreshes.
- `func (r *Resolver) Reset()` — Reset clears any in-progress multi-key chord prefix.
- `func (r *Resolver) ResetPending()` — ResetPending clears any in-progress multi-key chord prefix.

#### `type Scope`
Scope is one ring of the ContextChain, ordered from most specific outward: this record -> related -> this page -> global -> other.
```go
type Scope int
```
- `func BindingScope(b Binding) Scope` — BindingScope classifies a Binding into its ContextChain ring.

#### `type ToolClash`
ToolClash describes one non-blocking keybinding conflict for a tool minor mode.
```go
type ToolClash struct {
	Mode, Key, Action, Conflicts, Suggested string
}
```
- `func AnalyzeToolClashes(toolMode string, existing, toolBindings []Binding, remapped map[string]string, opts GapOptions) []ToolClash` — AnalyzeToolClashes runs AnalyzeGaps against existing bindings plus toolBindings normalized into toolMode (applying remapped overrides) and returns conflicts with suggested open ...


## `ofam.dev/o-tui/markdown` (`package markdown`)

Package markdown parses Markdown documents into typed block components and inline spans.

### Functions
- `func CarryPills(lines [][]Span, carry func([]string) []string) [][]Span` — CarryPills transforms flattened span texts across wrapped lines using carry (for example, to close and re-open inline pill markers across line breaks).
- `func FirstURL(text string) string` — FirstURL returns the first link target (Markdown [label](target) or bare http(s)/file URL) in text, trimming trailing punctuation on bare URLs.
- `func HeadingLine(trim string) (int, string, bool)` — HeadingLine parses an ATX heading line (# to ###### followed by whitespace).
- `func PlainText(spans []Span) string` — PlainText joins the text of spans.
- `func SpreadSpans(spans []Span, lines []string) [][]Span` — SpreadSpans distributes inline spans across wrapped lines in character order.
- `func Unmarked(text string) string` — Unmarked strips inline Markdown syntax from text.

### Types
#### `type Align`
Align is the horizontal alignment of a Markdown table column.
```go
type Align int
```

#### `type Blank`
```go
type Blank struct {
}
```
- `func (Blank) Kind() BlockKind`

#### `type Block`
Block is one typed Markdown block component.
```go
type Block interface{ Kind() BlockKind }
```
- `func Parse(md string) []Block` — Parse parses Markdown text into typed block components while preserving 0-based line indices.

#### `type BlockKind`
BlockKind identifies a parsed Markdown block component.
```go
type BlockKind int
```

#### `type Blockquote`
```go
type Blockquote struct {
	Lines []string
}
```
- `func (Blockquote) Kind() BlockKind`

#### `type Callout`
```go
type Callout struct {
	CalloutKind, Title	string
	Lines			[]string
}
```
- `func (Callout) Kind() BlockKind`

#### `type Checklist`
```go
type Checklist struct {
	Items []ChecklistItem
}
```
- `func (Checklist) Kind() BlockKind`

#### `type ChecklistItem`
```go
type ChecklistItem struct {
	Checked	bool
	LineIdx	int
	Indent	int
	Text	string
	Spans	[]Span
}
```
- `func CheckLine(line string, idx int) (ChecklistItem, bool)` — CheckLine parses a task-list item (- [ ] / - [x] / * [ ] / * [x]) preserving its 0-based index.
- `func Checks(md string) []ChecklistItem` — Checks lists the checkboxes of a text.

#### `type CodeBlock`
```go
type CodeBlock struct {
	Lang	string
	Lines	[]string
}
```
- `func (CodeBlock) Kind() BlockKind`

#### `type Divider`
```go
type Divider struct {
}
```
- `func (Divider) Kind() BlockKind`

#### `type Fence`
Fence follows the code fences of a text line by line, as Parse does.
```go
type Fence struct {
	// contains filtered or unexported fields
}
```
- `func (f *Fence) Next(trim string) (mark, code bool)` — Next says of a trimmed line whether it opens or closes a fence, and whether it is code.

#### `type FileBlock`
```go
type FileBlock struct {
	Raw string
}
```
- `func (FileBlock) Kind() BlockKind`

#### `type Heading`
```go
type Heading struct {
	Level	int
	Text	string
	Spans	[]Span
}
```
- `func (Heading) Kind() BlockKind`

#### `type List`
```go
type List struct {
	Ordered	bool
	Items	[]ListItem
}
```
- `func (List) Kind() BlockKind`

#### `type ListItem`
```go
type ListItem struct {
	Ordered	bool
	Number	int
	Indent	int
	Text	string
	Spans	[]Span
}
```

#### `type Paragraph`
```go
type Paragraph struct {
	Lines []string
}
```
- `func (Paragraph) Kind() BlockKind`

#### `type Span`
Span is a styled run of text on a line: "", "bold", "italic", "code", "link", or a tone name.
```go
type Span struct {
	Text, Look, URI string
}
```
- `func Inline(s string) []Span` — Inline splits a line into **bold**, *italic*, `code`, [label](url), bare URLs, and inline <tag ...>...</tag> markers while keeping inner styling intact.

#### `type Table`
```go
type Table struct {
	Headers		[][]Span
	Aligns		[]Align
	Rows		[][][]Span
	HasHeader	bool
}
```
- `func (Table) Kind() BlockKind`

#### `type XMLBlock`
```go
type XMLBlock struct {
	Tag	string
	Attrs	string
	Blocks	[]Block
}
```
- `func (XMLBlock) Kind() BlockKind`


## `ofam.dev/o-tui/motion` (`package motion`)

Package motion computes where a motion lands. It knows no page and changes nothing.

### Functions
- `func CaretKey(unit string, step int, firstNonBlank bool) string` — CaretKey is the key that moves a caret like the unit does, or "" if none does.
- `func Clamp(at, size int) int` — Clamp is the place nearest to at among size places, and 0 if there is none.

### Types
#### `type Grid`
Grid is a cursor among size places, which stand in rows of cols places.
```go
type Grid struct {
	// contains filtered or unexported fields
}
```
- `func NewGrid(at, size, rows, cols int) Grid` — NewGrid places the cursor inside the grid. rows is how many rows are in sight.
- `func (g Grid) At() int`
- `func (g Grid) AtColumnEdge(step int) bool` — AtColumnEdge is whether the row ends here in the direction of step: left is below 0.
- `func (g Grid) AtRowEdge(step int) bool` — AtRowEdge is whether no row follows in the direction of step: up is below 0, down is above.
- `func (g Grid) Down(step int) int` — Down is the place that many rows further down in the same column.
- `func (g Grid) To(unit string, step int) int` — To is where the unit of a motion leads. It can lie outside of the grid; an unknown unit stays where it is.
- `func (g Grid) WithView(top, bottom int) Grid` — WithView is the grid with the first and the last place that are in sight.


## `ofam.dev/o-tui/nearest` (`package nearest`)

Package nearest finds the names that are closest to a mistyped one, for error messages.

### Functions
- `func Possible(name string, names []string) string` — Possible is the end of an error message: what there is, the closest names first.


## `ofam.dev/o-tui/notice` (`package notice`)

Package notice renders reusable top flash banners for forms, dropdowns, and pickers.

### Constants
```go
const (
	ToneRose	= "rose"
	ToneAmber	= "amber"
	ToneCyan	= "cyan"
	ToneEmerald	= "emerald"
)
```

### Functions
- `func Draw(sc *screen.Screen, x, y, w int, msg, tone string, pal screen.Palette) int` — Draw paints a 1-row high-contrast flash banner at (x, y) and returns the next Y coordinate.
- `func Height(msg string) int` — Height reports how many terminal rows a notice banner occupies (0 or 1).
- `func Text(msg, tone string) string` — Text formats msg with a tone-matched icon prefix, or returns "" when empty.


## `ofam.dev/o-tui/pill` (`package pill`)

Package pill renders reusable terminal pills, chips, strips, wrapped pill grids, and zero-width inline pill spans with clickable screen.HitZone emission and strict pal.Focus exc...

### Functions
- `func AccentColors(pal screen.Palette) (fg, bg vt.Color)` — AccentColors returns a high-contrast semantic pill foreground and background pair that never collides with pal.Focus or pal.FocusBg.
- `func CarryInline(lines []string) []string` — CarryInline closes any inline pill left open at the end of a wrapped line and re-opens it at the beginning of the next line so each line can be painted independently.
- `func Draw(s *screen.Screen, x, y, maxX int, p Pill, st Style, pal screen.Palette) int` — Draw paints a single pill at (x, y) within [x, maxX), registers p.Hit when p.Hit.Kind != "", and returns the column immediately after the painted pill (or x if nothing was drawn).
- `func DrawInline(scr *screen.Screen, x, y, w int, line string, look InlineLook, pal screen.Palette) int` — DrawInline paints a line encoded with EncodeInline inside [x, x+w), emitting hit zones for resolved pills, and returns the ending column.
- `func DrawStrip(s *screen.Screen, x, y, maxW int, pills []Pill, st Style, opts StripOptions, pal screen.Palette) (endX int, drawn int)` — DrawStrip paints a single-row horizontal strip of pills inside [x, x+maxW), keeping opts.FocusIdx in view, drawing left/right overflow indicators, and registering hit zones for ...
- `func DrawWrapped(s *screen.Screen, area screen.Rect, pills []Pill, st Style, pal screen.Palette) (rows int, drawn int)` — DrawWrapped paints pills wrapped across multiple rows inside area, registering a screen.HitZone for each rendered pill.
- `func EncodeInline(index int, alt bool, label string) string` — EncodeInline wraps label in zero-width inline markers tagged with index (>= 0). When alt is true, the alternate (e.g. file attachment) marker is emitted instead of an index.
- `func FormatText(p Pill, st Style) string` — FormatText builds the visible text string of p under st, applying MaxWidth truncation, icon prefixing, brackets, and horizontal padding.
- `func HasInline(line string) bool` — HasInline reports whether line contains any encoded inline pill markers.
- `func Measure(p Pill, st Style) int` — Measure returns the terminal cell width of p rendered under st.
- `func MeasureStrip(pills []Pill, maxW int, st Style, opts StripOptions) (width, start, end int, suffix string)` — MeasureStrip computes the horizontal window [start, end) of pills that fits within maxW, preserving opts.FocusIdx when set, along with the exact cell width and overflow suffix.
- `func MeasureWrapped(pills []Pill, width int, st Style) int` — MeasureWrapped reports how many vertical rows pills need when wrapped across width columns.
- `func NonFocusColor(preferred, fallback vt.Color, pal screen.Palette) vt.Color` — NonFocusColor returns preferred when it is set and distinct from pal.Focus and pal.FocusBg; otherwise it falls back to fallback or another safe palette color.
- `func ResolveColors(p Pill, st Style, pal screen.Palette) (fg, bg vt.Color, attrs vt.Attr)` — ResolveColors computes the foreground, background, and text attributes for p under st and pal. pal.Focus is used exclusively when p.Focused is true.
- `func ShortFileName(base string) string` — ShortFileName strips a leading YYYYMMDD-HHMMSS-<8hex>- timestamp (if present) and shortens long file basenames while preserving their extension.
- `func SingleCellGlyph(raw string) rune` — SingleCellGlyph normalizes raw to a single-cell rune (or '•' if wide, ' ' if empty).
- `func StripFileStamp(base string) string` — StripFileStamp turns "20261224-165439-a1b2c3d4-diagram.png" into "diagram.png" and "clipboard-20261224-165439-a1b2c3d4.png" into "clipboard-a1b2c3d4.png".
- `func StripInline(line string) string` — StripInline removes all zero-width inline pill marker runes from line.

### Types
#### `type FileToken`
FileToken describes one whitespace-delimited @/path or @~/path file attachment mention in text. Start and End are byte offsets into text.
```go
type FileToken struct {
	Start, End	int
	Path, Label	string
}
```
- `func FindFileTokens(text string) []FileToken` — FindFileTokens locates all whitespace-delimited @/<abs_path> or @~/<path> tokens in text.

#### `type InlineLook`
InlineLook configures how DrawInline paints plain text and embedded inline pills.
```go
type InlineLook struct {
	FG, BG	vt.Color
	Attrs	vt.Attr
	Cut	bool

	Plain	func(x, y, w int, text string) int

	Resolve	func(index int, alt bool, label string, pal screen.Palette) (fg, bg vt.Color, attrs vt.Attr, hit screen.HitZone)
}
```

#### `type Mark`
Mark is one single-cell mark of a MarkLine.
```go
type Mark struct {
	Key	string
	Glyph	string
	Color	vt.Color
	Fill	vt.Color
	Dim	bool
	Hit	screen.HitZone
}
```

#### `type MarkArea`
MarkArea is the cell area of one drawn mark.
```go
type MarkArea struct {
	Index	int
	Key	string
	Rect	screen.Rect
}
```

#### `type MarkLine`
MarkLine describes one line of marks. Marks keep the caller's order; the first one stays in sight, so put the most urgent one first.
```go
type MarkLine struct {
	Marks		[]Mark
	Gap		int
	Focused		bool
	FocusIdx	int
	Tail		string
	BG		vt.Color
	Narrow		int
	MoreHit		screen.HitZone
}
```

#### `type MarkLineResult`
MarkLineResult reports what DrawMarks drew.
```go
type MarkLineResult struct {
	Cells	int
	Rows	int
	Marks	[]MarkArea
	More	screen.Rect
	Rest	int
}
```
- `func DrawMarks(s *screen.Screen, x, y, width int, line MarkLine, pal screen.Palette) MarkLineResult` — DrawMarks paints line at (x, y) within width cells.

#### `type Pill`
Pill describes one renderable pill or chip.
```go
type Pill struct {
	Label		string
	Icon		string
	Tone		string
	FG, BG		vt.Color
	Focused		bool
	Emphasized	bool
	Muted		bool
	MaxWidth	int
	Hit		screen.HitZone
}
```

#### `type StripOptions`
StripOptions configures horizontal windowing and overflow for DrawStrip and MeasureStrip.
```go
type StripOptions struct {
	MaxItems	int
	FocusIdx	int
}
```

#### `type Style`
Style configures how Draw, DrawStrip, and DrawWrapped paint pills.
```go
type Style struct {
	Variant		Variant
	Bold		bool
	Underline	bool
	Brackets	bool
	PadX		int
	RowBG		vt.Color
	Gap		int
	LineGap		int
	AllowTruncate	bool
	OverflowFmt	string
	ScrollLeft	string
}
```

#### `type Variant`
Variant selects the visual presentation of a Pill.
```go
type Variant int
```


## `ofam.dev/o-tui/presenter` (`package presenter`)

Package presenter answers what a view asks about records and about the session, so that views never compute and never see a record.

### Constants
```go
const DefaultScrolloff = 3
```

### Functions
- `func ClampTop(top, cursor, total, visible, scrolloff int) int` — ClampTop computes the next top visible row for a fixed-height viewport using Vim scrolloff semantics: the cursor moves freely across the viewport without scrolling until its dis...
- `func ClampTopOpt(top, cursor, total, visible, scrolloff int, pastEnd bool) int` — ClampTopOpt dispatches to ClampTopPastEnd when pastEnd is true, or ClampTop otherwise.
- `func ClampTopPastEnd(top, cursor, total, visible, scrolloff int) int` — ClampTopPastEnd computes the next top visible row for a fixed-height viewport while allowing scrolling past the last row until only scrolloff rows remain above the last row.
- `func ClampVariableTop(top, cursor, total, lines, scrolloff int, height func(row int, first bool) int) int` — ClampVariableTop computes the next top visible row for a variable-height list using Vim scrolloff semantics.
- `func ClampVariableTopPastEnd(top, cursor, total, lines, scrolloff int, height func(row int, first bool) int) int` — ClampVariableTopPastEnd computes the next top visible row for a variable-height list while allowing scrolling past the last row up to the effective scrolloff boundary.
- `func EffectiveScrolloff(visible, scrolloff int) int` — EffectiveScrolloff clamps scrolloff to [0, (visible-1)/2] so tiny viewports (visible <= 2*scrolloff) keep a stable middle row without oscillation.
- `func JumpRootIndex(cur, n, delta int, isRoot func(i int) bool) int` — JumpRootIndex steps from cur across indices where isRoot(i) is true by delta steps (positive = forward, negative = backward), clamping at the first/last root found.
- `func MaxTopPastEnd(total, visible, scrolloff int) int` — MaxTopPastEnd returns the furthest allowed top index when scrolling past the end, stopping right before the last item would cross the scrolloff boundary or leave view.

### Types
#### `type Badge`
Badge is a property that stands out by its tone.
```go
type Badge struct {
	Property, Text, Tone string
}
```

#### `type CollectionPresenter`
CollectionPresenter answers for many. No method reads, writes or waits.
```go
type CollectionPresenter interface {
	LoadState() value.LoadState
	Count() int							// after filter and folds
	Window(height int) (value.ScrollWindow, []ItemPresenter)	// decorates only these rows
	Focused() (ItemPresenter, bool)
	Selected() []value.Ref
	Facts() value.Facts	// atTop, atBottom, empty, filtering, problem
	Capabilities() []value.ActionID
	State() value.RegionState	// what the host saves
	Transition(m value.UIMotion) (CollectionPresenter, []value.Op, []value.Effect)
}
```
- `func NewList(rows value.Loaded[Dataset], st value.RegionState, shape Shape) CollectionPresenter` — NewList presents rows in the order of the source.
- `func NewOutline(rows value.Loaded[Dataset], st value.RegionState, shape Shape) CollectionPresenter` — NewOutline presents rows with their parents, as far as those are open.
- `func NewSplit(left, right CollectionPresenter, st value.RegionState) CollectionPresenter` — NewSplit presents two sides. Focused stays the row of the left one, which the right one is about.
- `func NewTable(rows value.Loaded[Dataset], st value.RegionState, shape Shape) CollectionPresenter` — NewTable presents rows that State.Sort may reorder.
- `func NewTabs(st value.RegionState, parts ...Named) CollectionPresenter` — NewTabs presents one of several collections. It needs at least one.

#### `type Column`
Column is one column of a list. One without a width takes what is left, and Need is the width of the list from which it is shown.
```go
type Column struct {
	ID, Head	string
	W, Need		int
	Right		bool
	X		int
}
```

#### `type Columns`
Columns are the columns that fit, each at its place.
```go
type Columns []Column
```
- `func FitColumns(x, width int, cols []Column) Columns` — FitColumns places the columns side by side from x on.
- `func (cs Columns) Of(id string) Column` — Of finds a column. One that is not shown has width 0.

#### `type CompositePresenter`
CompositePresenter is the second face of Split and Tabs.
```go
type CompositePresenter interface {
	Parts() []PartView
	Part(name string) (CollectionPresenter, bool)
}
```

#### `type Dataset`
Dataset is what a source answers: a record list, or a model of its own. The parent of a row stands somewhere above it.
```go
type Dataset interface {
	Len() int
	Ref(i int) value.Ref
	Parent(i int) (int, bool)			// for outlines; false at a root
	Value(i int, property string) value.FieldValue	// for sort, filter and shape; formats nothing
	Item(i int) ItemPresenter			// decorates one row
}
```

#### `type FormField`
FormField is one property in a form.
```go
type FormField struct {
	View			PropertyView
	Problem			string
	Focused, Touched	bool
}
```

#### `type FormPresenter`
FormPresenter answers for a record that is being edited.
```go
type FormPresenter interface {
	Fields() []FormField
	Field(name string) (FormField, bool)
	Focused() (FormField, bool)
	Changes() []value.Field		// only what was touched; Null means cleared on purpose
	Missing() []value.Property	// required and still without a value
	Facts() value.Facts		// dirty, complete, invalid
	Capabilities() []value.ActionID
	State() value.RegionState
	Transition(m value.UIMotion) (FormPresenter, []value.Op, []value.Effect)
}
```
- `func NewForm(ref value.Ref, specs []value.Property, values []value.Field, labels map[value.Ref]string, st value.RegionState) FormPresenter` — NewForm presents the properties of a record with what State.Draft has for them.

#### `type ItemPresenter`
ItemPresenter answers everything that a view may ask about one record.
```go
type ItemPresenter interface {
	Ref() value.Ref
	Title() string
	Prop(name string) (PropertyView, bool)
	AllProperties() []PropertyView	// every one, id and dates included
	Badges() []Badge
	Facts() value.Facts	// in a collection also: focused, active, selected, begins, first, partial, depth, folded, hasChildren, lines, space
	Capabilities() []value.ActionID
}
```
- `func NewItem(rec value.Record, noun value.NounDef, labels map[value.Ref]string, can []value.ActionID) ItemPresenter` — NewItem presents one record.

#### `type Kept`
Kept is the persisted place in a list for the next run: the row by its ID, and its index for when the row is gone.
```go
type Kept struct {
	ID	string	`json:"id,omitempty"`
	At	int	`json:"at,omitempty"`
	Top	int	`json:"top,omitempty"`
}
```

#### `type List`
List tracks the cursor and scroll position of one list of rows.
```go
type List struct {
	// contains filtered or unexported fields
}
```
- `func (l List) At(n int) int` — At is the cursor's row in a list of n.
- `func (l List) Keep(n int, id func(row int) string) Kept` — Keep is the place of the cursor in a list of n rows. id may be nil for rows without one.
- `func (l *List) Move(delta, n int)` — Move moves the cursor by delta rows.
- `func (l *List) Reset()` — Reset goes back to the first row while keeping the configured scrolloff and scrollPastEnd.
- `func (l *List) Return(to Kept, n int, id func(row int) string)` — Return goes to a kept place in a list of n rows: to the row itself wherever it is now, else to the row at that number. The row stays at the same height of the screen.
- `func (l *List) ScrollHeights(n, lines int, height func(row int, first bool) int)` — ScrollHeights is SettleHeights without moving the cursor: when a list gets shorter and then grows back, the cursor is on its old row again.
- `func (l *List) ScrollHeightsWithScrolloff(n, lines, scrolloff int, height func(row int, first bool) int)` — ScrollHeightsWithScrolloff updates scrolloff and scrolls the variable-height list without modifying the stored cursor index.
- `func (l *List) ScrollPast(delta, n int)` — ScrollPast is for the wheel: with the cursor on the last row, the view goes on by delta rows. The next Settle stops it at the scrolloff margin.
- `func (l List) ScrollPastEnd() bool` — ScrollPastEnd reports whether scrolling past the last row is enabled.
- `func (l List) Scrolloff() int` — Scrolloff returns the configured scrolloff margin.
- `func (l *List) Select(i, n int)` — Select moves the cursor to row i of n, or the nearest one.
- `func (l *List) SelectTop(i, n int)` — SelectTop is Select with the row at the top of the space, as far as the end of the list and the scrolloff allow it.
- `func (l *List) SetScrollPastEnd(on bool)` — SetScrollPastEnd enables or disables scrolling past the last row up to scrolloff.
- `func (l *List) SetScrolloff(n int)` — SetScrolloff sets the Vim-style scrolloff margin (clamped >= 0; 0 opts out).
- `func (l *List) Settle(n, visible int)` — Settle fits the list to n rows with room for visible, and keeps the cursor in view (respecting the configured scrolloff and scrollPastEnd settings).
- `func (l *List) SettleHeights(n, lines int, height func(row int, first bool) int)` — SettleHeights is Settle for rows of different heights: lines is the space, and height gives the lines of a row, which can depend on whether it is the first visible one.
- `func (l *List) SettleHeightsWithScrolloff(n, lines, scrolloff int, height func(row int, first bool) int)` — SettleHeightsWithScrolloff updates scrolloff and settles the variable-height list.
- `func (l *List) SettleWithScrolloff(n, visible, scrolloff int)` — SettleWithScrolloff updates scrolloff and settles the fixed-height list.
- `func (l List) Top() int` — Top is the first visible row.
- `func (l List) ViewRange(n int) (int, int)` — ViewRange returns the inclusive [top, bottom] row indices visible in the current viewport.
- `func (l *List) WrapMove(delta, n int)` — WrapMove moves the cursor by delta rows, wrapping around [0, n-1].

#### `type Named`
Named is a collection as one side or one tab.
```go
type Named struct {
	Name, Title, Tone	string
	Of			CollectionPresenter
}
```

#### `type OutlineRules`
OutlineRules say how an outline folds.
```go
type OutlineRules struct {
	Closed	bool
	Pinned	string
}
```

#### `type PartView`
PartView is one side or one tab.
```go
type PartView struct {
	Name, Title, Tone	string
	Count			int
	Active			bool
}
```

#### `type PinnedPresenter`
PinnedPresenter is the second face of a collection of tall rows: the rows that lie over its first lines, and their numbers.
```go
type PinnedPresenter interface {
	Pinned(height int) ([]int, []ItemPresenter)
}
```

#### `type PropertyView`
PropertyView is one property, ready to draw.
```go
type PropertyView struct {
	Spec	value.Property
	Value	value.FieldValue
	Display	string
	Tone	string
	Control	string
}
```

#### `type Shape`
Shape names the properties that a collection arranges its rows by. The zero value is a plain list with one line for each row.
```go
type Shape struct {
	Find		string
	Lines		string
	Group		string
	Heading		string
	HeadingLines	int
	Gap		int
	Sticky		bool
	Scrolloff	int
	ScrollPastEnd	bool
	Outline		OutlineRules
	Tall		TallRows
}
```

#### `type TallRows`
TallRows makes a collection scroll by lines and not by rows, for rows that may be higher than the view. Above, Below, Active and Caret name properties.
```go
type TallRows struct {
	On		bool
	Above, Below	string
	Active		string
	Caret		string
	Away		bool
	Pins		int
}
```


## `ofam.dev/o-tui/reader` (`package reader`)

Package reader provides a scrollable framed document/file viewer built on ofam.dev/o-tui/markdown and ofam.dev/o-tui/screen, with plain/formatted toggling, pluggable custom form...

### Functions
- `func DetectFormat(doc Document) string` — DetectFormat infers a format label from doc.Format or doc.Path ("markdown" or "text").

### Types
#### `type Action`
Action requests a host-handled action (such as "copy_path" or "open") for Path.
```go
type Action struct {
	Name	string
	Path	string
}
```

#### `type BuiltinContent`
BuiltinContent is the default Content implementation returned by DefaultLayout.
```go
type BuiltinContent struct {
	// contains filtered or unexported fields
}
```
- `func (c BuiltinContent) Draw(scr *screen.Screen, i, x, y, w int, fg, bg vt.Color, pal screen.Palette)` — Draw paints line i into [x, x+w) on scr.
- `func (c BuiltinContent) Format() string`
- `func (c BuiltinContent) Len() int`
- `func (c BuiltinContent) Line(i int) Line`

#### `type Close`
Close requests closing the reader view.
```go
type Close struct {
}
```

#### `type Content`
Content is a laid-out scrollable line sequence rendered by View.
```go
type Content interface {
	Format() string
	Len() int
	Draw(scr *screen.Screen, i, x, y, w int, fg, bg vt.Color, pal screen.Palette)
}
```
- `func DefaultLayout(doc Document, width int, plain bool) Content` — DefaultLayout renders doc using ofam.dev/o-tui/markdown when formatted as Markdown, or wrapped plain lines when plain is true or the document is plain text.

#### `type Document`
Document is the content shown by a View. Truncated indicates the source continues beyond Text.
```go
type Document struct {
	Path		string
	Title		string
	Subtitle	string
	Format		string
	Text		string
	Truncated	bool
	TruncatedNote	string
}
```

#### `type Event`
Event is an outcome returned by View.Command.
```go
type Event interface {
	// contains filtered or unexported methods
}
```

#### `type KeyBinding`
KeyBinding describes one default normal-mode key binding for the reader.
```go
type KeyBinding struct {
	Key	string
	Mode	string
	Command	string
}
```
- `func DefaultKeys() []KeyBinding` — DefaultKeys returns the standard reader key bindings.

#### `type LayoutFunc`
LayoutFunc lays out doc for width columns, returning rendered Content. When plain is true, the formatter should show text as written.
```go
type LayoutFunc func(doc Document, width int, plain bool) Content
```

#### `type Line`
Line is one laid-out visual line produced by DefaultLayout.
```go
type Line struct {
	Text	string
	Spans	[]markdown.Span
	Tone	string
	Bold	bool
	Italic	bool
	Raised	bool
	Rule	bool
}
```

#### `type Options`
Options configures a reader View.
```go
type Options struct {
	Plain		bool
	Layout		LayoutFunc
	FooterHints	string
}
```

#### `type View`
View holds the private state of a scrollable document reader.
```go
type View struct {
	// contains filtered or unexported fields
}
```
- `func New(doc Document, opts Options) *View` — New creates a reader View for doc configured by opts.
- `func (v *View) Chosen() bool` — Chosen reports whether the user has explicitly toggled plain/formatted mode.
- `func (v *View) Command(name string) Event` — Command executes a named reader command ("close", "switch", "page_down", "page_up", "copy_path", "open").
- `func (v *View) Cursor() host.Cursor` — Cursor describes the scrollable viewport for standard list motions (j/k/G/gg/ctrl+d/ctrl+u).
- `func (v *View) Draw(scr *screen.Screen, r screen.Rect, pal screen.Palette)` — Draw paints the framed reader into r on scr using pal.
- `func (v *View) ForceRelayout()` — ForceRelayout re-runs layout at the current width (e.g. when a host style setting changed).
- `func (v *View) LineCount() int` — LineCount returns the total number of laid-out lines.
- `func (v *View) PageDown()` — PageDown advances by one viewport height minus one overlap row.
- `func (v *View) PageUp()` — PageUp moves backward by one viewport height minus one overlap row.
- `func (v *View) Plain() bool` — Plain reports whether the reader is currently showing unformatted plain text.
- `func (v *View) ScrollTo(top int)` — ScrollTo clamps and sets the top visible line index.
- `func (v *View) Select(index int)` — Select sets the top visible line index.
- `func (v *View) SetPlain(plain bool)` — SetPlain updates plain mode unless the user already toggled it explicitly.
- `func (v *View) Settle(w, h int)` — Settle updates viewport dimensions and lays out content if width changed.
- `func (v *View) Top() int` — Top returns the 0-based index of the first visible line.


## `ofam.dev/o-tui/renderer` (`package renderer`)

Package renderer turns a tree of nodes into boxes and boxes into cells, in two passes. It keeps nothing between two calls, and it does not know what a node is about.

### Functions
- `func Reuse(r Renderer)` — Reuse says that nobody looks at the last tree and the last grid of r any more, so that the next ones are made in their memory. Without it, each of them has memory of its own.

### Types
#### `type ExportFormat`
ExportFormat is what Export writes.
```go
type ExportFormat uint8
```

#### `type Hit`
Hit is what lies under a cell.
```go
type Hit struct {
	Node	value.NodeID
	Scope	value.ScopeRef
	X, Y	int
}
```

#### `type LayoutTree`
LayoutTree is every node with its place, each one behind what it lies on.
```go
type LayoutTree struct {
	// contains filtered or unexported fields
}
```
- `func (t LayoutTree) Boxes() iter.Seq[Placed]` — Boxes are all nodes that have a place, from the back to the front.
- `func (t LayoutTree) Layers() int` — Layers is how many layers there are, the page itself included.
- `func (t LayoutTree) Texts() iter.Seq[PlacedText]` — Texts are the texts that Paint draws, piece by piece.
- `func (t LayoutTree) Tones() []string` — Tones are the names of the colors that the tree needs from a theme, each once.
- `func (t LayoutTree) Viewport() value.Rect` — Viewport is the area that the tree was made for.

#### `type Placed`
Placed is a node as others see it: where it is and what it stands for.
```go
type Placed struct {
	Kind	views.NodeKind
	Rect	value.Rect
	Clip	value.Rect
	Layer	int
	Scope	value.ScopeRef
	Style	value.Style
	Canvas	string
	// contains filtered or unexported fields
}
```
- `func (p Placed) Has(trait value.TraitID) bool`
- `func (p Placed) Name() value.NodeID`

#### `type PlacedText`
PlacedText is one piece of text as it stands on the screen.
```go
type PlacedText struct {
	Rect	value.Rect
	Text	string
}
```

#### `type Renderer`
```go
type Renderer interface {
	Measure(node views.ViewNode, avail value.Size, theme value.Theme) value.Size
	Layout(root views.ViewNode, viewport value.Rect, theme value.Theme, focus value.NodeID) LayoutTree
	Paint(tree LayoutTree, region value.Rect, theme value.Theme, focus value.NodeID) value.CellGrid
	PaintLayer(tree LayoutTree, layer int, theme value.Theme, focus value.NodeID) (value.Rect, value.CellGrid)
	HitTest(tree LayoutTree, x, y int) (Hit, bool)
	Cursor(tree LayoutTree, focus value.NodeID) (value.CursorSpec, bool)
	Export(tree LayoutTree, theme value.Theme, format ExportFormat) ([]byte, error)
}
```
- `func New() Renderer` — New is a renderer. All of them are the same.


## `ofam.dev/o-tui/screen` (`package screen`)

### Constants
```go
const (
	// StarGutterWidth is the fixed left gutter on every list row: the star, or a blank,
	// then a space, so content stays aligned.
	StarGutterWidth	= 2
	StarGlyph	= "★"
)
const BigDigitsHeight = 3
```

### Functions
- `func BigDigitsWidth(s string) int` — BigDigitsWidth returns the exact terminal cell width of s rendered in 3-row half-block big digits (0 if s is empty or contains no supported glyphs).
- `func BlendColor(bg, fg vt.Color, pct int, fallback vt.Color) vt.Color` — BlendColor mixes pct% of fg onto bg when both are RGB colors, or returns fallback otherwise.
- `func Clock(t time.Time) string` — Clock shows a local time of day, or a dash for no time.
- `func Hex(s string) vt.Color` — Hex parses a "#RRGGBB" hex string into a vt.Color.
- `func Readable(c, bg vt.Color) vt.Color` — Readable moves a colour towards black or white until it stands out from bg.
- `func ResolveIndicatorColor(token string, pal Palette) vt.Color` — ResolveIndicatorColor maps a semantic color token name to a Palette RGB color. It NEVER returns pal.Focus or pal.FocusBg so keyboard focus always owns an exclusive hue.
- `func RichSpanStyle(kind RichTokenKind, baseFG vt.Color, pal Palette) (vt.Color, vt.Attr)` — RichSpanStyle returns the semantic (non-Focus) foreground color and attributes for a RichTokenKind.
- `func SegmentUnit(maxSegs, width int) (unitW int, useGap bool)` — SegmentUnit gives one cell width for every segment of a bar, so that the bars of all rows line up. maxSegs is the longest bar and width the room for it.
- `func SegmentsThatFit(width, unitW int, useGap bool) int` — SegmentsThatFit is how many segments of unitW cells go in width cells.
- `func StarredText(starred bool, baseFG vt.Color, baseAttr vt.Attr, pal Palette) (vt.Color, vt.Attr)` — StarredText highlights a starred row without using the exclusive Focus colour.
- `func StatusColor(status string, pal Palette) vt.Color` — StatusColor resolves a domain status name to its unique semantic Palette color. It NEVER returns pal.Focus or pal.FocusBg.
- `func StringWidth(s string) int` — StringWidth returns the terminal cell width of s.
- `func StripRichMarkup(s string) string` — StripRichMarkup removes explicit [[...]], **...**, and `...` delimiters for width measurement.
- `func Truncate(s string, max int) string` — Truncate cuts s to max runes and marks the cut.
- `func WindowLine(text string, cursor, width int) (string, int)` — WindowLine slices a single-line input around its cursor so long text scrolls horizontally.
- `func Wrap(text string, width int) []string` — Wrap breaks text at word boundaries, keeping its own line breaks.
- `func WrapCells(text string, cursor, width int) ([]string, int, int)` — WrapCells wraps text at word boundaries to width terminal cells, keeping every space, and returns the row and column of the cursor, a rune index, in the result.
- `func WrapInput(text string, cursor, width int) ([]string, int, int)` — WrapInput breaks editable text at exactly width runes, keeping every space, and returns the cursor's row and column in the result.

### Types
#### `type Edge`
Edge is a loop of colours: each goes over into the next, and the last into the first. Around a box it starts at the top left. The zero Edge changes nothing.
```go
type Edge struct {
	// contains filtered or unexported fields
}
```
- `func NewEdge(from, to, bg vt.Color, turn float64) Edge` — NewEdge makes the colours readable on bg. turn moves them along the border: 1 is once around.
- `func NewLoop(colors []vt.Color, part, turn float64) Edge` — NewLoop goes through all of the colours and shows part of them at a time, 1 for the whole loop. turn moves them on: 1 is once through.
- `func (e Edge) Shown() bool`

#### `type HitZone`
HitZone records one clickable rectangle painted during the current frame.
```go
type HitZone struct {
	Rect	Rect
	Scope	string
	Kind	string
	ID	string
	Index	int
	Sub	int
}
```

#### `type Palette`
Palette holds resolved 24-bit TrueColor semantic tokens for the active theme.
```go
type Palette struct {
	Name		string
	Bg		vt.Color
	Surface		vt.Color
	SurfaceHi	vt.Color
	Border		vt.Color
	BorderFocus	vt.Color
	Accent		vt.Color
	Focus		vt.Color
	FocusBg		vt.Color
	Text		vt.Color
	TextDim		vt.Color
	Muted		vt.Color
	Amber		vt.Color
	Orange		vt.Color
	Gold		vt.Color
	Emerald		vt.Color
	Jade		vt.Color
	Teal		vt.Color
	Lime		vt.Color
	Cyan		vt.Color
	Sky		vt.Color
	Rose		vt.Color
	Crimson		vt.Color
	Magenta		vt.Color
	Orchid		vt.Color
	Pink		vt.Color
	Blue		vt.Color
	Indigo		vt.Color
	Violet		vt.Color
	Plum		vt.Color
	Slate		vt.Color
	Zinc		vt.Color
	RunningBg	vt.Color
	NoProject	vt.Color
	Incoming	vt.Color
	// contains filtered or unexported fields
}
```
- `func DefaultPalette() Palette` — DefaultPalette returns the Obsidian Violet palette with an exclusive, high-contrast Focus color.
- `func PaletteFromMap(name string, props map[string]string) Palette` — PaletteFromMap projects a string token map (bg, surface, accent, focus, focusBg, text, muted, noProject, incoming) into a live Palette.
- `func (p Palette) DotBlockBg(status, nounColor string) vt.Color` — DotBlockBg gives status precedence over noun colour. A custom theme may assign the focus colours to any of our usual semantic tokens.
- `func (p Palette) ResolveIndicatorColor(token string) vt.Color` — ResolveIndicatorColor maps a semantic color token name to a Palette RGB color.
- `func (p Palette) SemanticColor(name string) vt.Color` — SemanticColor resolves a noun/status color name, or a "#RRGGBB" value, into a color. It NEVER returns Focus or FocusBg so keyboard focus always owns an exclusive hue.
- `func (p Palette) SpotColor(status string) (vt.Color, bool)` — SpotColor is the colour of a status drawn as a spot: a square in a lane strip, or the word beside one. It is false for a status that has no colour of its own, such as planned.
- `func (p Palette) StatusColor(status string) vt.Color` — StatusColor resolves a domain status name to its unique semantic Palette color.
- `func (p Palette) WithStatusTable(t *StatusTable) Palette` — WithStatusTable returns a copy of p using t to resolve domain status tokens first.

#### `type Rect`
Rect defines a clipped drawing rectangle in terminal cell coordinates.
```go
type Rect struct {
	X	int
	Y	int
	W	int
	H	int
}
```
- `func (r Rect) Contains(x, y int) bool` — Contains reports whether cell coordinate (x, y) lies inside r.

#### `type RichSpan`
RichSpan is one styled segment of parsed reference text.
```go
type RichSpan struct {
	Text	string
	Kind	RichTokenKind
}
```
- `func ParseRichText(s string) []RichSpan` — ParseRichText splits s into styled spans (plain prose, Wikipedia-style key terms, settings/identifiers, and keybindings).

#### `type RichTokenKind`
RichTokenKind classifies an inline span in reference-style text (such as the Changelog).
```go
type RichTokenKind int
```

#### `type Screen`
Screen is a zero-lag, double-buffered cell framebuffer with minimal run-length ANSI diffing and DEC Mode 2026 synchronized output. Strictly encapsulated.
```go
type Screen struct {
	// contains filtered or unexported fields
}
```
- `func NewScreen(w, h int) *Screen` — NewScreen allocates a double-buffered Screen of dimensions w x h.
- `func (s *Screen) AddHit(z HitZone)` — AddHit registers a clickable hit zone for the current frame.
- `func (s *Screen) BeginFrame(bg vt.Color)` — BeginFrame clears the back buffer with the background color in one tight loop (zero allocations).
- `func (s *Screen) BlitVT(r Rect, snap vt.Snapshot, defaultFG, defaultBG vt.Color, showCursor bool)` — BlitVT blits a live VT100 terminal snapshot directly into rectangle r with zero string allocations.
- `func (s *Screen) BlitVTClipped(full, clip Rect, snap vt.Snapshot, defaultFG, defaultBG vt.Color, showCursor bool)` — BlitVTClipped blits a VT100 snapshot laid out in full, clipped strictly to clip. Cells outside clip or screen bounds are never touched.
- `func (s *Screen) BlitVTScrimClipped(full, clip Rect, snap vt.Snapshot, textFG, bg, shadeFG vt.Color)` — BlitVTScrimClipped draws a dimmed, frosted locked overlay over clip (mapped from full), faintly preserving underlying VT text while shading empty cells strictly inside clip.
- `func (s *Screen) CellAt(x, y int) vt.Cell` — CellAt returns the cell drawn into the back buffer, or a zero Cell out of bounds.
- `func (s *Screen) Clear(bg vt.Color)` — Clear resets the back buffer and frame-local rendered indicator tracking for a new frame.
- `func (s *Screen) Cursor() (x, y int, visible bool)` — Cursor returns the hardware cursor requested for this frame.
- `func (s *Screen) DrawBadge(x, y, maxX int, label string, fg, bg vt.Color, bold bool) int` — DrawBadge renders a compact semantic pill (" label ") and returns the x after the badge.
- `func (s *Screen) DrawBadgeHit(x, y, maxX int, label string, fg, bg vt.Color, bold bool, zone HitZone) int` — DrawBadgeHit draws a padded pill badge and registers its clickable HitZone when zone.Kind != "".
- `func (s *Screen) DrawBadgeHitZone(x, y, maxX int, label string, fg, bg vt.Color, bold bool, scope, kind, id string, index int) int` — DrawBadgeHitZone draws a padded pill badge and registers a clickable HitZone over its bounds.
- `func (s *Screen) DrawBigDigits(x, y, maxW int, text string, fg, bg vt.Color) int` — DrawBigDigits draws 3-line-tall half-block figures starting at (x, y), clipped safely to maxW and screen bounds.
- `func (s *Screen) DrawBox(r Rect, borderFG, fillBG vt.Color, fill bool)` — DrawBox draws a clean rounded box border around rect r and optionally fills its interior.
- `func (s *Screen) DrawCardBoxHit(r Rect, borderFG, fillBG vt.Color, fill bool, hit HitZone)` — DrawCardBoxHit draws a rounded card box and registers hit when hit.Kind is non-empty.
- `func (s *Screen) DrawCardBoxHitClipped(r, clip Rect, borderFG, fillBG vt.Color, scope, kind, id string, index int)` — DrawCardBoxHitClipped draws a rounded card box clipped to clip and registers a clickable HitZone over the visible intersection.
- `func (s *Screen) DrawEdge(r Rect, e Edge)` — DrawEdge gives the border cells of r the colours of e. Their signs and background stay.
- `func (s *Screen) DrawFilterChip(x, y, maxX int, label string, active bool, pal Palette) int` — DrawFilterChip draws one choice of a filter row, and returns where the next one starts.
- `func (s *Screen) DrawFilterChipHit(x, y, maxX int, label string, active bool, pal Palette, zone HitZone) int` — DrawFilterChipHit draws a filter chip and registers its clickable HitZone when zone.Kind != "".
- `func (s *Screen) DrawFilterChipHitZone(x, y, maxX int, label string, active bool, pal Palette, scope, kind, id string, index int) int` — DrawFilterChipHitZone draws a filter chip and registers a clickable HitZone over its bounds.
- `func (s *Screen) DrawHLine(x, y, w int, fg, bg vt.Color)` — DrawHLine draws a horizontal subtle divider line.
- `func (s *Screen) DrawHeavyBox(r Rect, borderFG, fillBG vt.Color, fill bool)` — DrawHeavyBox draws a bold heavy-line box border around rect r and optionally fills its interior.
- `func (s *Screen) DrawLink(x, y, maxWidth int, text string, link vt.Link, fg, bg vt.Color, attrs vt.Attr) int` — DrawLink draws text clipped to maxWidth cells and attaches an OSC 8 hyperlink to the drawn cells.
- `func (s *Screen) DrawModalPreview(x, y, w, h int, heading string, lines []string, pal Palette)` — DrawModalPreview draws a separated detail pane at the bottom of a modal.
- `func (s *Screen) DrawProgressBar(x, y, width int, pct float64, fillFG, trackFG, bg vt.Color)` — DrawProgressBar renders a horizontal visual bar of width cells. When pct < 0, it draws a muted dashed unavailable track.
- `func (s *Screen) DrawRichText(x, y, maxWidth int, text string, baseFG, bg vt.Color, pal Palette) int` — DrawRichText draws reference-styled text inside maxWidth cells, highlighting [[Key Terms]], `settings`/setting IDs, and keybindings distinctly from normal prose (never using pal...
- `func (s *Screen) DrawScrollBadge(rightX, y, start, rendered, total int, pal Palette, bg vt.Color)` — DrawScrollBadge shows a position such as "↑ 12-34/48 ↓" when rows are out of view.
- `func (s *Screen) DrawSegmentBar(x, y, width, unitW int, useGap bool, segs []Segment, bg vt.Color) int` — DrawSegmentBar draws segs from x, each unitW cells wide, with one blank cell between them when useGap is set. It stops at x+width and returns the cell after the last one.
- `func (s *Screen) DrawSlantedBar(x, y, width, share int, fillFG, trackFG, bg vt.Color)` — DrawSlantedBar renders a horizontal slanted-cell progress bar (▰/▱) for share in [0, 100].
- `func (s *Screen) DrawStarGutter(x, y int, starred bool, bg vt.Color, pal Palette) int` — DrawStarGutter draws the gutter and returns the x after it.
- `func (s *Screen) DrawText(x, y, maxWidth int, text string, fg, bg vt.Color, attrs vt.Attr) int` — DrawText draws a UTF-8 string clipped to maxWidth cells, returning final x position.
- `func (s *Screen) DrawTextHit(x, y, maxW int, text string, fg, bg vt.Color, attrs vt.Attr, hit HitZone) int` — DrawTextHit draws truncated text and registers hit across its rendered bounds when hit.Kind is non-empty.
- `func (s *Screen) DrawTruncated(x, y, maxWidth int, text string, fg, bg vt.Color, attrs vt.Attr) int` — DrawTruncated draws text truncated with "…" if it exceeds maxWidth.
- `func (s *Screen) DrawVLine(x, y, h int, fg, bg vt.Color)` — DrawVLine draws a vertical subtle divider line.
- `func (s *Screen) FillEdge(r Rect, e Edge, inks ...vt.Color)` — FillEdge runs the colours of e over the row r, behind its text. Each letter gets the one of the inks that is easiest to read there. Without inks the letters get the colours.
- `func (s *Screen) FillRect(r Rect, ch rune, fg, bg vt.Color, attrs vt.Attr)` — FillRect fills a rectangle with a rune and colors.
- `func (s *Screen) FindHit(scope, kind, id string, index int) (HitZone, bool)` — FindHit returns the topmost hit zone of the frame for one target.
- `func (s *Screen) Flush(w io.Writer) (int, int, error)` — Flush diffs back vs front and writes minimal ANSI sequences wrapped in DEC Mode 2026 synchronized output in a single write(2) call. Returns (changedCells, bytesWritten, err).
- `func (s *Screen) HitAt(x, y int) (HitZone, bool)` — HitAt returns the topmost hit zone containing (x, y) from the last rendered frame.
- `func (s *Screen) HitsAt(x, y int) []HitZone` — HitsAt returns all hit zones containing (x, y), ordered topmost-first.
- `func (s *Screen) InternLink(l vt.Link) uint32` — InternLink registers l in the screen's link table and returns its 1-based cell Link ID.
- `func (s *Screen) Invalidate()` — Invalidate forces the next Flush to emit every cell (e.g., after terminal resume).
- `func (s *Screen) LinkAt(x, y int) (vt.Link, bool)` — LinkAt returns the OSC 8 hyperlink attached to back-buffer cell (x, y), if any.
- `func (s *Screen) Resize(w, h int)` — Resize reallocates front/back buffers when terminal dimensions change and forces a full paint.
- `func (s *Screen) SetCell(x, y int, c vt.Cell)` — SetCell writes a single cell into the back buffer with bounds clipping.
- `func (s *Screen) SetCursor(x, y int, visible bool)` — SetCursor positions the hardware cursor for text editing or attached terminal passthrough.
- `func (s *Screen) SetLinkRange(x0, x1, y int, l vt.Link)` — SetLinkRange attaches l to cells [x0, x1) on row y.
- `func (s *Screen) SetLinksEnabled(on bool)` — SetLinksEnabled toggles OSC 8 hyperlink emission during Flush (enabled by default).
- `func (s *Screen) SetOnDrawBadge(fn func(x, y, w int, label string))` — SetOnDrawBadge registers an optional hook called whenever DrawBadge writes cells.
- `func (s *Screen) SetOnDrawText(fn func(x, y, w int, text string))` — SetOnDrawText registers an optional hook called whenever DrawText writes cells.
- `func (s *Screen) Size() (int, int)` — Size returns the current (width, height) in cells.

#### `type Segment`
Segment is one piece of a segmented progress bar.
```go
type Segment struct {
	Rune	rune
	FG	vt.Color
	Attr	vt.Attr
}
```

#### `type StatusTable`
StatusTable maps domain status names to semantic Palette color tokens. Passed by pointer on Palette so Palette stays comparable and free of global state.
```go
type StatusTable struct {
	// contains filtered or unexported fields
}
```
- `func NewStatusTable(lookup func(string) (string, bool)) *StatusTable` — NewStatusTable builds an immutable StatusTable backed by lookup.


## `ofam.dev/o-tui/searchbox` (`package searchbox`)

Package searchbox provides an interactive search/filter input buffer, generic match/span primitives, and non-Focus semantic match highlighting over screen.Screen.

### Constants
```go
const OpModeChanged = "mode-changed"
```

### Functions
- `func DrawDisplay(sc *screen.Screen, x, y, w int, d value.Display, st DisplayStyle)` — DrawDisplay paints a value.Display inside w cells starting at (x, y): when inline choices fit, every choice is rendered with the current value filled in, the default marked with...
- `func DrawHighlighted( sc *screen.Screen, x, y, maxWidth int, text string, fg, bg vt.Color, attrs vt.Attr, spans []Span, pal screen.Palette, highlight bool, ) int` — DrawHighlighted draws text truncated to maxWidth cells while highlighting any rune positions covered by spans using a non-Focus semantic style.
- `func FitsDisplay(d value.Display, w int) bool` — FitsDisplay reports whether all inline choices of d fit inside w terminal cells.
- `func Found[T any](items []T, match func(T) bool) []int` — Found returns the slice indices of items for which match returns true.
- `func HighlightStyle(fg, bg vt.Color, attrs vt.Attr, pal screen.Palette) (vt.Color, vt.Color, vt.Attr)` — HighlightStyle returns a high-contrast semantic highlight style (fg, bg, attrs) that NEVER collides with the exclusive pal.Focus accent color.
- `func MarkArea(sc *screen.Screen, area screen.Rect, without []screen.Rect, spans func(string) []Span, pal screen.Palette)` — MarkArea highlights spans found in each already-drawn line of area, skipping any excluded rectangles in without (such as embedded terminals).
- `func MarkMatches(sc *screen.Screen, x, y, maxWidth int, text string, spans []Span, pal screen.Palette)` — MarkMatches overlays match highlight styling onto already-drawn cells starting at (x, y). text must match the runes painted at (x, y) (e.g., after painting pills or custom spans).
- `func Matches(m Matcher, text, title string, more ...string) bool` — Matches tests title and secondary strings against m.
- `func SpanContains(spans []Span, runeIndex int) bool` — SpanContains reports whether runeIndex falls within any span in spans.
- `func TypeRune(buf *textedit.Buffer, r rune) bool` — TypeRune edits a filter buffer, ignoring a repeated search opener ('/') on an empty buffer. At the start, typing \/ enters a single literal slash.

### Types
#### `type Box`
Box holds a page's private search text buffer.
```go
type Box struct {
	// contains filtered or unexported fields
}
```
- `func New() *Box` — New creates an empty search Box.
- `func (b *Box) Caret() int` — Caret returns the current rune offset of the editing caret.
- `func (b *Box) Clear()` — Clear empties the search buffer.
- `func (b *Box) Do(in Input) bool` — Do applies an editing event and reports whether matching rows may have changed (so callers can return cursor focus to the first row). Clearing or pasting returns false.
- `func (b *Box) Return(text string)` — Return restores kept text into the box with the caret at the end.
- `func (b *Box) State() State` — State returns the current text and caret snapshot for rendering.
- `func (b *Box) Text() string` — Text returns the current search query.

#### `type CenteredLayout`
CenteredLayout reports the rendered bounding rectangles of DrawCentered.
```go
type CenteredLayout struct {
	Box		screen.Rect
	Height		int
	EndY		int
	ModeRect	screen.Rect
	ActionRect	screen.Rect
}
```
- `func DrawCentered(scr *screen.Screen, pal screen.Palette, area screen.Rect, opts CenteredOpts) CenteredLayout` — DrawCentered paints a centered 3-row rounded Google-style search bar inside area with optional match count badge, clear × button, filter mode pill, and side action button.

#### `type CenteredOpts`
CenteredOpts configures DrawCentered for a centered 3-row rounded search bar.
```go
type CenteredOpts struct {
	Query		string
	Caret		int
	HasCaret	bool
	Placeholder	string
	Icon		string
	MatchBadge	string
	MatchTone	string
	ModePill	string
	ModeTone	string
	ActionPill	string
	ActionTone	string
	ActionHitKind	string
	ActionHitID	string
	Focused		bool
	Filtered	bool
	Scope		string
	SearchHitKind	string
	SearchHitID	string
	ClearHitKind	string
	ClearHitID	string
	ModeHitKind	string
	ModeHitID	string
	WidthPct	int
	MinWidth	int
	MaxWidth	int
	BG		vt.Color
}
```

#### `type DisplayStyle`
DisplayStyle configures DrawDisplay.
```go
type DisplayStyle struct {
	BG	vt.Color
	Palette	screen.Palette
	Marked	int
	Find	func(text string) []Span
	Found	bool
}
```

#### `type Input`
Input represents one editing event delivered to Box.Do.
```go
type Input struct {
	Rune	rune
	Paste	string
	Op	string
}
```

#### `type Matcher`
Matcher is any compiled query matcher usable by Matches and search highlighting.
```go
type Matcher interface {
	IsEmpty() bool
	Fuzzy() bool
	MatchText(text string) (int, bool)
}
```

#### `type SimpleMatcher`
SimpleMatcher is a built-in domain-free Matcher supporting "fuzzy", "substring", "exact", and "regex".
```go
type SimpleMatcher struct {
	// contains filtered or unexported fields
}
```
- `func Compile(mode, rawQuery string) SimpleMatcher` — Compile constructs a SimpleMatcher for mode ("fuzzy", "substring", "exact", "regex") and rawQuery.
- `func (m SimpleMatcher) Fuzzy() bool`
- `func (m SimpleMatcher) IsEmpty() bool`
- `func (m SimpleMatcher) MatchText(text string) (int, bool)` — MatchText reports whether text matches m and returns a relevance score.
- `func (m SimpleMatcher) Mode() string`
- `func (m SimpleMatcher) Query() string`
- `func (m SimpleMatcher) RegexInvalid() bool`
- `func (m SimpleMatcher) Spans(text string) []Span` — Spans computes highlight spans for m inside text.

#### `type Span`
Span is a half-open rune interval [Start, End) of matched text.
```go
type Span struct {
	Start	int
	End	int
}
```
- `func MatchSpans(query, text, mode string) []Span` — MatchSpans computes highlight spans for query inside text under mode ("exact", "substring", "regex", or "fuzzy"/default).
- `func MergeSpans(spans []Span) []Span` — MergeSpans sorts and merges overlapping or adjacent half-open rune spans.

#### `type State`
State describes the current search text and caret position for rendering.
```go
type State struct {
	Text	string
	Caret	int
}
```


## `ofam.dev/o-tui/sectionhead` (`package sectionhead`)

Package sectionhead renders reusable, theme-aware section headers with vertical and horizontal breathing room, semantic tones, and strict pal.Focus exclusivity.

### Functions
- `func Draw(scr *screen.Screen, pal screen.Palette, r screen.Rect, h Header) int` — Draw paints h inside r (clipped to min(r.H, Height(h)) rows), fills the region cleanly with BG, paints the text row at r.Y+padTop with horizontal whitespace on both left and rig...
- `func Height(h Header) int` — Height returns the exact total number of terminal rows consumed by h (padTop + 1 + padBottom).
- `func Metrics(h Header) (padTop, padBottom, padX int)` — Metrics resolves the effective (padTop, padBottom, padX) spacing for h after applying variant defaults, explicit positive/negative overrides, and OmitTop.

### Types
#### `type Header`
Header describes a theme-aware section header value object.
```go
type Header struct {
	Glyph		string
	Title		string
	Subtitle	string
	Right		string
	Variant		Variant
	Tone		string
	SubtitleTone	string
	RightTone	string
	RuleTone	string
	BG		vt.Color
	BandBG		vt.Color
	PadX		int
	PadTop		int
	PadBottom	int
	OmitTop		bool
}
```

#### `type Variant`
Variant selects the spacing and decoration style of a section header.
```go
type Variant string
```
- `func ParseVariant(s string) Variant` — ParseVariant normalizes a string variant name to a known Variant, defaulting to VariantRoomy.


## `ofam.dev/o-tui/themepick` (`package themepick`)

Package themepick provides a 2-pane visual color theme selector with selectable themes and 4-color swatch dots on the left and a live token table plus miniature UI preview card ...

### Types
#### `type Cancelled`
Cancelled is emitted when the user cancels the theme picker.
```go
type Cancelled struct {
}
```

#### `type DrawFilterBarFunc`
DrawFilterBarFunc paints a custom filter bar row inside [x, x+w) at y.
```go
type DrawFilterBarFunc func(scr *screen.Screen, x, y, w int, editing bool, buf *textedit.Buffer, matched, total int, pal screen.Palette)
```

#### `type DrawOptions`
DrawOptions configures one frame of Picker.Draw.
```go
type DrawOptions struct {
	Live		bool
	Filter		FilterFunc
	DrawFilterBar	DrawFilterBarFunc
	Sample		PreviewSample
}
```

#### `type Event`
Event is a sealed outcome returned by Picker.Command or Picker.Click.
```go
type Event interface {
	// contains filtered or unexported methods
}
```

#### `type FilterFunc`
FilterFunc reports whether theme matches query.
```go
type FilterFunc func(query string, theme Theme) bool
```

#### `type KeyBinding`
KeyBinding describes one default key binding for the theme picker.
```go
type KeyBinding struct {
	Key	string
	Mode	string
	Command	string
}
```
- `func DefaultKeys() []KeyBinding` — DefaultKeys returns the standard theme picker key bindings.

#### `type Options`
Options configures a new theme Picker.
```go
type Options struct {
	Title		string
	Themes		[]Theme
	Current		string
	AllowEmpty	bool
	EmptyLabel	string
	Insert		bool
}
```

#### `type Picked`
Picked is emitted when the user confirms a theme ID (empty string when AllowEmpty entry is picked).
```go
type Picked struct {
	ID string
}
```

#### `type Picker`
Picker holds the strictly encapsulated state of a 2-pane visual theme picker.
```go
type Picker struct {
	// contains filtered or unexported fields
}
```
- `func New(opts Options) *Picker` — New creates a theme Picker configured by opts.
- `func (p *Picker) Caret() int` — Caret returns the filter buffer caret offset in runes.
- `func (p *Picker) Click(kind, id string, double bool) Event` — Click handles a mouse click on a theme row hit zone, confirming on double-click.
- `func (p *Picker) Command(name string) Event` — Command executes a named picker command ("normal", "insert", "up", "down", "first", "last", "confirm", "close").
- `func (p *Picker) Count() int` — Count returns the number of entries matching the current filter.
- `func (p *Picker) Current() string` — Current returns the currently active theme ID.
- `func (p *Picker) Cursor() host.Cursor` — Cursor describes the theme list cursor and visible viewport bounds.
- `func (p *Picker) Draw(scr *screen.Screen, area screen.Rect, pal screen.Palette, opts DrawOptions)` — Draw paints the theme picker into area on scr using pal without mutating Picker state.
- `func (p *Picker) Edit(op string) bool` — Edit applies a readline editing op (or cycles list selection on previous/next while filtering).
- `func (p *Picker) EditText() string` — EditText returns the current filter input text.
- `func (p *Picker) Editing() bool` — Editing reports whether the filter box is in insert mode.
- `func (p *Picker) Filtered() []Theme` — Filtered returns the themes matching the active filter.
- `func (p *Picker) Query() string` — Query returns the current filter query string.
- `func (p *Picker) ReplaceBeforeCaret(back int, text string)` — ReplaceBeforeCaret atomically replaces back runes before the filter caret with text.
- `func (p *Picker) Select(index int)` — Select moves the cursor to row index.
- `func (p *Picker) Selected() (Theme, bool)` — Selected returns the currently focused theme, if any.
- `func (p *Picker) SetFilter(fn FilterFunc)` — SetFilter installs a custom theme filter (nil restores the built-in fuzzy filter).
- `func (p *Picker) SetThemes(themes []Theme)` — SetThemes replaces the available theme list, sorting alphabetically by Title then ID, and selects Current if present.
- `func (p *Picker) Settle(w, h, scrolloff int, scrollPastEnd bool)` — Settle updates viewport dimensions, scrolloff, and scroll-past-end behavior.
- `func (p *Picker) TextLen() int` — TextLen returns the filter buffer length in runes.
- `func (p *Picker) Title() string` — Title returns the picker's title.
- `func (p *Picker) Total() int` — Total returns the total number of theme entries (including the optional empty entry).
- `func (p *Picker) Type(r rune) bool` — Type delivers a typed rune to the filter buffer when editing.
- `func (p *Picker) Wheel(delta int)` — Wheel scrolls the theme list by delta rows.

#### `type PreviewSample`
PreviewSample customizes the domain-free sample text shown inside the miniature UI preview card. Empty fields fall back to built-in generic labels.
```go
type PreviewSample struct {
	Tab1		string
	Tab2		string
	Item1		string
	Item2		string
	AccentLabel	string
	IncomingLabel	string
	WarnLabel	string
	Footer		string
}
```

#### `type Theme`
Theme describes one selectable theme entry in the picker.
```go
type Theme struct {
	ID	string
	Title	string
	Tokens	map[string]string
	Palette	screen.Palette
}
```
- `func (t Theme) ResolvedPalette() screen.Palette` — ResolvedPalette returns t.Palette if set, or derives one from t.Tokens over screen.DefaultPalette().
- `func (t Theme) Token(prop string) string` — Token returns the trimmed raw token value for prop from t.Tokens, or "".


## `ofam.dev/o-tui/value` (`package value`)

Package value holds the closed types that the parts of the TUI engine hand to each other.

### Constants
```go
const (
	Bold	uint16	= 1 << iota
	Dim
	Italic
	Underline
	Reverse
	Strike
)
const DefaultSign = "°"
```

### Functions
- `func Compare(a, b FieldValue) int` — Compare sorts values: numbers and times by size, texts without regard to case, and what is missing first.
- `func FormatColor(c Color) string` — FormatColor is the opposite of ParseColor.

### Types
#### `type ActionID`
```go
type ActionID string
```

#### `type Binding`
Binding is a key as a view or a trait declares it.
```go
type Binding struct {
	Keys	[]string
	When	string
	Action	ActionID
}
```

#### `type Call`
Call is an action with its arguments.
```go
type Call struct {
	Action	ActionID
	Args	[]Field
}
```

#### `type Cell`
Cell is one cell. The rune is 0 in the second cell of a wide rune.
```go
type Cell struct {
	Rune	rune
	Fg, Bg	Color
	Attrs	uint16
}
```

#### `type CellGrid`
CellGrid is a rectangle of cells, line by line.
```go
type CellGrid struct {
	W, H	int
	Cells	[]Cell
}
```
- `func (g CellGrid) At(x, y int) Cell` — At is one cell, or an empty one outside.

#### `type Color`
Color is the packed color of a cell. The zero value is the default of the terminal.
```go
type Color = uint32
```
- `func ParseColor(s string) Color` — ParseColor reads the color of a Token.

#### `type CursorSpec`
CursorSpec is where the terminal shows its cursor.
```go
type CursorSpec struct {
	X, Y	int
	Shape	string
}
```

#### `type Display`
Display is an immutable, domain-free description of a property value for UI rendering: what it is currently set to, what its default is, and what other choices exist.
```go
type Display struct {
	Kind		DisplayKind
	Now		string
	Default		string
	HasDefault	bool
	Choices		[]string
	Picked		[]string
	Word		string
}
```
- `func (d Display) ChoiceText(i int) string` — ChoiceText returns the rendered label for Choices[i], appending DefaultSign when Choices[i] is the default value.
- `func (d Display) ChoicesWidth(widthOf func(string) int) int` — ChoicesWidth returns the total cell width of all inline choices (each padded by 2 cells), measured with widthOf (or len([]rune) when widthOf is nil).
- `func (d Display) Fits(maxW int, widthOf func(string) int) bool` — Fits reports whether d is a DisplayChoice whose choices all fit within maxW cells.
- `func (d Display) Summary() (now, rest string)` — Summary formats d as a compact (now, rest) pair when choices are not rendered inline: the current value on the left and a brief descriptor of what goes there on the right.

#### `type DisplayKind`
DisplayKind classifies how a property value is presented to a user.
```go
type DisplayKind uint8
```

#### `type Effect`
Effect asks for an action. The presenter never runs it.
```go
type Effect struct {
	Call Call
}
```

#### `type Facts`
```go
type Facts []Field
```

#### `type Field`
Field is a value with its name.
```go
type Field struct {
	Name	string		`json:"name"`
	Value	FieldValue	`json:"value"`
}
```

#### `type FieldValue`
FieldValue is closed: private state, one constructor for each kind, and typed readers that answer false when the value is of another kind.
```go
type FieldValue struct {
	// contains filtered or unexported fields
}
```
- `func AbsentValue() FieldValue`
- `func BoolOf(v bool) FieldValue`
- `func EmptyValue() FieldValue`
- `func Find(fields []Field, name string) FieldValue` — Find is the value with a name, or one that is Absent.
- `func FloatOf(v float64) FieldValue`
- `func Int64Of(v int64) FieldValue`
- `func IntOf(v int) FieldValue`
- `func ListOf(v ...FieldValue) FieldValue`
- `func NullValue() FieldValue`
- `func ObjectOf(v ...Field) FieldValue`
- `func RefOf(v Ref) FieldValue`
- `func TextOf(v string) FieldValue`
- `func TimeOf(v time.Time) FieldValue`
- `func Toned(text, tone string) FieldValue` — Toned is a text that a source has put into words already, with the name of its theme token. It reads as an Object with a text and a tone.
- `func (v FieldValue) AsToned() (text, tone string)` — AsToned reads back what Toned made. The tone is empty for any other value.
- `func (v FieldValue) Bool() (bool, bool)`
- `func (v FieldValue) Fields() ([]Field, bool)`
- `func (v FieldValue) Float() (float64, bool)`
- `func (v FieldValue) From(origin Origin) FieldValue` — From is the value with where it comes from.
- `func (v FieldValue) Holds() bool` — Holds is how a guard reads a value: false for what is missing, no, zero or an empty text.
- `func (v FieldValue) Int() (int64, bool)`
- `func (v FieldValue) IsZero() bool` — IsZero reports an Absent value, so `omitzero` struct fields omit it in JSON.
- `func (v FieldValue) Kind() ValueKind`
- `func (v FieldValue) List() ([]FieldValue, bool)`
- `func (v FieldValue) MarshalJSON() ([]byte, error)`
- `func (v FieldValue) Missing() bool` — Missing is true when there is nothing to show: absent, cleared or empty.
- `func (v FieldValue) Origin() Origin`
- `func (v FieldValue) Ref() (Ref, bool)`
- `func (v FieldValue) String() string` — String is the value as people read it. A list is joined with commas; a reference has no words of its own, since only a source knows its label.
- `func (v FieldValue) Text() (string, bool)`
- `func (v FieldValue) Time() (time.Time, bool)`
- `func (v *FieldValue) UnmarshalJSON(raw []byte) error` — UnmarshalJSON reads any JSON. A number without a fraction is an Int.
- `func (v FieldValue) WithOrigin(origin Origin) FieldValue` — WithOrigin is an alias for From, returning a copy tagged with origin.

#### `type Fields`
Fields are named values that JSON writes as one object. Their order is kept, since a view asks the guards of a choice from the first to the last.
```go
type Fields []Field
```
- `func (f Fields) MarshalJSON() ([]byte, error)`
- `func (f *Fields) UnmarshalJSON(raw []byte) error`

#### `type LoadState`
LoadState is how far a read is.
```go
type LoadState uint8
```

#### `type Loaded`
Loaded says how fresh an answer is, so that no page guesses.
```go
type Loaded[T any] struct {
	Value	T
	State	LoadState
	Err	error
}
```

#### `type MotionKind`
MotionKind is what a UIMotion does.
```go
type MotionKind uint8
```

#### `type NodeID`
```go
type NodeID string
```

#### `type NounDef`
NounDef describes the records of one kind.
```go
type NounDef struct {
	Kind, Title, Icon, Tone	string
	Properties		[]Property
}
```

#### `type Op`
Op is sealed: a change of a record that a presenter proposes. The host hands it to whoever may write.
```go
type Op interface {
	// contains filtered or unexported methods
}
```

#### `type OpPatch`
OpPatch sets properties of one record.
```go
type OpPatch struct {
	Ref	Ref
	Set	[]Field
}
```

#### `type Option`
Option is one choice of a property.
```go
type Option struct {
	ID, Title, Tone string
}
```

#### `type Order`
Order is one column to sort by.
```go
type Order struct {
	Property	string
	Descending	bool
}
```

#### `type Origin`
Origin says who made a value or a definition: builtin, owner, extension or inherited.
```go
type Origin string
```

#### `type Property`
Property describes one value of a noun or one parameter.
```go
type Property struct {
	Name, Title, Help	string
	Type			string
	Many, Required		bool
	Options			[]Option
	RefKinds		[]string
	Default			FieldValue
}
```

#### `type Record`
Record is what a source reads. It ends there: no presenter answers with one.
```go
type Record struct {
	Ref	Ref
	Fields	[]Field
}
```

#### `type Rect`
```go
type Rect struct {
	X, Y, W, H int
}
```
- `func (r Rect) Clip(o Rect) Rect` — Clip is the part of r inside o.
- `func (r Rect) Contains(x, y int) bool`
- `func (r Rect) Empty() bool`
- `func (r Rect) Size() Size`

#### `type Ref`
Ref names one record.
```go
type Ref struct {
	Kind	string	`json:"kind"`
	ID	string	`json:"id"`
}
```

#### `type RegionID`
```go
type RegionID string
```

#### `type RegionState`
RegionState is where the owner is in one region. The host saves it once for all pages.
```go
type RegionState struct {
	Cursor		NodeID
	At		int
	Column		string
	Top		int
	TopLine		int
	Settled		NodeID
	SettledAt	int
	Tab		string
	Folded		[]NodeID
	Selected	[]Ref
	Filter		string
	Sort		[]Order
	Draft		[]Field
}
```
- `func (s RegionState) Clone() RegionState` — Clone is a copy that shares nothing.

#### `type RegionVersion`
RegionVersion says whether a presenter is still good: compare with ==.
```go
type RegionVersion struct {
	Session		uint64
	Persisted	uint64
	Runtime		uint64
}
```

#### `type ScopeRef`
ScopeRef is what keys, clicks and actions see at a place of the screen.
```go
type ScopeRef struct {
	Ref		Ref
	Property	string
	Trait		TraitID
}
```

#### `type ScrollWindow`
ScrollWindow lets a list of 50,000 rows cost what one screen costs.
```go
type ScrollWindow struct {
	First, Total	int
	Before, After	int
	Top		int
}
```

#### `type Size`
```go
type Size struct {
	W, H int
}
```

#### `type StateSnapshot`
StateSnapshot is the session, frozen for one frame.
```go
type StateSnapshot struct {
	Now		time.Time
	Viewport	Size
	Page		string
	Focus		[]NodeID
	Scope		ScopeRef
}
```

#### `type Style`
Style names theme tokens, never colors.
```go
type Style struct {
	Tone	string
	Border	string
	Weight	string
	Fill	string
}
```
- `func (s Style) Attrs() (out uint16)` — Attrs reads Style.Weight.

#### `type Theme`
Theme maps the names of tokens to colors.
```go
type Theme struct {
	ID	string
	Tokens	[]Token
}
```
- `func (t Theme) Color(name string) Color` — Color finds a token. A name that the theme does not know has the token "dim".

#### `type Token`
Token is a color as "#rrggbb", as "@n" for number n of the terminal, or empty for its default.
```go
type Token struct {
	Name, Color string
}
```

#### `type TraitID`
```go
type TraitID string
```

#### `type UIMotion`
UIMotion is one step inside a presenter.
```go
type UIMotion struct {
	Kind	MotionKind
	By	int
	To	Ref
	Name	string
	Value	FieldValue
	Height	int
}
```

#### `type ValueKind`
ValueKind is what a FieldValue holds.
```go
type ValueKind uint8
```


## `ofam.dev/o-tui/views` (`package views`)

Package views turns view records and presenters into trees of nodes.

### Functions
- `func Reuse(v Views)` — Reuse says that nobody looks at the trees of v any more, so that the next one is made in their memory.

### Types
#### `type BindInput`
BindInput holds presenters only.
```go
type BindInput struct {
	Scope		value.ScopeRef
	State		value.StateSnapshot
	Item		presenter.ItemPresenter
	Collections	map[string]presenter.CollectionPresenter
	Forms		map[string]presenter.FormPresenter
	Heights		map[string]int
}
```

#### `type Breakpoint`
Breakpoint holds the tracks of a Grid that is at least From long.
```go
type Breakpoint struct {
	From	int
	Tracks	[]Track
}
```

#### `type CanvasFunc`
CanvasFunc draws rows into a size. The height is that of the last frame.
```go
type CanvasFunc func(rows presenter.CollectionPresenter, size value.Size) CanvasOps
```

#### `type CanvasLine`
```go
type CanvasLine struct {
	X1, Y1, X2, Y2	int
	Style		value.Style
}
```

#### `type CanvasMark`
```go
type CanvasMark struct {
	X, Y	int
	Run	TextRun
	Target	value.ScopeRef
}
```

#### `type CanvasOps`
CanvasOps is what a CanvasFunc drew. When nothing is registered under Name, the host draws there itself.
```go
type CanvasOps struct {
	Name	string
	Lines	[]CanvasLine
	Marks	[]CanvasMark
}
```

#### `type Explanation`
Explanation says which part of which view made a node, and from which collection.
```go
type Explanation struct {
	View, Part, Source	string
	Bindings		[]value.Binding
}
```

#### `type InputModel`
```go
type InputModel struct {
	Text		string
	Cursor		int
	Placeholder	string
	Secret		bool
}
```

#### `type Insets`
```go
type Insets struct {
	Top, Right, Bottom, Left int
}
```

#### `type Layout`
```go
type Layout struct {
	Horizontal		bool
	Gap			int
	Span			int
	Padding			Insets
	Tracks			[]Track
	Breaks			[]Breakpoint
	MinW, MaxW, MinH, MaxH	int
}
```

#### `type NodeKind`
NodeKind is closed: whatever a feature needs is put together from these ten.
```go
type NodeKind uint8
```

#### `type Payload`
Payload is sealed: a leaf or a Scroll has exactly one, the others have none.
```go
type Payload interface {
	// contains filtered or unexported methods
}
```

#### `type Problem`
Problem is a mistake in a view record. The view works without the part that has it.
```go
type Problem struct {
	View, Path, Message string
}
```
- `func (p Problem) String() string`

#### `type SourceFunc`
SourceFunc runs in the host, before Bind. Records stop there.
```go
type SourceFunc func(SourceInput) value.Loaded[presenter.Dataset]
```

#### `type SourceInput`
```go
type SourceInput struct {
	Args	[]value.Field
	State	value.StateSnapshot
}
```

#### `type SourceSpec`
SourceSpec describes one computed answer. Reads are the kinds of records that make it old.
```go
type SourceSpec struct {
	Name		string
	Params, Fields	[]value.Property
	Reads		[]string
}
```

#### `type SourceUse`
```go
type SourceUse struct {
	Name, From	string
	Args		value.Fields
}
```

#### `type Template`
Template is a view that is ready to be bound.
```go
type Template struct {
	// contains filtered or unexported fields
}
```

#### `type TemplateInfo`
TemplateInfo describes a template that a part may Use.
```go
type TemplateInfo struct {
	ID	string
	Origin	value.Origin
	Params	[]value.Property
	Uses	[]string
}
```

#### `type TerminalCells`
```go
type TerminalCells struct {
	Grid value.CellGrid
}
```

#### `type TextRun`
TextRun is a piece of one line, or of more when Wrap is set. One that is too long ends with "…", or is just cut. One that repeats fills the line.
```go
type TextRun struct {
	Text			string
	Style			value.Style
	Target			value.ScopeRef
	Cut, Wrap, Repeat	bool
}
```
- `func RunsOf(p Payload) ([]TextRun, bool)` — RunsOf is the text of a leaf, and false for a node of another kind.

#### `type TextRuns`
```go
type TextRuns struct {
	Runs []TextRun
}
```

#### `type Track`
```go
type Track struct {
	Kind		TrackKind
	Size, Min, Max	int
}
```

#### `type TrackKind`
```go
type TrackKind uint8
```

#### `type ViewNode`
ViewNode is one node of a tree that is ready to be laid out.
```go
type ViewNode struct {
	ID		value.NodeID
	Key		string
	Kind		NodeKind
	Layout		Layout
	Style		value.Style
	Traits		[]value.TraitID
	Scope		value.ScopeRef
	ThemeScope	string
	Content		Payload
	Children	[]ViewNode
}
```
- `func (n *ViewNode) Is(name value.NodeID) bool` — Is compares the name without making it.
- `func (n *ViewNode) Name() value.NodeID` — Name tells a node from all others: its place, and the key of its row.

#### `type ViewPart`
ViewPart is one part of a view. Use is a primitive or a template, Each repeats the part for the rows of a collection, and When leaves it out unless a guard holds.
```go
type ViewPart struct {
	Use, ID, Each, When	string
	Args			value.Fields
	Children		[]ViewPart
}
```

#### `type ViewRecord`
ViewRecord is a view as data.
```go
type ViewRecord struct {
	ID	string
	Shape	string
	Sources	[]SourceUse
	Root	ViewPart
}
```

#### `type Views`
```go
type Views interface {
	Compile(rec ViewRecord) (Template, []Problem)
	Bind(t Template, in BindInput) ViewNode	// no I/O; same input, same tree
	RegisterSource(spec SourceSpec, fn SourceFunc) error
	RegisterCanvas(name string, fn CanvasFunc) error
	Sources() []SourceSpec
	Templates() []TemplateInfo
	Explain(t Template, node value.NodeID) Explanation	// where a node comes from
}
```
- `func New() Views` — New knows the built-in templates, and no source or canvas.

#### `type Window`
Window is the payload of a Scroll: which items its children are.
```go
type Window struct {
	value.ScrollWindow
}
```


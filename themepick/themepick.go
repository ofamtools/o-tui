// Package themepick provides a 2-pane visual color theme selector with selectable
// themes and 4-color swatch dots on the left and a live token table plus miniature UI
// preview card on the right (gracefully stacking on narrow viewports).
package themepick

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"

	"ofam.dev/o-edit/textedit"
	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/host"
	"ofam.dev/o-tui/presenter"
	"ofam.dev/o-tui/screen"
	"ofam.dev/o-tui/searchbox"
)

// Theme describes one selectable theme entry in the picker.
type Theme struct {
	ID      string
	Title   string
	Tokens  map[string]string // optional raw hex token overrides ("bg", "surface", "accent", "focus", "focusBg", "text", "muted", "incoming", "noProject")
	Palette screen.Palette    // optional pre-resolved palette; derived from Tokens when zero
}

// ResolvedPalette returns t.Palette if set, or derives one from t.Tokens over screen.DefaultPalette().
func (t Theme) ResolvedPalette() screen.Palette {
	if t.Palette != (screen.Palette{}) {
		return t.Palette
	}
	return screen.PaletteFromMap(cmp.Or(t.Title, t.ID), t.Tokens)
}

// Token returns the trimmed raw token value for prop from t.Tokens, or "".
func (t Theme) Token(prop string) string {
	if t.Tokens == nil {
		return ""
	}
	return strings.TrimSpace(t.Tokens[prop])
}

// Options configures a new theme Picker.
type Options struct {
	Title      string
	Themes     []Theme
	Current    string
	AllowEmpty bool
	EmptyLabel string // optional label for the empty/inherit entry (default "(none — inherit global)")
	Insert     bool
}

// PreviewSample customizes the domain-free sample text shown inside the miniature UI preview card.
// Empty fields fall back to built-in generic labels.
type PreviewSample struct {
	Tab1          string
	Tab2          string
	Item1         string
	Item2         string
	AccentLabel   string
	IncomingLabel string
	WarnLabel     string
	Footer        string
}

func (s PreviewSample) withDefaults() PreviewSample {
	s.Tab1 = cmp.Or(s.Tab1, "Overview")
	s.Tab2 = cmp.Or(s.Tab2, "Settings")
	s.Item1 = cmp.Or(s.Item1, "  ◆ Sample unselected item")
	s.Item2 = cmp.Or(s.Item2, "★ Preview active theme live")
	s.AccentLabel = cmp.Or(s.AccentLabel, "● accent")
	s.IncomingLabel = cmp.Or(s.IncomingLabel, "● incoming")
	s.WarnLabel = cmp.Or(s.WarnLabel, "● warning")
	s.Footer = cmp.Or(s.Footer, "3 items · muted copy · preview only")
	return s
}

// KeyBinding describes one default key binding for the theme picker.
type KeyBinding struct {
	Key     string
	Mode    string
	Command string
}

// DefaultKeys returns the standard theme picker key bindings.
func DefaultKeys() []KeyBinding {
	rows := []KeyBinding{
		{Key: "esc", Mode: "insert", Command: "normal"},
		{Key: "enter", Mode: "insert", Command: "normal"},
		{Key: "enter", Mode: "normal", Command: "confirm"},
		{Key: "esc", Mode: "normal", Command: "close"},
		{Key: "q", Mode: "normal", Command: "close"},
	}
	for _, k := range []string{"/", "i", "a", "A"} {
		rows = append(rows, KeyBinding{Key: k, Mode: "normal", Command: "insert"})
	}
	return rows
}

// Event is a sealed outcome returned by Picker.Command or Picker.Click.
type Event interface{ themepickEvent() }

// Picked is emitted when the user confirms a theme ID (empty string when AllowEmpty entry is picked).
type Picked struct{ ID string }

// Cancelled is emitted when the user cancels the theme picker.
type Cancelled struct{}

func (Picked) themepickEvent()    {}
func (Cancelled) themepickEvent() {}

// FilterFunc reports whether theme matches query.
type FilterFunc func(query string, theme Theme) bool

// DrawFilterBarFunc paints a custom filter bar row inside [x, x+w) at y.
type DrawFilterBarFunc func(scr *screen.Screen, x, y, w int, editing bool, buf *textedit.Buffer, matched, total int, pal screen.Palette)

// DrawOptions configures one frame of Picker.Draw.
type DrawOptions struct {
	Live          bool
	Filter        FilterFunc        // optional per-frame filter override
	DrawFilterBar DrawFilterBarFunc // optional custom filter bar painter
	Sample        PreviewSample     // optional labels for miniature UI preview card
}

type entry struct {
	theme Theme
	empty bool
}

// Picker holds the strictly encapsulated state of a 2-pane visual theme picker.
type Picker struct {
	title      string
	current    string
	allowEmpty bool
	emptyLabel string
	entries    []entry
	buf        *textedit.Buffer
	rows       presenter.List
	insert     bool
	lastW      int
	lastH      int
	filter     FilterFunc
	host       *host.Host
	see        *sight
}

// New creates a theme Picker configured by opts.
func New(opts Options) *Picker {
	p := &Picker{
		title:      cmp.Or(strings.TrimSpace(opts.Title), "Pick Color Theme"),
		current:    strings.TrimSpace(opts.Current),
		allowEmpty: opts.AllowEmpty,
		emptyLabel: cmp.Or(strings.TrimSpace(opts.EmptyLabel), "(none — inherit global)"),
		buf:        textedit.New(""),
		insert:     opts.Insert,
	}
	p.SetThemes(opts.Themes)
	return p.initHost()
}

// SetThemes replaces the available theme list, sorting alphabetically by Title then ID,
// and selects Current if present.
func (p *Picker) SetThemes(themes []Theme) {
	entries := make([]entry, 0, len(themes)+1)
	if p.allowEmpty {
		entries = append(entries, entry{
			theme: Theme{ID: "", Title: p.emptyLabel},
			empty: true,
		})
	}
	sorted := make([]Theme, len(themes))
	for i, th := range themes {
		cp := th
		cp.Title = cmp.Or(strings.TrimSpace(th.Title), th.ID)
		if th.Tokens != nil {
			cp.Tokens = maps.Clone(th.Tokens)
		}
		sorted[i] = cp
	}
	slices.SortStableFunc(sorted, func(a, b Theme) int {
		return cmp.Or(cmp.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title)), cmp.Compare(a.ID, b.ID))
	})
	for _, th := range sorted {
		entries = append(entries, entry{theme: th})
	}
	p.entries = entries
	for i, e := range entries {
		if e.theme.ID == p.current {
			p.rows.Select(i, len(entries))
			break
		}
	}
}

// SetFilter installs a custom theme filter (nil restores the built-in fuzzy filter).
func (p *Picker) SetFilter(fn FilterFunc) { p.filter = fn }

// Title returns the picker's title.
func (p *Picker) Title() string { return p.title }

// Current returns the currently active theme ID.
func (p *Picker) Current() string { return p.current }

// Editing reports whether the filter box is in insert mode.
func (p *Picker) Editing() bool { return p.insert }

// Caret returns the filter buffer caret offset in runes.
func (p *Picker) Caret() int { return p.buf.Cursor() }

// TextLen returns the filter buffer length in runes.
func (p *Picker) TextLen() int { return p.buf.Len() }

// EditText returns the current filter input text.
func (p *Picker) EditText() string { return p.buf.String() }

// Query returns the current filter query string.
func (p *Picker) Query() string { return p.buf.String() }

// Total returns the total number of theme entries (including the optional empty entry).
func (p *Picker) Total() int { return len(p.entries) }

// Count returns the number of entries matching the current filter.
func (p *Picker) Count() int { return len(p.filtered(p.filter)) }

// Filtered returns the themes matching the active filter.
func (p *Picker) Filtered() []Theme {
	items := p.filtered(p.filter)
	out := make([]Theme, len(items))
	for i, e := range items {
		out[i] = e.theme
	}
	return out
}

// Selected returns the currently focused theme, if any.
func (p *Picker) Selected() (Theme, bool) {
	items := p.filtered(p.filter)
	if len(items) == 0 {
		return Theme{}, false
	}
	return items[p.rows.At(len(items))].theme, true
}

func (p *Picker) filtered(fn FilterFunc) []entry {
	q := strings.TrimSpace(p.buf.String())
	if q == "" {
		return p.entries
	}
	var out []entry
	if fn != nil {
		for _, e := range p.entries {
			if fn(q, e.theme) {
				out = append(out, e)
			}
		}
		return out
	}
	m := searchbox.Compile("fuzzy", q)
	for _, e := range p.entries {
		if searchbox.Matches(m, q, e.theme.Title, e.theme.ID, e.theme.Token("bg"), e.theme.Token("accent")) {
			out = append(out, e)
		}
	}
	return out
}

// twoPaneWidth is the inner width from which the preview stands beside the list, not below it.
const twoPaneWidth = 56

// bodyChrome is every line of the box outside the body: border, title, filter bar, space, footer.
const bodyChrome = 6

// listHeight is how many of the body's lines the list of n themes takes, its heading included.
func listHeight(w, bodyH, n int) int {
	if w-4 >= twoPaneWidth {
		return bodyH
	}
	return min(bodyH, max(3, min(bodyH/2, n+1)))
}

func visibleRowsFor(w, h, n int) int {
	return max(1, listHeight(w, max(1, h-bodyChrome), n)-1)
}

func (p *Picker) settle(n int) {
	if p.lastH > 0 {
		p.rows.Settle(n, visibleRowsFor(p.lastW, p.lastH, n))
	} else {
		p.rows.Select(p.rows.At(n), n)
	}
}

// Cursor describes the theme list cursor and visible viewport bounds.
func (p *Picker) Cursor() host.Cursor {
	items := p.filtered(p.filter)
	vt, vb := p.rows.ViewRange(len(items))
	return host.Cursor{
		At:          p.rows.At(len(items)),
		Size:        len(items),
		Chrome:      max(bodyChrome+1, p.lastH-visibleRowsFor(p.lastW, p.lastH, len(items))),
		RowHeight:   1,
		ViewTop:     vt,
		ViewBottom:  vb,
		HasViewport: true,
	}
}

// Settle updates viewport dimensions, scrolloff, and scroll-past-end behavior.
func (p *Picker) Settle(w, h, scrolloff int, scrollPastEnd bool) {
	p.lastW, p.lastH = w, h
	p.rows.SetScrolloff(scrolloff)
	p.rows.SetScrollPastEnd(scrollPastEnd)
	p.settle(len(p.filtered(p.filter)))
}

// Type delivers a typed rune to the filter buffer when editing.
func (p *Picker) Type(r rune) bool {
	if !p.insert {
		return false
	}
	if !searchbox.TypeRune(p.buf, r) {
		return false
	}
	p.rows.Reset()
	p.settle(len(p.filtered(p.filter)))
	return true
}

// ReplaceBeforeCaret atomically replaces back runes before the filter caret with text.
func (p *Picker) ReplaceBeforeCaret(back int, text string) {
	p.buf.ReplaceBeforeCaret(back, text)
	p.rows.Reset()
	p.settle(len(p.filtered(p.filter)))
}

// Edit applies a readline editing op (or cycles list selection on previous/next while filtering).
func (p *Picker) Edit(op string) bool {
	if !p.insert {
		return false
	}
	items := p.filtered(p.filter)
	switch op {
	case "previous":
		p.rows.WrapMove(-1, len(items))
		p.settle(len(items))
		return true
	case "next":
		p.rows.WrapMove(1, len(items))
		p.settle(len(items))
		return true
	default:
		if p.buf.ApplyReadline(op) {
			p.rows.Reset()
			p.settle(len(p.filtered(p.filter)))
			return true
		}
	}
	return false
}

// Select moves the cursor to row index.
func (p *Picker) Select(index int) {
	items := p.filtered(p.filter)
	p.rows.Select(index, len(items))
	p.settle(len(items))
}

// Click handles a mouse click on a theme row hit zone, confirming on double-click.
func (p *Picker) Click(kind, id string, double bool) Event {
	if kind != "theme" {
		return nil
	}
	items := p.filtered(p.filter)
	if idx, err := strconv.Atoi(id); err == nil && idx >= 0 && idx < len(items) {
		p.rows.Select(idx, len(items))
		p.settle(len(items))
		if double {
			return p.command("confirm", items)
		}
	}
	return nil
}

// Wheel scrolls the theme list by delta rows.
func (p *Picker) Wheel(delta int) {
	items := p.filtered(p.filter)
	p.rows.ScrollPast(delta, len(items))
	p.rows.Move(delta, len(items))
	p.settle(len(items))
}

// Command executes a named picker command ("normal", "insert", "up", "down", "first", "last", "confirm", "close").
func (p *Picker) Command(name string) Event {
	return p.command(name, p.filtered(p.filter))
}

func (p *Picker) command(name string, items []entry) Event {
	switch name {
	case "normal":
		p.insert = false
		p.settle(len(items))
	case "insert":
		p.buf.ApplyReadline("end")
		p.insert = true
	case "down":
		p.rows.Move(1, len(items))
		p.settle(len(items))
	case "up":
		p.rows.Move(-1, len(items))
		p.settle(len(items))
	case "first":
		p.rows.Select(0, len(items))
		p.settle(len(items))
	case "last":
		p.rows.Select(max(0, len(items)-1), len(items))
		p.settle(len(items))
	case "confirm":
		if len(items) == 0 {
			return nil
		}
		chosen := items[p.rows.At(len(items))]
		return Picked{ID: chosen.theme.ID}
	case "close":
		return Cancelled{}
	}
	return nil
}

func drawDefaultFilterBar(sc *screen.Screen, x, y, iw int, editing bool, buf *textedit.Buffer, matched, total int, pal screen.Palette) {
	sc.FillRect(screen.Rect{X: x, Y: y, W: iw, H: 1}, ' ', pal.Text, pal.Bg, 0)
	tag, tagFG, tagBG := "NORMAL", pal.Bg, pal.Cyan
	if editing {
		tag, tagFG, tagBG = "FILTER", pal.Bg, pal.Emerald
	}
	tx := sc.DrawBadge(x, y, x+iw, tag, tagFG, tagBG, true) + 1
	rightX := x + iw
	if matched >= 0 && total >= 0 {
		cnt := strconv.Itoa(matched) + " / " + strconv.Itoa(total)
		cntW := screen.StringWidth(cnt) + 2
		if rightX-tx >= cntW+10 {
			rightX -= cntW
			cntFG := pal.TextDim
			if matched == 0 && total > 0 && strings.TrimSpace(buf.String()) != "" {
				cntFG = pal.Rose
			}
			sc.DrawBadge(rightX, y, rightX+cntW, cnt, cntFG, pal.SurfaceHi, false)
			rightX--
		}
	}
	filterW := max(rightX-tx-2, 6)
	vis, cur := screen.WindowLine(buf.String(), buf.Cursor(), filterW)
	sc.DrawText(tx, y, filterW+2, "> "+vis, pal.Amber, pal.Bg, vt.AttrBold)
	if editing {
		sc.SetCursor(tx+2+min(cur, filterW-1), y, true)
	}
}

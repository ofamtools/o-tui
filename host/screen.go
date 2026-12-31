package host

import (
	"cmp"
	"slices"
	"strings"

	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/presenter"
	"ofam.dev/o-tui/renderer"
	"ofam.dev/o-tui/screen"
	"ofam.dev/o-tui/value"
	"ofam.dev/o-tui/views"
)

// tellScreen registers hit zones, invokes OnText/OnMark hooks, draws the built-in scroll
// badge canvas, and runs custom Painters.
func (h *Host) tellScreen(c Canvas, s Snapshot, tree renderer.LayoutTree, height int) {
	if c.OnText != nil {
		for t := range tree.Texts() {
			c.OnText(t)
		}
	}
	win, items := h.rows.Window(height)
	scope := cmp.Or(h.spec.Scope, "page")
	last := 0 // boxes come in the order of the rows
	row := func(ref value.Ref) int {
		for i := range items {
			if at := (last + i) % len(items); items[at].Ref() == ref {
				last = at
				return win.First + at
			}
		}
		return win.First
	}
	var pins []int
	var pinned []presenter.ItemPresenter
	if p, ok := h.rows.(presenter.PinnedPresenter); ok {
		pins, pinned = p.Pinned(height)
	}
	for b := range tree.Boxes() {
		at := rectOf(b.Clip)
		ref := b.Scope.Ref
		switch b.Scope.Trait {
		case "":
		case "row":
			c.Screen.AddHit(screen.HitZone{Rect: at, Scope: scope, Kind: "row", ID: h.hitIDOf(ref), Index: row(ref)})
		case "section":
			i, ok := h.data.index(ref.ID)
			sec := ""
			if ok {
				sec = h.data.section(i)
			}
			c.Screen.AddHit(screen.HitZone{Rect: at, Scope: scope, Kind: "section", ID: sec, Index: row(ref)})
		default:
			if strings.HasSuffix(string(b.Scope.Trait), "_row") {
				n := row(ref)
				if i := slices.IndexFunc(pinned, func(it presenter.ItemPresenter) bool { return it.Ref() == ref }); i >= 0 {
					n = pins[i]
				}
				c.Screen.AddHit(screen.HitZone{Rect: at, Scope: scope, Kind: string(b.Scope.Trait), ID: h.hitIDOf(ref), Index: n})
			} else {
				c.Screen.AddHit(screen.HitZone{Rect: at, Scope: scope, Kind: string(b.Scope.Trait), ID: ref.ID})
			}
		}
		if b.Has("record") && c.OnMark != nil {
			if i, ok := h.data.index(ref.ID); ok {
				c.OnMark(i, ref, at)
			}
		}
	}
	for b := range tree.Boxes() {
		if b.Kind != views.Canvas {
			continue
		}
		at := rectOf(b.Rect)
		if b.Canvas == "scroll" {
			c.Screen.DrawScrollBadge(at.X+at.W, at.Y, win.First, win.Total-win.After-win.First, win.Total, c.Palette, c.Palette.Bg)
			continue
		}
		paint, ok := h.spec.Painters[b.Canvas]
		if !ok {
			continue
		}
		clip := rectOf(b.Clip)
		p := Place{
			Canvas: c, Snapshot: s, Rect: at, Clip: clip, Line: -1, Back: c.Screen.CellAt(clip.X, clip.Y).BG,
			Fore: vt.Color(h.theme.Color(cmp.Or(b.Style.Tone, "text"))), Attrs: vt.Attr(b.Style.Attrs()),
		}
		if i, ok := h.data.index(b.Scope.Ref.ID); ok {
			p.Line, p.Focused = i, value.NodeID(b.Scope.Ref.ID) == h.state.Cursor
			p.Active = p.Focused && !h.reading.Away && !h.resting
		}
		paint(p)
	}
}

func rectOf(r value.Rect) screen.Rect { return screen.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H} }

func (h *Host) hitIDOf(ref value.Ref) string {
	if i, ok := h.data.index(ref.ID); ok {
		return h.data.hitID(i)
	}
	return ""
}

// themeOf maps a screen.Palette's base colors onto value.Theme tokens.
func themeOf(pal screen.Palette) value.Theme {
	t := value.Theme{ID: "palette " + pal.Name}
	accent := pal.Accent
	if accent == pal.Focus || accent == pal.FocusBg {
		accent = pal.SemanticColor("accent")
	}
	for _, c := range []struct {
		name string
		is   vt.Color
	}{
		{"text", pal.Text}, {"dim", pal.TextDim}, {"bg", pal.Bg}, {"surface", pal.Surface}, {"surfaceHi", pal.SurfaceHi},
		{"border", pal.Border}, {"focus", pal.Focus}, {"focusBg", pal.FocusBg}, {"accent", accent},
	} {
		t.Tokens = append(t.Tokens, value.Token{Name: c.name, Color: value.FormatColor(value.Color(c.is))})
	}
	return t
}

// colorsFor appends semantic tone tokens resolved via Palette.SemanticColor so non-focus
// elements never reuse focus chrome colors.
func (h *Host) colorsFor(tones []string) {
	for _, name := range tones {
		if !slices.ContainsFunc(h.theme.Tokens, func(t value.Token) bool { return t.Name == name }) {
			color := value.FormatColor(value.Color(h.palette.SemanticColor(name)))
			h.theme.Tokens = append(h.theme.Tokens, value.Token{Name: name, Color: color})
		}
	}
}

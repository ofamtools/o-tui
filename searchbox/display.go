package searchbox

import (
	"unicode/utf8"

	"github.com/mattn/go-runewidth"
	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/screen"
	"ofam.dev/o-tui/value"
)

// DisplayStyle configures DrawDisplay. Marked is the choice index currently focused, or -1.
// Find returns highlight spans for search matches in text; Found marks the active value as
// matched even when its displayed form differs from the stored form (e.g. true shown as "on").
type DisplayStyle struct {
	BG      vt.Color
	Palette screen.Palette
	Marked  int
	Find    func(text string) []Span
	Found   bool
}

func (st DisplayStyle) spans(text string, now bool) []Span {
	if st.Find == nil {
		return nil
	}
	spans := st.Find(text)
	if now && st.Found && len(spans) == 0 {
		return []Span{{Start: 0, End: utf8.RuneCountInString(text)}}
	}
	return spans
}

// FitsDisplay reports whether all inline choices of d fit inside w terminal cells.
func FitsDisplay(d value.Display, w int) bool {
	return d.Fits(w, runewidth.StringWidth)
}

// DrawDisplay paints a value.Display inside w cells starting at (x, y):
// when inline choices fit, every choice is rendered with the current value filled in,
// the default marked with value.DefaultSign, and the focused choice wrapped in ‹...›;
// otherwise it paints the compact "now · rest" summary with search highlighting.
func DrawDisplay(sc *screen.Screen, x, y, w int, d value.Display, st DisplayStyle) {
	if sc == nil || w <= 0 {
		return
	}
	pal := st.Palette
	if !FitsDisplay(d, w) {
		now, rest := d.Summary()
		fg, attr := pal.Accent, vt.AttrBold
		if d.Now == "" && len(d.Picked) == 0 {
			fg, attr = pal.Muted, 0
		}
		more := "· " + rest
		inMore := st.spans(more, false)
		end := DrawHighlighted(sc, x+1, y, w-1, now, fg, st.BG, attr, st.spans(now, len(inMore) == 0), pal, true)
		if room := x + w - end - 1; room >= 4 {
			DrawHighlighted(sc, end+1, y, room, more, pal.Muted, st.BG, 0, inMore, pal, true)
		}
		return
	}
	for i, choice := range d.Choices {
		label := d.ChoiceText(i)
		text, fg, bg, attr := " "+label+" ", pal.Muted, st.BG, vt.Attr(0)
		if choice == d.Now {
			fg, bg, attr = pal.Bg, pal.Accent, vt.AttrBold
		}
		if i == st.Marked {
			text = "‹" + label + "›"
			attr |= vt.AttrBold | vt.AttrUnderline
			if choice != d.Now {
				fg = pal.Text
			}
		}
		end := sc.DrawText(x, y, runewidth.StringWidth(text), text, fg, bg, attr)
		if spans := st.spans(choice, choice == d.Now); len(spans) > 0 {
			DrawHighlighted(sc, x+1, y, runewidth.StringWidth(choice), choice, fg, bg, attr, spans, pal, true)
		}
		x = end
	}
}

// Package colorpick provides a visual color swatch grid picker supporting both semantic
// palette token names and TrueColor #RRGGBB hex codes with live custom hex input and contrast preview.
package colorpick

import (
	"fmt"
	"slices"
	"strings"

	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/screen"
)

// Swatch is one selectable color entry in the visual color picker.
type Swatch struct {
	Name  string
	Hex   string
	Group string
}

var semanticSwatches = []Swatch{
	{"cyan", "#38BDF8", "Palette"}, {"sky", "#0EA5E9", "Palette"}, {"blue", "#60A5FA", "Palette"},
	{"indigo", "#818CF8", "Palette"}, {"violet", "#A78BFA", "Palette"}, {"plum", "#A855F7", "Palette"},
	{"magenta", "#E879F9", "Palette"}, {"orchid", "#D946EF", "Palette"}, {"pink", "#C084FC", "Palette"},
	{"rose", "#FB7185", "Palette"}, {"crimson", "#F43F5E", "Palette"}, {"orange", "#FB923C", "Palette"},
	{"amber", "#F59E0B", "Palette"}, {"gold", "#FACC15", "Palette"}, {"lime", "#A3E635", "Palette"},
	{"emerald", "#34D399", "Palette"}, {"jade", "#10B981", "Palette"}, {"teal", "#2DD4BF", "Palette"},
	{"slate", "#7C8EA6", "Palette"}, {"zinc", "#71717A", "Palette"}, {"muted", "#64748B", "Palette"},
}

var extraHexSwatches = []Swatch{
	{"obsidian", "#11111B", "Surfaces"}, {"charcoal", "#181825", "Surfaces"}, {"graphite", "#222236", "Surfaces"},
	{"midnight", "#0B1120", "Surfaces"}, {"navy", "#131C31", "Surfaces"}, {"pine", "#0B1312", "Surfaces"},
	{"forest", "#121E1C", "Surfaces"}, {"espresso", "#1D1A0C", "Surfaces"}, {"plum-bg", "#361433", "Surfaces"},
	{"snow", "#F8FAFC", "Light"}, {"ice", "#E2E8F0", "Light"}, {"mint-ice", "#ECFDF5", "Light"},
	{"cream", "#F5F1DC", "Light"}, {"silver", "#94A3B8", "Light"},
	{"hot-pink", "#FF2E97", "Accents"}, {"flame", "#FF5C1A", "Accents"}, {"coral", "#FF6B6B", "Accents"},
	{"electric", "#00D4FF", "Accents"}, {"acid", "#C6F63D", "Accents"},
}

// SemanticSwatches returns a copy of the built-in semantic palette token swatches.
func SemanticSwatches() []Swatch { return slices.Clone(semanticSwatches) }

// ExtraHexSwatches returns a copy of the built-in surface, light, and accent hex swatches.
func ExtraHexSwatches() []Swatch { return slices.Clone(extraHexSwatches) }

func buildSwatches(opts Options) []Swatch {
	var out []Swatch
	if len(opts.Swatches) > 0 {
		out = slices.Clone(opts.Swatches)
	} else {
		out = slices.Clone(semanticSwatches)
		if opts.HexMode {
			out = append(out, extraHexSwatches...)
		}
	}
	if opts.HexMode {
		if norm, ok := NormalizeHex(opts.Current); ok {
			if !slices.ContainsFunc(out, func(s Swatch) bool { return strings.EqualFold(s.Hex, norm) }) {
				out = append([]Swatch{{Name: "current", Hex: norm, Group: "Current"}}, out...)
			}
		}
		return out
	}
	for _, opt := range opts.ExtraOptions {
		opt = strings.TrimSpace(opt)
		if opt == "" {
			continue
		}
		if !slices.ContainsFunc(out, func(s Swatch) bool { return strings.EqualFold(s.Name, opt) }) {
			out = append(out, Swatch{Name: opt, Hex: HexOfColor(screen.DefaultPalette().SemanticColor(opt)), Group: "Options"})
		}
	}
	return out
}

// NormalizeHex parses "#RGB" or "#RRGGBB" (with or without leading '#') into uppercase "#RRGGBB".
func NormalizeHex(raw string) (string, bool) {
	s := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(raw), "#"))
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) != 6 {
		return "", false
	}
	if screen.Hex("#" + s).IsDefault() {
		return "", false
	}
	return "#" + strings.ToUpper(s), true
}

// HexOfColor formats an RGB vt.Color as "#RRGGBB" (falling back to "#94A3B8" for non-RGB colors).
func HexOfColor(c vt.Color) string {
	if !c.IsRGB() {
		return "#94A3B8"
	}
	r, g, b := c.Components()
	return fmt.Sprintf("#%02X%02X%02X", r, g, b)
}

// SwatchColor resolves sw to a TrueColor vt.Color under pal (preferring sw.Hex in hexMode,
// or pal.SemanticColor(sw.Name) in semantic mode).
func SwatchColor(sw Swatch, hexMode bool, pal screen.Palette) vt.Color {
	if hexMode {
		if c := screen.Hex(sw.Hex); !c.IsDefault() {
			return c
		}
	}
	if c := pal.SemanticColor(sw.Name); c != pal.TextDim {
		return c
	}
	if c := screen.Hex(sw.Hex); !c.IsDefault() {
		return c
	}
	return pal.TextDim
}

// ContrastFG chooses a high-contrast dark or light foreground color for text drawn over bg.
func ContrastFG(bg vt.Color, pal screen.Palette) vt.Color {
	if !bg.IsRGB() {
		return pal.Text
	}
	r, g, b := bg.Components()
	if (299*int(r)+587*int(g)+114*int(b))/1000 >= 140 {
		return screen.Hex("#0B1120")
	}
	return screen.Hex("#F8FAFC")
}

package pill

import (
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mattn/go-runewidth"
	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/screen"
)

// Zero-width inline marker runes allow wrapped/truncated text pipelines to carry
// embedded pill boundaries without altering display column width.
const (
	inlineBitZero = '\u206a'
	inlineBitOne  = '\u206b'
	inlineOpens   = '\u206c'
	inlineCloses  = '\u206d'
	inlineAltMark = '\u206e'
)

const maxShortFileName = 24

// EncodeInline wraps label in zero-width inline markers tagged with index (>= 0).
// When alt is true, the alternate (e.g. file attachment) marker is emitted instead of an index.
func EncodeInline(index int, alt bool, label string) string {
	var b strings.Builder
	b.WriteRune(inlineOpens)
	if alt {
		b.WriteRune(inlineAltMark)
	} else {
		for n := index; n > 0; n >>= 1 {
			b.WriteRune(rune(inlineBitZero + n&1))
		}
	}
	b.WriteString(label)
	b.WriteRune(inlineCloses)
	return b.String()
}

// HasInline reports whether line contains any encoded inline pill markers.
func HasInline(line string) bool { return strings.ContainsRune(line, inlineOpens) }

// StripInline removes all zero-width inline pill marker runes from line.
func StripInline(line string) string {
	return strings.Map(func(r rune) rune {
		if r >= inlineBitZero && r <= inlineAltMark {
			return -1
		}
		return r
	}, line)
}

// CarryInline closes any inline pill left open at the end of a wrapped line and re-opens
// it at the beginning of the next line so each line can be painted independently.
func CarryInline(lines []string) []string {
	open := ""
	for i, line := range lines {
		if open != "" {
			lines[i] = open + line
		}
		if at := strings.LastIndexFunc(line, func(r rune) bool { return r == inlineOpens || r == inlineCloses }); at >= 0 {
			open = ""
			if strings.HasPrefix(line[at:], string(inlineOpens)) {
				_, _, label := decodeInlineMark(line[at+len(string(inlineOpens)):])
				open = line[at : len(line)-len(label)]
			}
		}
		if open != "" {
			lines[i] += string(inlineCloses)
		}
	}
	return lines
}

func decodeInlineMark(s string) (index int, alt bool, rest string) {
	if rest, ok := strings.CutPrefix(s, string(inlineAltMark)); ok {
		return 0, true, rest
	}
	bit := 0
	for i, r := range s {
		if r != inlineBitZero && r != inlineBitOne {
			return index, false, s[i:]
		}
		index |= int(r-inlineBitZero) << bit
		bit++
	}
	return index, false, ""
}

// InlineLook configures how DrawInline paints plain text and embedded inline pills.
type InlineLook struct {
	FG, BG vt.Color
	Attrs  vt.Attr
	Cut    bool // truncate the line with "…" when wider than w
	// Plain, when set, paints plain text runs between inline pills and returns the next X column.
	Plain func(x, y, w int, text string) int
	// Resolve returns the Pill presentation (colors, focus, optional HitZone) for an inline marker.
	// When nil, alt pills draw with AccentColors and indexed pills draw Cyan on SurfaceHi (bold+underline).
	Resolve func(index int, alt bool, label string, pal screen.Palette) (fg, bg vt.Color, attrs vt.Attr, hit screen.HitZone)
}

// DrawInline paints a line encoded with EncodeInline inside [x, x+w), emitting hit zones
// for resolved pills, and returns the ending column.
func DrawInline(scr *screen.Screen, x, y, w int, line string, look InlineLook, pal screen.Palette) int {
	if scr == nil || w <= 0 {
		return x
	}
	if look.Cut && runewidth.StringWidth(line) > w {
		line = runewidth.Truncate(line, w, "…")
	}
	right := x + w
	for line != "" && x < right {
		plain, rest, found := strings.Cut(line, string(inlineOpens))
		if look.Plain != nil {
			x = look.Plain(x, y, right-x, plain)
		} else {
			x = scr.DrawText(x, y, right-x, plain, look.FG, look.BG, look.Attrs)
		}
		if !found || x >= right {
			break
		}
		index, alt, rest := decodeInlineMark(rest)
		label, after, _ := strings.Cut(rest, string(inlineCloses))
		line = after

		var fg, bg vt.Color
		var attrs vt.Attr
		var hit screen.HitZone
		if look.Resolve != nil {
			fg, bg, attrs, hit = look.Resolve(index, alt, label, pal)
		} else if alt {
			fg, bg = AccentColors(pal)
			attrs = vt.AttrBold
		} else {
			fg, bg, attrs = pal.Cyan, pal.SurfaceHi, vt.AttrBold|vt.AttrUnderline
		}
		from := x
		x = scr.DrawText(x, y, right-x, label, fg, bg, attrs)
		if x > from && hit.Kind != "" {
			hit.Rect = screen.Rect{X: from, Y: y, W: x - from, H: 1}
			scr.AddHit(hit)
		}
	}
	return x
}

// FileToken describes one whitespace-delimited @/path or @~/path file attachment mention in text.
// Start and End are byte offsets into text.
type FileToken struct {
	Start, End  int
	Path, Label string
}

// FindFileTokens locates all whitespace-delimited @/<abs_path> or @~/<path> tokens in text.
func FindFileTokens(text string) []FileToken {
	if !strings.Contains(text, "@/") && !strings.Contains(text, "@~/") {
		return nil
	}
	var out []FileToken
	for at := 0; at < len(text); {
		r, size := utf8.DecodeRuneInString(text[at:])
		if unicode.IsSpace(r) {
			at += size
			continue
		}
		end := len(text)
		if n := strings.IndexFunc(text[at:], unicode.IsSpace); n >= 0 {
			end = at + n
		}
		if path, ok := strings.CutPrefix(text[at:end], "@"); ok && isFilePath(path) {
			out = append(out, FileToken{
				Start: at,
				End:   end,
				Path:  path,
				Label: "📎 " + ShortFileName(filepath.Base(path)),
			})
		}
		at = end
	}
	return out
}

func isFilePath(path string) bool {
	if !strings.HasPrefix(path, "/") && !strings.HasPrefix(path, "~/") || strings.HasSuffix(path, "/") {
		return false
	}
	base := filepath.Base(path)
	return base != "." && base != "/" && base != "~"
}

// ShortFileName strips a leading YYYYMMDD-HHMMSS-<8hex>- timestamp (if present)
// and shortens long file basenames while preserving their extension.
func ShortFileName(base string) string {
	name := StripFileStamp(base)
	runes := []rune(name)
	if len(runes) <= maxShortFileName {
		return name
	}
	ext := filepath.Ext(name)
	if n := len([]rune(ext)); n > 0 && n < maxShortFileName-4 {
		return string(runes[:maxShortFileName-n-1]) + "…" + ext
	}
	return string(runes[:maxShortFileName-1]) + "…"
}

// StripFileStamp turns "20261224-165439-a1b2c3d4-diagram.png" into "diagram.png" and
// "clipboard-20261224-165439-a1b2c3d4.png" into "clipboard-a1b2c3d4.png".
func StripFileStamp(base string) string {
	if hasTimeHexStamp(base) && len(base) > 25 && base[24] == '-' {
		return base[25:]
	}
	if rest, ok := strings.CutPrefix(base, "clipboard-"); ok && hasTimeHexStamp(rest) {
		return "clipboard-" + rest[16:]
	}
	return base
}

func hasTimeHexStamp(s string) bool {
	return len(s) >= 24 && allRunes(s[0:8], isDigitRune) && s[8] == '-' &&
		allRunes(s[9:15], isDigitRune) && s[15] == '-' && allRunes(s[16:24], isHexRune)
}

func isDigitRune(r rune) bool { return r >= '0' && r <= '9' }
func isHexRune(r rune) bool {
	return isDigitRune(r) || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')
}
func allRunes(s string, ok func(rune) bool) bool {
	return !strings.ContainsFunc(s, func(r rune) bool { return !ok(r) })
}

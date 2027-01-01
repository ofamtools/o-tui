// Package contextmenu renders a reusable right-click-style popover menu pairing a
// multi-column action grid (compact 2-character colored tiles up to 6+ columns, or
// expanded multi-column labeled buttons) with a Dashboard-style live hover Inspector panel
// explaining what each hovered or focused action will do.
package contextmenu

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/mattn/go-runewidth"
	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/pill"
	"ofam.dev/o-tui/screen"
)

// StyleMode switches the action grid between compact 2-char colored tiles and expanded labeled buttons.
type StyleMode string

const (
	ModeTiles   StyleMode = "tiles"
	ModeButtons StyleMode = "buttons"
)

// InspectorSide places the live hover Inspector panel on the right or left of the action grid.
type InspectorSide string

const (
	InspectorRight InspectorSide = "right"
	InspectorLeft  InspectorSide = "left"
)

// Hit zone kinds emitted by Draw.
const (
	HitKindItem  = "ctxmenu_item"
	HitKindMode  = "ctxmenu_mode"
	HitKindClose = "ctxmenu_close"
	HitKindBody  = "ctxmenu_body"
)

// Item represents one contextual action inside the menu grid.
type Item struct {
	ID          string
	Label       string
	Description string
	Glyph       string
	Code        string // optional 2-char tile code (e.g. "+n", "★s"); derived from Glyph+Key if empty
	Key         string
	Group       string // section heading (e.g. ContextChain scope title)
	GroupCue    string // short badge cue (e.g. "THIS RECORD", "RELATED", "THIS PAGE", "GLOBAL")
	GroupTone   string // semantic color tone for the group header
	Tone        string
	Destructive bool
}

// Config configures a Menu without hardcoded policy constants.
type Config struct {
	Title         string
	TargetLabel   string
	TargetBadge   string
	TargetTone    string
	Mode          StyleMode
	TileCols      int           // columns in ModeTiles (default 6)
	ButtonCols    int           // columns in ModeButtons (default 2)
	TileWidth     int           // inner rune width of each compact tile (default 2)
	InspectorSide InspectorSide // right (default) or left
	AnchorX       int           // optional pointer/badge X anchor (-1 = centered)
	AnchorY       int           // optional pointer/badge Y anchor (-1 = centered)
	Items         []Item
}

// Menu holds the strictly encapsulated interactive state of an open context menu popover.
type Menu struct {
	title         string
	targetLabel   string
	targetBadge   string
	targetTone    string
	mode          StyleMode
	tileCols      int
	buttonCols    int
	tileWidth     int
	inspectorSide InspectorSide
	anchorX       int
	anchorY       int
	items         []Item
	cursor        int // keyboard focus index
	hovered       int // mouse hover index (-1 when none)
	scrollRow     int
	lastCols      int
	lastRows      [][]int // laid-out grid rows (each entry holds item indices on that row)
	lastRect      screen.Rect
}

// New constructs an interactive context Menu from cfg.
func New(cfg Config) *Menu {
	mode := cfg.Mode
	if mode != ModeButtons {
		mode = ModeTiles
	}
	tileCols := cfg.TileCols
	if tileCols <= 0 {
		tileCols = 6
	}
	buttonCols := cfg.ButtonCols
	if buttonCols <= 0 {
		buttonCols = 2
	}
	tileW := cfg.TileWidth
	if tileW <= 0 {
		tileW = 2
	}
	side := cfg.InspectorSide
	if side != InspectorLeft {
		side = InspectorRight
	}
	ax, ay := cfg.AnchorX, cfg.AnchorY
	if ax == 0 && ay == 0 {
		ax, ay = -1, -1
	}
	return &Menu{
		title:         cmp.Or(strings.TrimSpace(cfg.Title), "Actions"),
		targetLabel:   strings.TrimSpace(cfg.TargetLabel),
		targetBadge:   strings.TrimSpace(cfg.TargetBadge),
		targetTone:    cmp.Or(strings.TrimSpace(cfg.TargetTone), "violet"),
		mode:          mode,
		tileCols:      tileCols,
		buttonCols:    buttonCols,
		tileWidth:     tileW,
		inspectorSide: side,
		anchorX:       ax,
		anchorY:       ay,
		items:         slices.Clone(cfg.Items),
		cursor:        0,
		hovered:       -1,
		lastCols:      tileCols,
	}
}

// ParseStyleMode normalizes a setting string into ModeTiles or ModeButtons.
func ParseStyleMode(raw string) StyleMode {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "buttons", "button", "full":
		return ModeButtons
	default:
		return ModeTiles
	}
}

// ParseInspectorSide normalizes a setting string into InspectorRight or InspectorLeft.
func ParseInspectorSide(raw string) InspectorSide {
	if strings.EqualFold(strings.TrimSpace(raw), "left") {
		return InspectorLeft
	}
	return InspectorRight
}

// Title returns the menu header title.
func (m *Menu) Title() string { return m.title }

// TargetLabel returns the focused row/record label shown in the Inspector.
func (m *Menu) TargetLabel() string { return m.targetLabel }

// TargetBadge returns the focused row/record kind/status badge shown in the Inspector.
func (m *Menu) TargetBadge() string { return m.targetBadge }

// TargetTone returns the semantic color token for the target record.
func (m *Menu) TargetTone() string { return m.targetTone }

// Mode returns ModeTiles or ModeButtons.
func (m *Menu) Mode() StyleMode { return m.mode }

// SetMode switches between ModeTiles and ModeButtons.
func (m *Menu) SetMode(mode StyleMode) {
	if mode != ModeButtons {
		mode = ModeTiles
	}
	m.mode = mode
	m.scrollRow = 0
}

// ToggleMode flips between ModeTiles and ModeButtons and returns the new mode.
func (m *Menu) ToggleMode() StyleMode {
	if m.mode == ModeButtons {
		m.SetMode(ModeTiles)
	} else {
		m.SetMode(ModeButtons)
	}
	return m.mode
}

// TileCols returns the configured tile column count.
func (m *Menu) TileCols() int { return m.tileCols }

// ButtonCols returns the configured button column count.
func (m *Menu) ButtonCols() int { return m.buttonCols }

// TileWidth returns the configured inner character width of each compact tile.
func (m *Menu) TileWidth() int { return m.tileWidth }

// InspectorSide returns InspectorRight or InspectorLeft.
func (m *Menu) InspectorSide() InspectorSide { return m.inspectorSide }

// Anchor returns the menu's optional anchor coordinates (-1, -1 when centered).
func (m *Menu) Anchor() (int, int) { return m.anchorX, m.anchorY }

// Items returns a defensive copy of all action items.
func (m *Menu) Items() []Item { return slices.Clone(m.items) }

// Count returns the number of items in the menu.
func (m *Menu) Count() int { return len(m.items) }

// Cursor returns the active keyboard focus index.
func (m *Menu) Cursor() int { return m.cursor }

// Hovered returns the currently mouse-hovered item index, or -1 if none.
func (m *Menu) Hovered() int { return m.hovered }

// SetHovered updates the hovered item index and reports whether it changed.
func (m *Menu) SetHovered(idx int) bool {
	if idx < 0 || idx >= len(m.items) {
		idx = -1
	}
	if m.hovered == idx {
		return false
	}
	m.hovered = idx
	return true
}

// ActiveItem returns the item currently shown in the Dashboard-style Inspector
// (the hovered item takes priority over keyboard focus so pointer exploration is instant).
func (m *Menu) ActiveItem() (Item, int, bool) {
	if len(m.items) == 0 {
		return Item{}, -1, false
	}
	if m.hovered >= 0 && m.hovered < len(m.items) {
		return m.items[m.hovered], m.hovered, true
	}
	idx := max(0, min(m.cursor, len(m.items)-1))
	return m.items[idx], idx, true
}

// SelectedItem returns the currently focused item (or hovered if clicked).
func (m *Menu) SelectedItem() (Item, bool) {
	if len(m.items) == 0 {
		return Item{}, false
	}
	idx := max(0, min(m.cursor, len(m.items)-1))
	return m.items[idx], true
}

// ItemAt returns the item at idx if in range.
func (m *Menu) ItemAt(idx int) (Item, bool) {
	if idx < 0 || idx >= len(m.items) {
		return Item{}, false
	}
	return m.items[idx], true
}

// Move moves keyboard focus in the multi-column grid by (dx columns, dy rows).
func (m *Menu) Move(dx, dy int) {
	n := len(m.items)
	if n == 0 {
		return
	}
	m.hovered = -1 // keyboard navigation takes over inspector preview
	if dx != 0 {
		next := m.cursor + dx
		if next < 0 {
			next = n - 1
		} else if next >= n {
			next = 0
		}
		m.cursor = next
		return
	}
	if dy != 0 {
		if len(m.lastRows) > 0 {
			curRow, curCol := 0, 0
			for ri, row := range m.lastRows {
				for ci, idx := range row {
					if idx == m.cursor {
						curRow, curCol = ri, ci
					}
				}
			}
			newRow := (curRow + dy + len(m.lastRows)) % len(m.lastRows)
			target := m.lastRows[newRow]
			if len(target) > 0 {
				m.cursor = target[min(curCol, len(target)-1)]
			}
			return
		}
		cols := max(1, m.lastCols)
		row := m.cursor / cols
		col := m.cursor % cols
		totalRows := (n + cols - 1) / cols
		newRow := (row + dy + totalRows) % totalRows
		next := newRow*cols + col
		if next >= n {
			next = n - 1
		}
		m.cursor = next
	}
}

// Scroll adjusts the visible grid row offset by delta.
func (m *Menu) Scroll(delta int) {
	if len(m.items) == 0 {
		return
	}
	totalLines := max(1, len(m.lastRows)*2)
	m.scrollRow = max(0, min(m.scrollRow+delta, max(0, totalLines-1)))
}

// ScrollRow returns the current top visible grid line offset.
func (m *Menu) ScrollRow() int { return m.scrollRow }

// Rect returns the last rendered outer bounding rectangle of the popover.
func (m *Menu) Rect() screen.Rect { return m.lastRect }

func (m *Menu) recordLayout(cols int, rect screen.Rect, itemRows [][]int, cursorLine, visibleLines int) {
	m.lastCols = max(1, cols)
	m.lastRect = rect
	m.lastRows = itemRows
	if len(m.items) == 0 || visibleLines <= 0 {
		m.scrollRow = 0
		return
	}
	if cursorLine < m.scrollRow {
		m.scrollRow = max(0, cursorLine-1)
	} else if cursorLine >= m.scrollRow+visibleLines {
		m.scrollRow = max(0, cursorLine-visibleLines+1)
	}
}

// TileText formats the compact 2-char (or TileWidth-char) face of an action tile.
func TileText(it Item, tileWidth int) string {
	if tileWidth <= 0 {
		tileWidth = 2
	}
	if code := strings.TrimSpace(it.Code); code != "" {
		return fitCellWidth(code, tileWidth)
	}
	g := strings.TrimSpace(it.Glyph)
	if g == "" {
		g = "●"
	}
	if tileWidth == 1 {
		return fitCellWidth(g, 1)
	}
	// For 2+ char tiles, pair the semantic glyph with its 1-char shortcut when available (e.g. "+n", "★s", "✎e"),
	// or a concise initial from its label so every tile is scannable AND easy to hit with the mouse.
	k := strings.TrimSpace(it.Key)
	if utf8.RuneCountInString(k) == 1 && runewidth.StringWidth(k) == 1 {
		return fitCellWidth(g+k, tileWidth)
	}
	if r, _ := utf8.DecodeRuneInString(strings.ToLower(strings.TrimSpace(it.Label))); r != 0 && r != utf8.RuneError && runewidth.RuneWidth(r) == 1 {
		return fitCellWidth(g+string(r), tileWidth)
	}
	return fitCellWidth(g, tileWidth)
}

func fitCellWidth(s string, width int) string {
	if width <= 0 {
		return ""
	}
	var b strings.Builder
	w := 0
	for _, r := range s {
		rw := max(1, runewidth.RuneWidth(r))
		if w+rw > width {
			break
		}
		b.WriteRune(r)
		w += rw
	}
	for w < width {
		b.WriteByte(' ')
		w++
	}
	return b.String()
}

// Draw renders the multi-column Context Menu popover and its Dashboard-style side Inspector
// inside bounds, returning the final placed popover screen.Rect.
func Draw(s *screen.Screen, bounds screen.Rect, m *Menu, scope string, pal screen.Palette) screen.Rect {
	if s == nil || m == nil || bounds.W < 24 || bounds.H < 8 {
		return screen.Rect{}
	}
	if scope == "" {
		scope = "modal"
	}

	items := m.Items()
	mode := m.Mode()
	tileW := m.TileWidth()
	inspSide := m.InspectorSide()

	// Determine popover geometry: generous split when screen allows (multi-column grid + Dashboard-style Inspector).
	showInspector := bounds.W >= 54
	inspW := 0
	if showInspector {
		inspW = min(38, max(24, bounds.W*34/100))
	}

	var cols, cellW, gridW int
	if mode == ModeTiles {
		cellW = tileW + 2 // 1-cell padding each side -> 2-char tile draws as 4-cell clickable block
		maxFitCols := max(2, (bounds.W-inspW-6)/(cellW+1))
		cols = min(m.TileCols(), maxFitCols)
		if len(items) > 0 && len(items) < cols {
			cols = max(2, len(items))
		}
		gridW = cols*(cellW+1) + 2
		gridW = max(gridW, 24)
	} else {
		cols = min(m.ButtonCols(), max(1, (bounds.W-inspW-6)/18))
		if cols < 1 {
			cols = 1
		}
		cellW = max(14, min(24, (bounds.W-inspW-8)/cols))
		gridW = cols*(cellW+1) + 2
	}

	totalW := min(bounds.W-2, gridW+inspW+3)
	if showInspector {
		gridW = max(16, totalW-inspW-3)
		if mode == ModeTiles {
			cols = max(1, min(m.TileCols(), (gridW-1)/(cellW+1)))
		} else {
			cols = max(1, min(m.ButtonCols(), (gridW-1)/15))
			cellW = max(12, (gridW-1-cols)/cols)
		}
	}

	gridLines, itemRows, cursorLine := buildGridLines(items, max(1, cols), mode, m.Cursor())
	gridContentH := max(1, len(gridLines))
	wantH := max(10, min(bounds.H-2, gridContentH+4))

	// Anchor near clicked row/badge when Anchor() is set, clamping cleanly inside bounds.
	ax, ay := m.Anchor()
	x := bounds.X + (bounds.W-totalW)/2
	y := bounds.Y + (bounds.H-wantH)/2
	if ax >= 0 && ay >= 0 {
		x = min(max(bounds.X+1, ax-totalW/3), bounds.X+bounds.W-totalW-1)
		if ay+1+wantH <= bounds.Y+bounds.H {
			y = ay + 1
		} else if ay-wantH >= bounds.Y {
			y = ay - wantH
		} else {
			y = max(bounds.Y+1, bounds.Y+bounds.H-wantH-1)
		}
	}
	rect := screen.Rect{X: x, Y: y, W: totalW, H: wantH}
	innerH := max(1, rect.H-3)
	m.recordLayout(cols, rect, itemRows, cursorLine, innerH)

	// Outer popover frame with backdrop hit zone so clicks inside don't dismiss the menu.
	s.DrawBox(rect, pal.Focus, pal.Surface, true)
	s.AddHit(screen.HitZone{Scope: scope, Kind: HitKindBody, ID: "body", Rect: rect})

	// Top header embedded into top border: `··· <Title>` on left, `[Tiles | Buttons]` & `[✕]` on right.
	hdrY := rect.Y
	leftX := rect.X + 2
	rightX := rect.X + rect.W - 2

	closeW := 3
	if rightX-closeW > leftX+10 {
		rightX -= closeW
		pill.Draw(s, rightX, hdrY, rightX+closeW, pill.Pill{
			Label: "✕",
			Tone:  "muted",
			Hit:   screen.HitZone{Scope: scope, Kind: HitKindClose, ID: "close"},
		}, pill.Style{Variant: pill.VariantInline, RowBG: pal.Surface}, pal)
		rightX--
	}

	modeLabel := fmt.Sprintf("Tiles · %d-col", cols)
	if mode == ModeButtons {
		modeLabel = "Buttons"
	}
	modePill := pill.Pill{
		Label: modeLabel,
		Tone:  "cyan",
		Hit:   screen.HitZone{Scope: scope, Kind: HitKindMode, ID: string(mode)},
	}
	modeW := pill.Measure(modePill, pill.Style{Variant: pill.VariantBadge})
	if rightX-modeW > leftX+10 {
		rightX -= modeW
		pill.Draw(s, rightX, hdrY, rightX+modeW, modePill, pill.Style{Variant: pill.VariantBadge, RowBG: pal.Surface}, pal)
		rightX--
	}

	hdrText := " ··· " + m.Title() + " "
	s.DrawTruncated(leftX, hdrY, max(0, rightX-leftX), hdrText, pal.Text, pal.Surface, vt.AttrBold)

	// Split body into Grid Rect + optional Dashboard-style Inspector Rect.
	innerY := rect.Y + 2
	var gridRect, inspRect screen.Rect
	var divX int
	if showInspector {
		if inspSide == InspectorLeft {
			inspRect = screen.Rect{X: rect.X + 2, Y: innerY, W: inspW - 2, H: innerH}
			divX = rect.X + inspW + 1
			gridRect = screen.Rect{X: divX + 2, Y: innerY, W: rect.X + rect.W - (divX + 3), H: innerH}
		} else {
			gridRect = screen.Rect{X: rect.X + 2, Y: innerY, W: gridW - 1, H: innerH}
			divX = gridRect.X + gridRect.W + 1
			inspRect = screen.Rect{X: divX + 2, Y: innerY, W: max(1, rect.X+rect.W-(divX+3)), H: innerH}
		}
		s.DrawVLine(divX, rect.Y+1, rect.H-2, pal.Border, pal.Surface)
	} else {
		gridRect = screen.Rect{X: rect.X + 2, Y: innerY, W: rect.W - 4, H: innerH}
	}

	drawGrid(s, gridRect, m, items, gridLines, cellW, tileW, scope, pal)
	if showInspector {
		drawInspector(s, inspRect, m, pal)
	}

	return rect
}

type gridLine struct {
	header    bool
	blank     bool
	group     string
	groupCue  string
	groupTone string
	indices   []int
}

func buildGridLines(items []Item, cols int, mode StyleMode, cursor int) (lines []gridLine, itemRows [][]int, cursorLine int) {
	if len(items) == 0 || cols <= 0 {
		return nil, nil, 0
	}
	hasGroups := false
	for _, it := range items {
		if strings.TrimSpace(it.Group) != "" || strings.TrimSpace(it.GroupCue) != "" {
			hasGroups = true
			break
		}
	}

	flushChunk := func(chunk []int) {
		for start := 0; start < len(chunk); start += cols {
			end := min(len(chunk), start+cols)
			row := chunk[start:end]
			lineIdx := len(lines)
			for _, idx := range row {
				if idx == cursor {
					cursorLine = lineIdx
				}
			}
			itemRows = append(itemRows, row)
			lines = append(lines, gridLine{indices: row})
			if mode == ModeTiles {
				lines = append(lines, gridLine{blank: true})
			}
		}
	}

	if !hasGroups {
		all := make([]int, len(items))
		for i := range items {
			all[i] = i
		}
		flushChunk(all)
		return lines, itemRows, cursorLine
	}

	var curGroup, curCue, curTone string
	var chunk []int
	emitGroup := func() {
		if len(chunk) == 0 {
			return
		}
		if len(lines) > 0 && !lines[len(lines)-1].blank {
			lines = append(lines, gridLine{blank: true})
		}
		lines = append(lines, gridLine{
			header:    true,
			group:     curGroup,
			groupCue:  curCue,
			groupTone: curTone,
		})
		flushChunk(chunk)
		chunk = nil
	}

	for i, it := range items {
		grp := strings.TrimSpace(it.Group)
		cue := strings.TrimSpace(it.GroupCue)
		key := cue + "|" + grp
		prevKey := curCue + "|" + curGroup
		if len(chunk) > 0 && key != prevKey {
			emitGroup()
		}
		if len(chunk) == 0 {
			curGroup = grp
			curCue = cue
			curTone = cmp.Or(strings.TrimSpace(it.GroupTone), it.Tone, "muted")
		}
		chunk = append(chunk, i)
	}
	emitGroup()
	return lines, itemRows, cursorLine
}

func drawGrid(s *screen.Screen, area screen.Rect, m *Menu, items []Item, lines []gridLine, cellW, tileW int, scope string, pal screen.Palette) {
	if len(items) == 0 {
		s.DrawTruncated(area.X, area.Y, area.W, "No actions available here", pal.Muted, pal.Surface, vt.AttrItalic)
		return
	}
	mode := m.Mode()
	cursor := m.Cursor()
	hovered := m.Hovered()
	startLine := min(m.ScrollRow(), max(0, len(lines)-1))

	for row := 0; row < area.H && startLine+row < len(lines); row++ {
		gl := lines[startLine+row]
		y := area.Y + row
		if gl.blank {
			continue
		}
		if gl.header {
			hx := area.X
			hdrTone := cmp.Or(gl.groupTone, "muted")
			if gl.groupCue != "" {
				hx = pill.Draw(s, hx, y, area.X+area.W, pill.Pill{
					Label: gl.groupCue,
					Tone:  hdrTone,
				}, pill.Style{Variant: pill.VariantInline, RowBG: pal.Surface, Bold: true}, pal) + 1
			}
			if gl.group != "" && !strings.EqualFold(gl.group, gl.groupCue) && hx < area.X+area.W {
				fg := pill.NonFocusColor(pal.SemanticColor(hdrTone), pal.TextDim, pal)
				hx = s.DrawTruncated(hx, y, area.X+area.W-hx, gl.group+" ", fg, pal.Surface, vt.AttrBold)
			}
			if hx < area.X+area.W {
				s.DrawHLine(hx, y, area.X+area.W-hx, pal.Border, pal.Surface)
			}
			continue
		}
		for c, idx := range gl.indices {
			it := items[idx]
			x := area.X + c*(cellW+1)
			if x >= area.X+area.W {
				break
			}
			maxX := min(area.X+area.W, x+cellW)
			isFocus := idx == cursor && hovered < 0
			isHover := idx == hovered
			tone := cmp.Or(it.Tone, "cyan")
			if it.Destructive {
				tone = "rose"
			}

			if mode == ModeTiles {
				face := TileText(it, tileW)
				pill.Draw(s, x, y, maxX, pill.Pill{
					Label:      face,
					Tone:       tone,
					Focused:    isFocus,
					Emphasized: isHover,
					Hit:        screen.HitZone{Scope: scope, Kind: HitKindItem, ID: it.ID, Index: idx},
				}, pill.Style{
					Variant:       pill.VariantBadge,
					PadX:          1,
					RowBG:         pal.Surface,
					Bold:          isFocus || isHover,
					AllowTruncate: true,
				}, pal)
			} else {
				label := fitCellWidth(it.Label, max(4, cellW-4))
				pill.Draw(s, x, y, maxX, pill.Pill{
					Icon:       it.Glyph,
					Label:      strings.TrimRight(label, " "),
					Tone:       tone,
					Focused:    isFocus,
					Emphasized: isHover,
					Hit:        screen.HitZone{Scope: scope, Kind: HitKindItem, ID: it.ID, Index: idx},
				}, pill.Style{
					Variant:       pill.VariantInline,
					PadX:          1,
					RowBG:         pal.Surface,
					Bold:          isFocus || isHover,
					AllowTruncate: true,
				}, pal)
			}
		}
	}
}

func drawInspector(s *screen.Screen, area screen.Rect, m *Menu, pal screen.Palette) {
	if area.W < 8 || area.H < 4 {
		return
	}
	y := area.Y
	bottom := area.Y + area.H

	// 1. Target record context header (mirrors Dashboard Inspector top context).
	if m.TargetLabel() != "" && y < bottom {
		tx := area.X
		if badge := m.TargetBadge(); badge != "" {
			tx = pill.Draw(s, tx, y, area.X+area.W, pill.Pill{
				Label: badge,
				Tone:  m.TargetTone(),
			}, pill.Style{Variant: pill.VariantInline, RowBG: pal.Surface}, pal) + 1
		}
		if tx < area.X+area.W {
			s.DrawTruncated(tx, y, area.X+area.W-tx, m.TargetLabel(), pal.Muted, pal.Surface, 0)
		}
		y++
		if y < bottom {
			s.DrawHLine(area.X, y, area.W, pal.Border, pal.Surface)
			y++
		}
	}

	it, _, ok := m.ActiveItem()
	if !ok {
		s.DrawTruncated(area.X, y, area.W, "Hover any tile to inspect what it will do", pal.Muted, pal.Surface, vt.AttrItalic)
		return
	}

	// 2. Action title with glyph & semantic tone.
	tone := cmp.Or(it.Tone, "cyan")
	if it.Destructive {
		tone = "rose"
	}
	titleFG := pill.NonFocusColor(pal.SemanticColor(tone), pal.Cyan, pal)
	title := it.Label
	if it.Glyph != "" {
		title = it.Glyph + " " + title
	}
	for _, line := range wrapLines(title, area.W) {
		if y >= bottom {
			break
		}
		s.DrawTruncated(area.X, y, area.W, line, titleFG, pal.Surface, vt.AttrBold)
		y++
	}

	// 3. Metadata pills (Group, Key, Destructive warning — Dashboard Inspector style).
	if y < bottom {
		px := area.X
		if it.Group != "" {
			px = pill.Draw(s, px, y, area.X+area.W, pill.Pill{
				Label: it.Group,
				Tone:  tone,
			}, pill.Style{Variant: pill.VariantInline, RowBG: pal.Surface}, pal) + 1
		}
		if it.Key != "" && px < area.X+area.W {
			px = pill.Draw(s, px, y, area.X+area.W, pill.Pill{
				Label: it.Key,
				Tone:  "amber",
			}, pill.Style{Variant: pill.VariantInline, RowBG: pal.Surface, Bold: true}, pal) + 1
		}
		if it.Destructive && px < area.X+area.W {
			pill.Draw(s, px, y, area.X+area.W, pill.Pill{
				Label:      "destructive",
				Tone:       "rose",
				Emphasized: true,
			}, pill.Style{Variant: pill.VariantInline, RowBG: pal.Surface}, pal)
		}
		y += 2
	}

	// 4. Full wrapped description explaining what this action will do.
	desc := cmp.Or(strings.TrimSpace(it.Description), fmt.Sprintf("Run %s", it.Label))
	for _, line := range wrapLines(desc, area.W) {
		if y >= bottom-1 {
			break
		}
		s.DrawTruncated(area.X, y, area.W, line, pal.TextDim, pal.Surface, 0)
		y++
	}

	// 5. Quiet action footer at bottom of Inspector.
	if bottom-1 > y {
		s.DrawTruncated(area.X, bottom-1, area.W, "Click tile to run", pal.Muted, pal.Surface, vt.AttrItalic)
	}
}

func wrapLines(text string, maxW int) []string {
	if maxW <= 1 || text == "" {
		return nil
	}
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}
	var lines []string
	cur := words[0]
	for _, w := range words[1:] {
		if runewidth.StringWidth(cur)+1+runewidth.StringWidth(w) <= maxW {
			cur += " " + w
		} else {
			lines = append(lines, cur)
			cur = w
		}
	}
	lines = append(lines, cur)
	return lines
}

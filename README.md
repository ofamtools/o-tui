<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner-dark.svg">
    <img alt="o-tui" src="assets/banner-light.svg" width="760">
  </picture>
  <br>
  <a href="https://github.com/ofamtools/o-tui/releases"><img alt="Latest release" src="https://img.shields.io/github/v/release/ofamtools/o-tui"></a>
  <a href="https://pkg.go.dev/ofam.dev/o-tui"><img alt="Go Reference" src="https://pkg.go.dev/badge/ofam.dev/o-tui.svg"></a>
  <a href="go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/ofamtools/o-tui"></a>
  <a href="https://ofam.dev/o-tui/"><img alt="ofam.dev" src="https://img.shields.io/badge/ofam.dev-o--tui-ffb43a?labelColor=2a1a12"></a>
</p>

<p align="center">
  <strong>o-tui</strong> is a complete, zero-BubbleTea declarative terminal UI engine for Go — combining a double-buffered cell framebuffer, data-driven modal keymaps, pure presenters, a 10-primitive view compiler, and production widgets.
</p>

Built for keyboard-first modal terminal applications where layout, keybindings, and focus contracts stay declarative and strictly separated from I/O.

Module `ofam.dev/o-tui` · requires Go 1.26 or newer · [API Reference](API.md).

## Install

```sh
go get ofam.dev/o-tui@latest
```

## Package Map

`o-tui` ships **25** focused Go packages:

| Package | Responsibility |
| --- | --- |
| `ofam.dev/o-tui/key` | Terminal input decoder for Kitty CSI-u, xterm `modifyOtherKeys`, SGR/X10 mouse, bracketed paste, and key sequences |
| `ofam.dev/o-tui/keymap` | Data-driven modal key resolver with stackable minor modes, chords, `when` guards, `ContextChain` priority, and gap/clash analysis |
| `ofam.dev/o-tui/motion` | Pure grid cursor motion math and row/column edge predicates |
| `ofam.dev/o-tui/nearest` | Closest-name suggestion formatter for mistyped commands and identifiers |
| `ofam.dev/o-tui/value` | Closed immutable UI value types (`FieldValue`, `Record`, `Theme`, `CellGrid`) and domain-free `Display` summaries |
| `ofam.dev/o-tui/presenter` | Pure read-only presenters (`List`, `Table`, `Outline`, `Split`, `Tabs`, `Form`, `Item`) and Vim scrolloff / scroll-past-end windowing |
| `ofam.dev/o-tui/views` | Data-driven 10-primitive `ViewNode` tree compiler (`Box`, `Stack`, `Wrap`, `Grid`, `Scroll`, `Overlay`, `Runs`, `Input`, `Terminal`, `Canvas`) |
| `ofam.dev/o-tui/renderer` | Stateless 2-pass box layout engine, cell painter, hit-tester, and tree exporter |
| `ofam.dev/o-tui/screen` | Double-buffered `vt.Cell` framebuffer with run-length ANSI/SGR diffing, DEC Mode 2026 sync output, hit zones, palettes, and OSC 8 links |
| `ofam.dev/o-tui/fb` | Layer-aware framebuffer blitting `renderer` `CellGrid` layers onto `screen.Screen` |
| `ofam.dev/o-tui/host` | Declarative `ViewNode` page host managing component expansion, cursor/scroll/fold lifecycle, persistence, hit zones, and custom painters |
| `ofam.dev/o-tui/markdown` | Markdown block and inline AST parser with GFM tables, callouts, checklists, XML blocks, and wrapped span distribution |
| `ofam.dev/o-tui/grid` | Content-aware table/grid column sizing, horizontal viewport windowing, focus scopes (`cell`/`row`/`column`), and tree markers |
| `ofam.dev/o-tui/pill` | Pill and chip renderer (badge, inline, compact, block, button), windowed strips, wrapped grids, one-line mark rows, hit zones, and zero-width inline markers |
| `ofam.dev/o-tui/sectionhead` | Theme-aware section headers with vertical and horizontal whitespace padding (`roomy`, `compact`, `rule`), right-aligned metadata, and narrow-width truncation |
| `ofam.dev/o-tui/notice` | Reusable 1-row semantic flash banners (`rose`, `amber`, `cyan`, `emerald`) |
| `ofam.dev/o-tui/confirm` | Confirmation dialog with safe Cancel default, settle timer, unread scroll gate, and explicit choice enforcement |
| `ofam.dev/o-tui/formnav` | Reusable form focus-ring navigator (fields + dynamic action buttons) and save-intent policy (`:w`, `:w!`, primary click guard, dynamic Save as New) |
| `ofam.dev/o-tui/searchbox` | Interactive filter buffer, fuzzy/substring/exact/regex matchers, non-Focus semantic match highlighting, centered 3-row rounded search bar, and inline choice rendering |
| `ofam.dev/o-tui/composer` | Multi-line prompt editor with prompt history, keyed drafts, generic metadata slots, expand/collapse modes, and inline file pills |
| `ofam.dev/o-tui/input` | Text-entry prompt dialog with scrollable context and wrapped Vim/Readline editor |
| `ofam.dev/o-tui/reader` | Scrollable framed Markdown and plain-text viewer with plain/formatted toggling and pluggable layout hooks |
| `ofam.dev/o-tui/colorpick` | Visual semantic and TrueColor `#RRGGBB` swatch grid picker with live custom hex entry and contrast preview |
| `ofam.dev/o-tui/themepick` | Split-pane visual color theme selector with 4-color swatch dots, token table, and miniature live UI preview card |
| `ofam.dev/o-tui/editor` | Multi-file, multi-lens structured editor (JSON tree/table, CSV/TSV table, Markdown outline/preview, and Vim-modal text sharing one buffer and undo stack) |

## Architecture

```mermaid
flowchart LR
  K["key"] --> KM["keymap"]
  KM --> H["host"]
  V["value"] --> P["presenter"]
  P --> VW["views"]
  VW --> R["renderer"]
  R --> FB["fb"]
  FB --> S["screen"]
  H --> VW
  H --> R
  H --> FB
  W["widgets (grid, pill, sectionhead, confirm, input, composer, reader, searchbox, colorpick, themepick, editor)"] --> S
  M["markdown"] --> W
```

## Quick Start

```go
package main

import (
	"fmt"
	"os"

	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/keymap"
	"ofam.dev/o-tui/screen"
)

func main() {
	// 1. Paint onto a double-buffered framebuffer and flush in one synchronized write.
	scr := screen.NewScreen(60, 6)
	pal := screen.DefaultPalette()

	scr.BeginFrame(pal.Bg)
	scr.DrawBox(screen.Rect{X: 0, Y: 0, W: 60, H: 6}, pal.BorderFocus, pal.Surface, true)
	scr.DrawText(2, 1, 56, "o-tui double-buffered screen", pal.Text, pal.Surface, vt.AttrBold)
	scr.DrawBadge(2, 3, 56, "READY", pal.Bg, pal.Emerald, true)
	_, _, _ = scr.Flush(os.Stdout)

	// 2. Resolve multi-key chords against declarative mode facts.
	res := keymap.NewResolver([]keymap.Binding{
		{ID: "nav.top", Key: "g g", Mode: "normal", Action: "cursor.top"},
	}, nil)
	facts := keymap.Facts{MajorMode: "normal"}
	_ = res.Feed("g", facts)
	hit := res.Feed("g", facts)
	fmt.Printf("\nmatched=%v action=%s\n", hit.Matched, hit.Binding.Action)
}
```

## Design Principles & Testing

- **Strict encapsulation & architecture gates:** Enforced by `archtest_test.go` via [`ofam.dev/o-archtest`](https://ofam.dev/o-archtest/) — zero exported fields on stateful structs, pure read-only presenters with zero I/O, and exclusive focus-color separation (`pal.Focus` is never reused for semantic indicators).
- **Data separated from behavior:** Views, keymaps, themes, and templates are expressed as structured data and compiled through one universal pipeline.
- **Run the test suite:**

```sh
go test -race ./...
```

## In the o-family

Part of the [ofam.dev](https://ofam.dev/) stack powering [mabuchii](https://ofam.dev/mabuchii/) — alongside [`o-term`](https://ofam.dev/o-term/), [`o-edit`](https://ofam.dev/o-edit/), [`o-agentkit`](https://ofam.dev/o-agentkit/), [`o-hostkit`](https://ofam.dev/o-hostkit/), and [`o-archtest`](https://ofam.dev/o-archtest/).

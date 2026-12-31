# o-tui

Complete, zero-BubbleTea declarative TUI engine for the o-family:

- `key` — terminal input decoder (CSI-u / Kitty keyboard protocol, mouse, bracketed paste)
- `keymap` — data-driven modal key resolver (`when` guards, ContextChain, gap/clash analysis)
- `motion` — pure grid cursor motion math and edge checks
- `nearest` — closest-name suggestion formatting for error messages
- `markdown` — Markdown block/inline AST parser with XML block and span-carry support
- `value` — closed immutable UI value types (no product concepts)
- `presenter` — pure read-only presenters (no store, no clock), plus cursor/scroll windowing (`List`, `Kept`, `Columns`, scrolloff/scroll-past-end math)
- `views` — data-driven 10-primitive `ViewNode` tree compiler (`Box`, `Stack`, `Wrap`, `Grid`, `Scroll`, `Overlay`, `Runs`, `Input`, `Terminal`, `Canvas`)
- `renderer` — stateless 2-pass box layout and cell painter
- `screen` — diffing terminal cell framebuffer, hit-testing, rich text, palettes, segment bars, and list drawing
- `fb` — layer-aware framebuffer blitting `renderer` cell grids onto `screen.Screen`
- `host` — declarative `ViewNode` page host (component expansion, cursor/scroll/fold lifecycle, persistence, hit zones, and custom canvas painters)
- `pill` — generic pill/chip primitive (badge, inline, compact, block, and button variants, windowed strips, wrapped grids, hit zones, and zero-width inline markers)
- `notice` — reusable 1-row semantic flash banners
- `confirm` — confirmation dialog with safe Cancel default, settle timer, unread scroll gate, and explicit choice enforcement
- `searchbox` — interactive filter buffer, generic match/span primitives, and non-Focus semantic match highlighting
- `composer` — multi-line prompt editor with history, keyed drafts, generic metadata slots, expand/collapse modes, and rich inline pills
- `input` — text-entry prompt dialog with scrollable context and wrapped Vim/Readline editor
- `reader` — scrollable framed Markdown/plain-text reader with toggleable formatting and pluggable custom layout hooks

See [API.md](API.md) for the stripped-down agent-readable API reference.

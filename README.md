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

See [API.md](API.md) for the stripped-down agent-readable API reference.

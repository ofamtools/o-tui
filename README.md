# o-tui

Complete, zero-BubbleTea declarative TUI engine for the o-family:

- `key` — terminal input decoder (CSI-u / Kitty keyboard protocol, mouse, bracketed paste)
- `value` — closed immutable UI value types (no product concepts)
- `presenter` — pure read-only presenters (no store, no clock)
- `views` — data-driven 10-primitive `ViewNode` tree compiler (`Box`, `Stack`, `Wrap`, `Grid`, `Scroll`, `Overlay`, `Runs`, `Input`, `Terminal`, `Canvas`)
- `renderer` — stateless 2-pass box layout and cell painter
- `screen` — diffing terminal cell framebuffer, hit-testing, rich text, palettes, segment bars, and list drawing
- `fb` — layer-aware framebuffer blitting `renderer` cell grids onto `screen.Screen`

See [API.md](API.md) for the stripped-down agent-readable API reference.

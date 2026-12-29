# o-tui

Product-agnostic declarative TUI layout and rendering engine for the o-family:

- `value` — closed immutable UI value types (no product concepts)
- `presenter` — pure read-only presenters (no store, no clock)
- `views` — data-driven 10-primitive `ViewNode` tree compiler (`Box`, `Stack`, `Wrap`, `Grid`, `Scroll`, `Overlay`, `Runs`, `Input`, `Terminal`, `Canvas`)
- `renderer` — stateless 2-pass box layout and cell painter

See [API.md](API.md) for the stripped-down agent-readable API reference.

# o-tui — Agent Instructions

Module: `ofam.dev/o-tui` (Go 1.26+)

## 1. What This Package Owns (vs `mabuchii` & Sibling `o-*` Libraries)

`o-tui` owns the reusable, zero-BubbleTea declarative terminal UI engine and widget library across its 25 packages:
- **Input & keymaps:** `key`, `keymap`, `motion`, `nearest`
- **Declarative UI core:** `value`, `presenter`, `views`, `renderer`, `screen`, `fb`, `host`
- **Reusable widgets & viewers:** `markdown`, `grid`, `pill`, `sectionhead`, `notice`, `confirm`, `formnav`, `searchbox`, `composer`, `input`, `reader`, `colorpick`, `themepick`, `editor`

**Dependency & ownership boundaries:**
- May depend on `ofam.dev/o-term`, `ofam.dev/o-edit`, `ofam.dev/o-archtest`, and `github.com/mattn/go-runewidth`.
- **Zero circular dependencies back to `mabuchii`:** never import `mabuchii` or hardcode Mabuchii nouns, pages, or store semantics here.
- **Keep domain work in its owner:** PTY/VT emulation and Kitty images belong in `o-term`; headless screen-free editing buffers/splices belong in `o-edit`; Mabuchii-specific pages, store bindings, and app workflows belong in `mabuchii`. Reusable TUI primitives and widgets belong HERE first, then get bumped in `mabuchii`.

## 2. Constitutional Laws & Architectural Principles (Zero Exceptions)

Every change in `o-tui` MUST uphold the o-family foundations:
1. **Complete Transparency:** Zero hidden concepts, hidden fields, or hidden behavior. Never add hiding/omission props (`FormHidden`, `Hidden`, `OmitFrom*`, `HideIn*`, `SkipIn*`, `InternalOnly`).
2. **The Enabling Principle:** Expose and enable possibilities; never impose arbitrary restrictions, artificial read-only/immutable flags, or gated capabilities.
3. **The Only Exception Is No Exceptions (Instances Are Data, Code Is Only the System):** Go code defines generic engines, presenters, compilers, renderers, and widgets — never app-specific special cases or per-noun switches. Modals/overlays compose through universal `ViewNode` containers, never bespoke per-feature wrappers.
4. **Stop Looking for Limitations:** Never invent limitations or CRUD workarounds. If you believe you hit a real limitation, stop and document it for the owner before writing code.
- **Data-From-Behavior:** Unidirectional flow: pure `value` types & truthful read-only `Facts` -> pure `presenter` / `views` -> stateless `renderer` / `screen` / `fb` with zero I/O or store access. Keep `pal.Focus` exclusive to focus chrome.
- **3-Bucket Rule:** Never hardcode magic policy numbers/thresholds without caller-configurable fields/options; never hardcode UI key hints (look them up from live `keymap` bindings); keep UI copy data-driven.
- **Strict Encapsulation:** Zero exported mutable state fields on stateful structs, zero cross-receiver private field access, method-only boundaries (enforced by `archtest_test.go`).

## 3. Reviewer Mandate

Reviewers (human or agent) MUST actively audit every diff for:
- Constitutional Law violations (hidden/omitted props, invented read-only restrictions, special-case bridges or per-noun switches, unapproved limitations)
- Principle regressions (I/O or domain leakage into pure presenters/renderers, `pal.Focus` misuse, hardcoded key hints or magic policy numbers, missing opt-out hooks for layout/visual changes)
- Encapsulation leaks or dependency-boundary violations (importing `mabuchii` or duplicating `o-edit`/`o-term` logic)
- Misplaced ownership (Mabuchii-specific business logic pushed into `o-tui`, or generic TUI improvements left stranded in `mabuchii/internal/`)

Flag any violation as **`REVISE`** with file, line, violated rule, and required fix.

## 4. Build, Test & Release Convention

```bash
gofmt -l .   # must print nothing
GOWORK=off GOFLAGS=-trimpath ~/bin/heavy bash -c 'go vet ./... && go test -race -count=1 ./...'
```

- Regenerate `API.md` when exported APIs change: `go run ofam.dev/o-archtest/cmd/apidoc@latest -root . -out API.md`.
- Commit cleanly on `main`, tag semver (`vX.Y.Z`), push `main` and the tag, then bump `ofam.dev/o-tui` in `~/proj/mabuchii`.

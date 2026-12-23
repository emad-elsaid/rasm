# Public API and write-only field review

- [x] Count the root API with `go doc -all .`: originally 153 types, 109 functions and 433 methods (Context 110, Renderer 86, Base 53).
- [x] Move modifiers and key matching to `input`, conversions to `colors`, and masking, results and local text history to `textedit`.
- [x] Keep drawing in the kernel: control paint needs the current renderer, palette, clipping and private raster primitives.
- [x] Move clipboard, history and popup state to their owners. Keep edit commands on `TextEdit` and IME positioning on `ImeComp`.
- [x] Remove redundant widget helpers, hide layout and damage caches, and remove the unread radius override. Accessibility links still connect kernel teardown to the accessibility package.
- [x] Migrate callers, examples and documentation. Inventory root functions, constants, fields, methods and promotions in `testdata/public-api.txt`.
- [x] Reproduce ignored textarea measurement width and height limits, then cover wrapping and restoring unlimited height.
- [x] Enable `unused.field-writes-are-uses: false` in golangci-lint. A probe flagged a private setter-only field but not its exported counterpart. The root API inventory tracks exported changes; it does not prove reads.
- [x] Check cache keys, platform-only reads and test consumers. Retain the Wayland pointer counters and exercise them headlessly. Share GPU upload keys between backends.
- [x] Reproduce stale textarea height after edits and column resizing. Limit the second layout pass to explicit reflow requests: repeating every layout request raised virtual-list row measurements from 9 to 13.
- [x] Review the diff and inventory: 154 types, 83 functions and 438 methods (Context 97, Renderer 73, Base 55).
- [x] Verify Linux, WebAssembly and Android lint, vet, Windows and Darwin cross-builds, writing checks and docs build. Quick 160, headless 4,251, GPU 162 and live 946 passed with no failures, skips or validation errors.

## Follow-up: autocomplete

- [x] Group widget identity and subtree links under `Base.Accessibility`. Drop the extra subtree wrapper and read `HeightUnits` directly.
- [x] Move platform composition and change tracking to `Context.IME`. Hide cursor and scrollbar bookkeeping and remove redundant accessors.
- [x] Move caret placement and drawing to `TextEdit` and composition marks to `ImeComp`. Remove four unused renderer helpers.
- [x] Review the inventory: 155 types, 83 functions, 427 methods. Base 55 → 51, Context 97 → 86, Renderer 73 → 63.
- [x] Verify quick 160, headless 4,251, GPU 162 and live 946 with zero failures, skips or validation errors. Linux, WebAssembly and Android lint, vet, Darwin build, writing checks and docs build passed.

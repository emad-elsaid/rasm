# Agent Guide: bui-go

A faithful, pure-Go port of BUI: Blender's UI engine (node tree, layout,
input rules, widget drawing) decoupled from Blender. No cgo, ever. Long
horizon: a GPU backend drawing the same instance stream as the CPU raster.

## Golden rules

1. Pure Go only. stdlib, `golang.org/x/*`, and pure-Go third-party deps.
   No cgo, no CMake, no vendored C.
2. Faithful: pixels and interaction must match upstream. When unsure,
   read the C source, don't guess.
3. Upstream reference lives at `../BUI` (sibling clone of
   `github.com/ppmpreetham/BUI`, default branch `main`).
4. This is a derivative of GPL-3.0 code: the port stays GPL-3.0-or-later.
   Every source file carries the SPDX header.

## Build & run

```bash
go build ./...        # build everything
go test ./...         # all tests, headless, no display needed
go test -race ./...   # race detector
go vet ./...          # lints
golangci-lint run ./... # includes readability checks
golangci-lint fmt ./... # gofumpt, goimports and golines
go run ./cmd/demo     # raster demo, writes PNG to /tmp/opencode
```

## Readability

- Use type switches or generic assertions. Production `reflect` use is limited to the typed-nil check in `BaseOf`, enforced by `depguard` and `forbidigo`.
- Document packages and exported APIs with one useful sentence about behavior, units or edge cases.
- Put constructors before methods and exported methods before private methods for each type.
- Prefer guard clauses and explicit returns. Keep functions within 40 statements and cognitive complexity 25.
- Use at most 12 parameters and 6 results. Prefer domain types when they clarify the operation.
- Separate functions and methods with a blank line before any doc comment.
- Expand nonempty named function and method bodies. Put each statement on its own line.
- Separate loops and switches from unrelated work. Keep directly related setup together.
- Leave a blank line before `return` unless it is the first statement in its block.
- Separate measurement, placement and bounds checks with blank lines. Short local names are fine.
- In non-test Go code, split runs of ten assignments, declarations, increments or calls into logical groups.
- Split mixed-purpose functions at phase boundaries. In non-test `if` conditions, use at most four predicates joined by `&&` or `||`; preserve short-circuit order.
- Return computed values directly, including multiple results. Keep pointer parameters for inputs or in-place updates.
- Run `golangci-lint run --fix ./...` for spacing, then `golangci-lint run ./...` and `go test . -run TestFunctionLayout`.

## Layout (mirrors upstream dirs)

```
core/   blenlib subset: rects, color math, string search, expr evaluator
gpu/    software raster, damage tiles, text (x/image based)
kit/    node tree, properties, layout, input, widget drawing, window hosts
types/  theme structs and kit data types
cmd/    demos and tools
```

## Porting workflow

1. Read the whole C file in `../BUI` before porting it. Port it whole,
   never piecemeal from memory.
2. One C file → one Go file, same stem: `gpu/intern/gpu_raster.c` →
   `gpu/raster.go`; `kit/intern/kit_widgets.c` → `kit/widgets.go`.
3. Port behavior, algorithms, and math faithfully. Use idiomatic Go for
   APIs and implementation: methods, multiple returns, closures, and
   standard collections. Preserve observable cleanup and callback order.
4. Describe current Go behavior in comments, without references to upstream
   files or symbols. Keep port differences in ARCHITECTURE.md. One short line or none.
5. After each ported file: `gofmt`, `go vet`, tests green.
6. Update the checklist in ARCHITECTURE.md: mark the file `done`, note any
   deviations in the deviations column.
7. After a set of changes: run a subagent to review the port against the
   C source, then fix what it finds.
8. C one-liners that do two things are where ports break. Chained
   assignments (`int start = s->a = s->b->size()`), read-then-write
   expressions, and do-whiles with side conditions have caused every
   real port bug so far (two `last_jmp = ops.size()` stale reads, a
   step-prev decoding the wrong position, an inverted jump condition).
   Expand them into explicit Go steps, then re-read the C line before
   moving on.

## Audits

- One audit file per session: `audits/YYYY-MM-DD.md`. Merge every finding,
  reproduction, and file ledger into it; never create multiple audit files.
- Subagents return findings to the main session, or append to that one file;
  they do not create separate audit reports.
- Keep historical audits in `audits/` unchanged. If a date is taken, append a session suffix to the new filename.

## Documentation

- Document the current API and behavior only. Update examples in place, without migration guides or obsolete call signatures.

## Substitution policy

Ported code stays faithful. Vendored C is replaced, not ported:

| Upstream C                         | Here                                                     |
|------------------------------------|----------------------------------------------------------|
| FreeType 4.9MB                     | `golang.org/x/image/font/sfnt` + `go-text/typesetting`   |
| stb_truetype                       | `golang.org/x/image/font`                                |
| nanosvg (icons)                    | rasterize 781 SVGs once with `oksvg`, commit the bitmaps |
| Wuffs (QOI, GIF, etc.)             | pure-Go `gpu/format_*.go` decoders (QOI hand-written)    |
| zlib, jpeg, tiff, webp, png codecs | stdlib `image/*` + `x/image`                             |
| dav1d/libavif, libjxl              | dropped (no pure-Go decoder)                             |
| highway (SIMD)                     | plain Go; revisit with SIMD intrinsics later             |
| X11 host                           | `jezek/xgb` (pure Go X protocol)                         |
| Wayland host                       | native pure-Go host in Phase W; XWayland fallback        |
| Win32 host                         | `x/sys/windows` syscalls, later                          |
| Cocoa host                         | out of scope for now                                     |
| D3D11/D3D12/OpenGL                 | later: GPU backend via syscall-loaded GL/Vulkan          |

## Testing

- Every `name_test.go` must have a sibling `name.go`. Run `go test . -run TestMatchingSourceFiles`.
- Use one `TestFunction` or `TestType_Method` per package function or method, capitalizing private names. Group scenarios with `t.Run`. Run `go test . -run TestMatchingTestFunctions`.
- Write subtests inline inside the matching test. Reserve `func(*testing.T)` for tests; keep helpers focused on shared setup, inputs or calculations.
- Every interaction bug must have a failing regression test reproducing the original gesture before implementing the fix.
- Headless only: every test renders into a frame buffer; no display.
- Golden pixel tests: sha256 of the frame buffer bytes, table-driven,
  golden hashes inline in the test file.
- Interaction tests: synthetic input on a Context, the shape of upstream's
  `ui.NewTester`.
- Rendered images: the session model cannot see them. Verify every image
  artifact with the `verify-image` skill (a vision subagent checks it
  against an expectation list built from the rendering code), plus
  numeric pixel sampling. Never hand over an unverified image.
- Assertions: `testify/require`. Table-driven, `t.Run` subtests,
  tests live beside their sources.

## Port order

Bottom-up so every layer is testable on the one below:

1. `gpu` raster core (this phase): frame buffer, coverage shapes, damage
2. `core` blenlib subset
3. `gpu` text engine
4. `kit` node tree + properties + layout
5. `kit` input rules (Blender's `interface_handlers.cc` semantics)
6. `kit` widget drawing + theme + undo
7. `kit` X11 window host
8. editors: panels, menus, pie menus, text areas, trees, canvas, node editor
9. standalone and composite widgets in `kit/widgets/*`, lifecycle in `kit/app`
10. GPU backend (same drawing API, new instance stream consumer)

ARCHITECTURE.md tracks per-file progress.

## Widget packages

- `kit.Context` runs a widget tree without knowing which concrete widgets exist. Keep widget-specific state, construction and callbacks in widget packages; expose only generic kernel capabilities.
- One concrete widget per `kit/widgets/<name>` package. Lowercase the type name for the directory and package.
- Define the type and sole public constructor `New` in `widget.go`. Return the concrete pointer. Use options for variants.
- Put required inputs first, then one `Opt` by value, then variadic children for containers. Keep fixed roles such as split panes explicit.
- Define `Opt` in `opt.go` with useful zero-value defaults. Omit both the file and parameter for optionless widgets.
- Put headless behavior tests in `widget_test.go`. Additional implementation and test files are fine.
- Keep shared implementation in `kit/widgets/internal` and the kernel independent of widgets.
- Run `go test . -run TestWidgetStructure` to check the contract.

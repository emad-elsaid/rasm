# Porting Notes

This project is a port, not a reimplementation from scratch. If you are
changing behavior, read the C source first.

## Where things live

- Upstream: `../BUI` (a sibling clone of `github.com/ppmpreetham/BUI`).
- File map and per-file status: `ARCHITECTURE.md`.
- Agent/port rules: `AGENTS.md`.

## Rules

1. Pure Go only: stdlib, `golang.org/x/*`, and pure-Go third-party modules.
   No cgo, no CMake, no vendored C.
2. One C file becomes one Go file with the same stem:
   `gpu/intern/gpu_raster.c` → `gpu/raster.go`.
3. Use Go methods, multiple returns, closures and standard collections.
   For example, `pos, vel := spring.Eval(from, to, seconds)` returns both
   results of `BK_spring_eval`. Use `_` for an unwanted result.
4. Preserve arithmetic, callback order and resource lifetimes. Expand chained
   C expressions into explicit steps so reads and writes happen in order.
5. Every deliberate substitution gets a one-line comment referencing the C
   original. No multiline comments.
6. After a ported file: `gofmt`, `go vet`, tests green.
7. Update the checklist and deviations in `ARCHITECTURE.md`.
8. After a set of changes, review the port against the C source and fix what it
   finds.

## Reference API

The `ui` facade follows the component API of upstream BUI's Python binding
(`../BUI/bindings/python`). Comments mentioning "upstream" are provenance for
porting fidelity; the Go docs describe the Go behavior.

## Substitutions

The port replaces vendored C with Go modules and stdlib:

| Upstream | Here |
|---|---|
| FreeType | `x/image/font/sfnt` and the Go text engine |
| stb_truetype | `x/image/font` |
| nanosvg | `oksvg`/`rasterx`, cached icon bitmaps |
| image codecs | stdlib `image/*` + `x/image` |
| X11 | `jezek/xgb` |
| SIMD | plain Go for now |

Missing codecs and features are listed in `ARCHITECTURE.md`, not hidden.

## Tests

- Widget and raster tests are headless; host integration tests named `Live`
  use a display. Use `go test ./... -skip Live` for the display-free suite.
- Golden pixel tests: hash the frame buffer, keep the hash inline.
- Interaction tests: synthetic input on a context.
- Table-driven subtests with `testify/require`.
- Rendered artifacts need numeric pixel checks and a vision review.

For changes to animation, test both `go test ./...` and `go test -tags noanim ./...`.
The disabled engine exposes the same API, including cleanup callbacks.

## License

The port is GPL-3.0-or-later. Every source file carries the SPDX header.

## Next

- [Troubleshooting](/guide/troubleshooting)
- [Component Index](/reference/components)

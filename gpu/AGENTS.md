# Debug rendering

1. Reproduce on the software raster first. See `TestDrawTree` in `doc_test.go` and `scripts/ui` in `docs/guide/contributing.md`.
2. Trace layout bounds and clipping through `Context.Render` in `context.go`, `gpu/raster.go` and `gpu/sink.go`. Compare full paint with damage-only repaint. Check scale and alpha before changing a golden.
3. Keep UI policy outside `gpu`. Attaching a sink releases the CPU frame. For backend work read `gpu/backends/AGENTS.md`.
4. Run `scripts/test --headless ./gpu/...` and `scripts/test --gpu`. Verify native presentation changes with `scripts/test --live`.

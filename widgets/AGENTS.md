# Create or change a widget

Compose controls from reusable child widgets. Extend the owner before duplicating behavior, measurement or drawing. Use `text` for captions, `textfield` and `textarea` for editing, `richtext` for styled content, `button` for clickable icons and `virtuallist` for recycling. Optimize shared infrastructure; exceptions require measurements and explicit user approval.

For reusable results, define a private, zero-value-ready cache type in the owning widget package and use `rasm.Cache[T](w.Ctx())` on the UI goroutine. Bound its memory and key every input that affects the result. Keep per-instance state on the widget. See `text` for rotated text.

1. Follow `widgets/button` for a leaf, `column` for children, `textarea` for text, `virtuallist` for recycling, `panel` for motion or `canvas` for custom paint.
2. Define one concrete widget per `widgets/<lowercase type>` package. Implement `Init()` on its pointer and bind the final owner and its components together.
3. Give widget fields useful zero values. Read properties and callbacks from the widget. Use methods for edits, input capture, membership changes and notifications.
4. Keep permanent children inline. Expose children in order through `ChildCount()` and `Child(i)`. Keep dynamic membership in one collection with stable addresses.
5. Keep all implementation in `widget.go`, headless behavior tests in `widget_test.go` and `BenchmarkWidget` using `coretest.MeasureWidget` in `widget_bench_test.go`. Only these files are allowed in `widgets/<name>/`.
6. Add deterministic samples to `widgetSamples` in `doc_test.go`, golden coverage in `TestDrawTree`, a reachable showcase example and docs (see `docs/AGENTS.md`).
7. Run `scripts/test ./widgets/<name>`, `scripts/test --quick` (includes `TestBase_BaseWidget`), `scripts/test . -run '^TestDrawTree$/^<name>$'` and `scripts/test --headless ./cmd/showcase -run '^TestDemo_BuildPages$'`.

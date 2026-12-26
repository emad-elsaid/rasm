# Create or change a widget

Compose controls from reusable child widgets. Extend the owner before duplicating behavior, measurement or drawing. Use `text` for captions, `textfield` and `textarea` for editing, `richtext` for styled content, `button` for clickable icons and `virtuallist` for recycling. Optimize shared infrastructure; exceptions require measurements and explicit user approval.

For reusable results, define a private, zero-value-ready cache type in the owning widget package and use `rasm.Cache[T](w.Ctx())` on the UI goroutine. Bound its memory and key every input that affects the result. Keep per-instance state on the widget. See `text` for rotated text.

1. Follow `widgets/button` for a leaf, `column` for children, `textarea` for text, `virtuallist` for recycling, `panel` for motion or `canvas` for custom paint.
2. Use one concrete widget per `widgets/<lowercase type>` package. Put the type and sole public constructor `New` returning its concrete pointer in `widget.go`.
3. Put required inputs first, then one `Opt` by value, then variadic children for containers. Keep fixed roles such as split panes explicit.
4. Define `Opt` as a local struct in `opt.go` with useful zero-value defaults. Accept `rasm.Opt` directly without `opt.go` when only shared properties apply. Omit both the file and parameter for optionless widgets. Use options for variants. Declare widget-specific fields directly, even when another widget has the same fields.
5. Keep all implementation in `widget.go`, headless behavior tests in `widget_test.go` and `BenchmarkWidget` using `coretest.MeasureWidget` in `widget_bench_test.go`. Only these files and optional `opt.go` are allowed in `widgets/<name>/`.
6. Add deterministic samples to `widgetSamples` in `doc_test.go`, golden coverage in `TestDrawTree`, a reachable showcase example and docs (see `docs/AGENTS.md`).
7. Run `scripts/test ./widgets/<name>`, `scripts/test --quick` (includes `TestBase_BaseWidget`), `scripts/test . -run '^TestDrawTree$/^<name>$'` and `scripts/test --headless ./cmd/showcase -run '^TestDemo_BuildPages$'`.

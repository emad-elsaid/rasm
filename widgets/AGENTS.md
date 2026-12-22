# Create or change a widget

Before writing hit tests, input handlers or custom drawing, look for an existing widget that owns the behavior. Use a button for a clickable icon with a tooltip. Draw decorative icons directly.

1. Follow `widgets/button` for a leaf, `column` for children, `textarea` for text, `virtuallist` for recycling, `panel` for motion or `canvas` for custom paint.
2. Use one concrete widget per `widgets/<lowercase type>` package. Put the type and sole public constructor `New` returning its concrete pointer in `widget.go`.
3. Put required inputs first, then one `Opt` by value, then variadic children for containers. Keep fixed roles such as split panes explicit.
4. Define `Opt` in `opt.go` with useful zero-value defaults. Omit both the file and parameter for optionless widgets. Use options for variants.
5. Keep all implementation in `widget.go`, headless behavior tests in `widget_test.go` and `BenchmarkWidget` using `coretest.MeasureWidget` in `widget_bench_test.go`. Only these files and optional `opt.go` are allowed in `widgets/<name>/`.
6. Add deterministic samples to `widgetSamples` in `doc_test.go`, golden coverage in `TestDrawTree`, a reachable showcase example and docs (see `docs/AGENTS.md`).
7. Run `scripts/test ./widgets/<name>`, `scripts/test --quick` (includes `TestBase_BaseWidget`), `scripts/test . -run '^TestDrawTree$/^<name>$'` and `scripts/test --headless ./cmd/showcase -run '^TestDemo_BuildPages$'`.

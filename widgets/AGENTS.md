# Create or change a widget

1. Follow `widgets/button` for a leaf, `column` for children, `textarea` for text, `virtuallist` for recycling, `panel` for motion or `canvas` for custom paint.
2. Use one concrete widget per `widgets/<lowercase type>` package. Put the type and sole public constructor `New` returning its concrete pointer in `widget.go`.
3. Put required inputs first, then one `Opt` by value, then variadic children for containers. Keep fixed roles such as split panes explicit.
4. Define `Opt` in `opt.go` with useful zero-value defaults. Omit both the file and parameter for optionless widgets. Use options for variants.
5. Keep shared implementation in `widgets/internal`. Put headless behavior tests in `widget_test.go`; additional implementation and test files are fine.
6. Add deterministic samples to `widgetSamples` in `doc_bench_test.go`, golden coverage in `TestWidgetPixels`, a reachable showcase example and docs (see `docs/AGENTS.md`).
7. Run `scripts/test ./widgets/<name>`, `scripts/test --quick` (includes `TestWidgetStructure`), `scripts/test . -run '^TestWidgetPixels$/^<name>$'` and `scripts/test --headless ./cmd/showcase -run '^TestDemo_BuildPages$'`.

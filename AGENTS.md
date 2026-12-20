# Agent Guide: Rasm

Rasm is an independent, pure-Go UI engine derived from BUI and Blender.
Its Go APIs, tests, software raster and documentation define behavior. There is
no upstream tracking, sibling checkout, file mapping or parity requirement.

## Golden rules

1. Pure Go only. No cgo, CMake or vendored C.
2. Preserve tested behavior unless a change is intentional. Prefer clean API changes over backward compatibility; update callers and documentation together.
3. Keep GPL-3.0-or-later attribution and SPDX headers on every source file.
4. Prefer the smallest correct design. Minimize new responsibilities, dependencies and API changes before counting lines or files.

## Change scope

- Before editing, identify who owns the behavior and trace what data and hooks are already available there. Try the owner-local solution first.
- Before widening a shared contract, state the concrete requirement the local design cannot meet. Use a failing case or measurement when the tradeoff is uncertain. Check for hidden coupling to implementation details or callback order.
- Before handoff, commit or push, inspect the diff. Which changes could be reverted while still meeting the requirements? Remove them and rerun affected checks.

## Build & run

```bash
go build ./...        # build everything
scripts/test --all    # all seven local Linux correctness suites
scripts/test --headless ./...        # fails on skips; requires bash and jq
scripts/test --headless -race ./...
scripts/test --gpu                   # strict offscreen GL and Vulkan validation
scripts/virtual-desktop -race        # hosted Xvfb + Sway presentation checks
scripts/test --live                  # strict display and GPU correctness checks
go test -tags=live -run '^$' -bench . -benchmem . ./gpu/backends/vulkan ./host/wayland
go vet ./...          # lints
golangci-lint run ./... # includes readability checks
golangci-lint fmt ./... # gofumpt, goimports and golines
go run ./cmd/showcase # press Ctrl+Shift+I to inspect the running window
```

## Verification policy

- Use `scripts/test ./package -run TestName` for strict checks. Skips, zero passing tests and GPU validation errors fail verification. Packages without tests are not skipped tests.
- Run `scripts/test --gpu` for rendering changes and `scripts/test --live` for native presentation. Missing validators are failures; see `docs/guide/testing.md` for packages.
- Headless runs exclude live tests and fail on skips. Inspect every skip reason and report blocked coverage promptly with the exact prerequisite.
- Retry safe opt-in checks and use available displays for live verification. Resolve local setup issues where possible. If installation or user action is required, ask explicitly with the package or command, then rerun the blocked checks.
- Report passed, failed and skipped counts with scope. Never describe skipped checks as verified. Update session summaries after retries.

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

## Architecture

- Read `ARCHITECTURE.md` for ownership and frame order. Keep it current.
- `internal/architecture` checks native and wasm imports. Classify new packages there.
- Prefer instance ownership. Justify new package variables with a short `// shared: reason` comment.
- Keep UI callbacks on the owning goroutine. Never mutate a tree from a trace hook.
- Use `coretest` for reproducible gestures. Preserve callback and cleanup order.
- After a set of changes, ask a review subagent to check local contracts and challenge the scope: what could be removed or kept local? Fix findings.

## Audits

- One audit file per session: `audits/YYYY-MM-DD.md`. Merge every finding,
  reproduction, and file ledger into it; never create multiple audit files.
- Subagents return findings to the main session, or append to that one file;
  they do not create separate audit reports.
- Keep historical audits in `audits/` unchanged. If a date is taken, append a session suffix to the new filename.

## Documentation

- Document the current API and behavior only. Update examples in place, without migration guides or obsolete call signatures.

## Testing

- Both `name_test.go` and `name_bench_test.go` require a sibling `name.go`. Keep `Benchmark*` functions in the latter and `Test*` functions in the former. Run `go test . -run TestMatchingSourceFiles`.
- Use one `TestFunction` or `TestType_Method` per package function or method, capitalizing private names. Group scenarios with `t.Run`. Run `go test . -run TestMatchingTestFunctions`.
- Write subtests inline inside the matching test. Reserve `func(*testing.T)` for tests; keep helpers focused on shared setup, inputs or calculations.
- Every interaction bug must have a failing regression test reproducing the original gesture before implementing the fix.
- Headless only: every test renders into a frame buffer; no display.
- Golden pixel tests: sha256 of the frame buffer bytes, table-driven,
  golden hashes inline in the test file.
- Interaction tests: synthetic input on a Context or recording replay.
- Rendered images: the session model cannot see them. Verify every image
  artifact with the `verify-image` skill (a vision subagent checks it
  against an expectation list built from the rendering code), plus
  numeric pixel sampling. Never hand over an unverified image.
- Assertions: `testify/require`. Table-driven, `t.Run` subtests,
  tests live beside their sources.

## Widget packages

- Use one widget model everywhere, including demos and app code: embed `rasm.Base` directly or through a shared implementation, call `rasm.InitBase` and implement behavior on the widget itself.
- Never add a parallel content interface, event protocol or widget adapter. Use ordinary widget capabilities for application code too.
- `rasm.Context` runs a widget tree without knowing which concrete widgets exist. Keep widget-specific state, construction and callbacks in widget packages; expose only generic kernel capabilities.
- One concrete widget per `widgets/<name>` package. Lowercase the type name for the directory and package.
- Define the type and sole public constructor `New` in `widget.go`. Return the concrete pointer. Use options for variants.
- Put required inputs first, then one `Opt` by value, then variadic children for containers. Keep fixed roles such as split panes explicit.
- Define `Opt` in `opt.go` with useful zero-value defaults. Omit both the file and parameter for optionless widgets.
- Put headless behavior tests in `widget_test.go`. Additional implementation and test files are fine.
- Keep shared implementation in `widgets/internal` and the kernel independent of widgets.
- Run `go test . -run TestWidgetStructure` to check the contract.

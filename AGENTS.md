# Agent Guide: Rasm

Rasm is an independent, pure-Go UI engine derived from BUI and Blender.
Its Go APIs, tests, software raster and documentation define behavior. There is
no upstream tracking, sibling checkout, file mapping or parity requirement.

## Golden rules

1. Pure Go only. No cgo, CMake or vendored C.
2. Preserve tested behavior unless a change is intentional. Prefer clean API changes over backward compatibility; update callers and documentation together.
3. Keep GPL-3.0-or-later attribution and SPDX headers on every source file.
4. Prefer the smallest correct design. Minimize new responsibilities, dependencies and API changes before counting lines or files.
5. Never add or expand linter exceptions without explicit user approval. Fix findings at the source. Report blockers and ask first, including for baselines, exclusions, inline suppressions, weaker thresholds, or disabled rules.
6. New subpackages are an exception. Only Emad can approve one, explicitly and in advance.

## Change scope

- Before recommending an abstraction or package boundary, compare it with the simplest design that removes or merges it. Check relevant contracts, local rules and any available precedents. State what concrete requirement or tradeoff justifies the boundary; history alone explains only how it arose.
- Before editing, identify who owns the behavior and trace what data and hooks are already available there. Try the owner-local solution first.
- Before widening a shared contract, state the concrete requirement the local design cannot meet. Use a failing case or measurement when the tradeoff is uncertain. Check for hidden coupling to implementation details or callback order.
- Before handoff, commit or push, inspect the diff. Which changes could be reverted while still meeting the requirements? Remove them and rerun affected checks.

## Start here

Read the relevant directory's `AGENTS.md` (including ancestors) before editing.
See [developer workflows](docs/guide/contributing.md) for fixture replay, inspection and builds.

| Task | Owner or example | First check |
| --- | --- | --- |
| Widget or demo | `widgets/AGENTS.md`, `widgets/button`, `widgets/column` | `scripts/test --quick` |
| Pointer, selection, IME | `input.go`, `events.go`, `widgets/selectionhandles`, `coretest/AGENTS.md` | `scripts/test . -run 'TestContext_'` |
| Layout or motion | `layout.go`, `anim/animation.go`, `widgets/panel` | `scripts/test --headless . ./anim` |
| Raster or backend | `context.go`, `gpu/AGENTS.md`, `gpu/backends/AGENTS.md` | `scripts/test --gpu` |
| Window or host | `app/app.go`, `host/AGENTS.md` | `scripts/test --live` |
| New package or dependency | `internal/architecture` | `scripts/test ./internal/architecture` |

## Verification policy

- From the root: `scripts/test --doctor` checks tools, `--changed` selects affected packages, `--headless ./...` covers all, `--all` runs six Linux suites. Prefix a mode with `--json` for structured results.
- Use `scripts/test ./package -run TestName` for strict checks. Skips, zero passing tests and GPU validation errors fail verification. Packages without tests are not skipped tests.
- Run `scripts/test --gpu` for rendering changes and `scripts/test --live` for native presentation. Missing validators are failures; see `docs/guide/testing.md` for packages.
- Headless runs exclude live tests and fail on skips. Inspect every skip reason and report blocked coverage promptly with the exact prerequisite.
- Retry safe opt-in checks and use available displays for live verification. Resolve local setup issues where possible. If installation or user action is required, ask explicitly with the package or command, then rerun the blocked checks.
- Report passed, failed and skipped counts with scope. Never describe skipped checks as verified. Update session summaries after retries.

## Architecture

- Before editing Go, follow [Go readability](docs/guide/contributing.md#go-readability), including lint and layout checks.
- Keep methods in the file that declares their struct. Outside `widgets/`, name the file after its exported struct. Root event payloads and `EventKind` share `events.go`. `scripts/test --quick` checks both rules.
- Document the current API and behavior only. Update examples in place, without migration guides or obsolete call signatures.
- Read `ARCHITECTURE.md` for ownership and frame order. Keep it current.
- `internal/architecture` checks native and wasm imports. Classify new packages there.
- Put reusable straight-alpha color math in `colors`. Keep styling decisions, pixel formats and specialized compositing with their owners.
- Library Go files cannot declare named package variables. Permitted test, command and example globals require `// shared: reason`.
- Keep UI callbacks on the owning goroutine. Never mutate a tree from a trace hook.
- Use `coretest` for reproducible gestures. Preserve callback and cleanup order. Read `coretest/AGENTS.md` for interaction work anywhere.
- After a set of changes, ask a review subagent to check local contracts and challenge the scope: what could be removed or kept local? Fix findings.

## Audits

- One audit file per session: `audits/YYYY-MM-DD.md`. Merge every finding,
  reproduction, and file ledger into it; never create multiple audit files.
- Subagents return findings to the main session, or append to that one file;
  they do not create separate audit reports.
- Keep historical audits in `audits/` unchanged. If a date is taken, append a session suffix to the new filename.

## Testing

- Both `name_test.go` and `name_bench_test.go` require a sibling `name.go`. Keep `Benchmark*` functions in the latter and `Test*` functions in the former. Run `go test ./internal/architecture -run TestMatchingSourceFiles`.
- Use one `TestFunction` or `TestType_Method` per package function or method, capitalizing private names. Group scenarios with `t.Run`. Run `go test ./internal/architecture -run TestMatchingTestFunctions`.
- Write subtests inline inside the matching test. Reserve `func(*testing.T)` for tests; keep helpers focused on shared setup, inputs or calculations.
- Every interaction bug must have a failing regression test reproducing the original gesture before implementing the fix.
- Headless only: every test renders into a frame buffer; no display.
- Golden pixel tests: SHA-256 of frame buffer bytes, table-driven, hashes inline.
- Interaction tests: synthetic input on a Context or recording replay.
- Verify every rendered artifact with `verify-image` (vision review against code-derived expectations) and numeric pixel sampling. Never hand over an unverified image.
- Assertions: `testify/require`. Table-driven, `t.Run` subtests, tests beside sources.

## Widget packages

- Only `widgets/`, `docs/examples/` and `cmd/` may embed `rasm.Base` in production code. `scripts/test --quick` enforces this for named and anonymous structs.
- Compose controls from existing child widgets. Extend the owning widget before duplicating its behavior, measurement or rendering. Use text widgets for all text presentation, including captions. Recycle children in virtualized views.
- Optimize shared infrastructure when composition costs are measurable. Require measurements and explicit user approval for exceptions.
- Use one widget model everywhere, including demos and app code: embed `rasm.Base` directly or through a shared implementation, call `rasm.InitBase` and implement behavior on the widget itself.
- Never add a parallel content interface, event protocol or widget adapter. Use ordinary widget capabilities for application code too.
- `rasm.Context` runs a widget tree without knowing which concrete widgets exist. Keep widget-specific state, construction and callbacks in widget packages; expose only generic kernel capabilities.

# Contributing

Rasm evolves independently. The Go API, tests and software raster are the
reference for behavior. Preserve attribution to BUI and Blender. Work entirely
in this repository, using `AGENTS.md` for project conventions.

- Organize by ownership. Classify new package dependencies in `internal/architecture`.
- Applications use `app` and widgets; extension authors use `rasm.Base` and capabilities.
- Review exported changes in the pull request API comparison. Prefer one canonical operation per behavior.
- Keep new state on its owner. Document any necessary new package variable with `// shared: reason`.
- Run `go vet ./...`, `golangci-lint run ./...` and the headless tests.

## Go readability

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

## Local feedback

Run from the repository root. Start with `go build ./...` or a focused test.

```bash
scripts/test --doctor
scripts/test --quick
scripts/test --changed
scripts/test --json ./coretest -run '^TestRecording_Replay$'
```

`--doctor` checks Linux tools and displays their paths and display variables.
`--quick` checks Go SPDX headers, line-leading block comments, source/test pairs,
test names, layout and widget structure. Existing checks cover exported docs
(`golangci-lint`), import boundaries and new globals (`internal/architecture`,
set `RASM_BASE_DIR` to a clean base checkout for the globals comparison).

`--changed` compares the working tree to HEAD, including staged and untracked
files. It selects Go packages, embedded inputs and reverse dependencies including
test imports for the current build configuration. Module changes, removed
package directories and deleted non-Go files (potential embedded assets) trigger
all headless tests. With no affected tests it builds any selected packages and
runs `--quick`. Run platform suites separately for build tags and native changes.

Put `--json` first to get one object with `ok`, `status`, `suites` (counts per
completed summary) and `output` (diagnostics). Check the exit status even when
there are no counts. Failed Go test runs retain `events.jsonl` in a unique
`.artifacts/test.*` directory. Inspect failed cases with
`jq 'select(.Action=="fail")' path/to/events.jsonl`.

## Inspect a widget

Use a package name from `widgetSamples` in `doc_bench_test.go`. The script loads
a temporary test through Go's `-overlay` and uses the same 256 × 192 software
fixtures as `TestWidgetPixels`. For a running app, use `go run ./cmd/showcase`
and **Ctrl+Shift+I** to [inspect a frame](./architecture.md#inspect-a-frame).

```bash
scripts/ui inspect button
scripts/ui render button .artifacts/baseline/button
echo '[{"kind":"resize","width":256,"height":192},{"kind":"motion","x":80,"y":50}]' > .artifacts/hover.json
scripts/ui replay button .artifacts/hover.json .artifacts/hover
scripts/ui diff .artifacts/baseline/button/actual.png .artifacts/hover/actual.png .artifacts/diff.png
```

`inspect` prints the widget hierarchy, exclusive pixel bounds and focus, hover
and grab state as JSON. `render` and `replay` also write `tree.json`,
`actual.png` and `recording.json` to the specified directory. Use a fresh
directory per run. Replay takes a `coretest.Recording` starting with `resize`
and draws a final frame. Durations are nanoseconds. Use the same fixture on both
sides; a recording contains actions, not the application or its initial state.
`diff` requires ImageMagick 7 and reports the changed pixel count (exit 0 for
equal, 1 for different, 2 for error).

On a failing `TestWidgetPixels/<name>`, `scripts/test` rerenders the fixture in
the failure directory, forwarding `-tags` and `-race`. Save a known-good render
with matching flags under `.artifacts/baseline/<name>`
before editing to also get `expected.png` and `diff.png`. A hash cannot recover
the old pixels. Other tests retain the event log; reproduce gestures with
`coretest.Session.Recording()` and `scripts/ui replay` on a matching fixture.

## Tests

- Run `scripts/test --all` for [all local correctness suites](./testing.md#run-all-local-suites).
- Run `scripts/test --headless ./...` for the display-free suite and inspect skips.
- For rendering changes, run `scripts/test --gpu` and `scripts/test --live`.
  See [Linux GPU validation](./testing.md#linux-gpu-validation) for prerequisites.
- Golden pixel tests: hash the frame buffer, keep the hash inline.
- Interaction tests: synthetic input on a context.
- Table-driven subtests with `testify/require`.
- Rendered artifacts need numeric pixel checks and a vision review.

For changes to animation, test both `go test ./...` and `go test -tags noanim ./...`.
The disabled engine exposes the same API, including cleanup callbacks.

For live benchmarks run `go test -tags=live -run '^$' -bench . -benchmem . ./gpu/backends/vulkan ./host/wayland`.

## License

Rasm is GPL-3.0-or-later. Every source file carries the SPDX header.

## Next

- [Troubleshooting](/guide/troubleshooting)
- [Component Index](/reference/components)

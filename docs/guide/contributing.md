# Contributing

Rasm evolves independently. The Go API, tests, and software raster define
its behavior. Preserve attribution to [`BUI`](https://github.com/ppmpreetham/BUI) and Blender. Work entirely
in this repository, using `AGENTS.md` for project conventions.

- Organize by ownership. Classify new package dependencies in `internal/architecture`.
- Get Emad's explicit prior approval before adding any subpackage.
- Build apps with `app` and widgets. Build extensions with `rasm.Base` and capabilities.
- Review exported changes in the pull request API comparison. Prefer one canonical operation per behavior.
- Keep state on its owner. Library Go files can't declare named package variables.
- Keep renderer fixtures, callbacks and runtime constructors out of package variables, including in tests.
- Use constants or functions that return values for fixed data.
- Use a comparable key with a private identity token when objects from different owners must stay distinct.
- Define error sentinels as typed constants so callers can use `errors.Is` without a writable variable.
- Run `go vet ./...`, `golangci-lint run ./...` and the headless tests.

## Test dependencies

Use Go 1.27.5 or later and Bash. Run `scripts/test --quick` from the repository root for a fast check.
To run all six local suites on Linux x86-64, install the packages below and run `scripts/test --all`.
Go's race detector needs `CGO_ENABLED=1` and a C compiler. Building a Rasm app doesn't require these test dependencies.

On Arch Linux, enable `multilib` for the 32-bit tests:

```bash
sudo pacman -S --needed gcc jq dbus noto-fonts-cjk noto-fonts-emoji \
  mesa vulkan-icd-loader vulkan-swrast vulkan-validation-layers \
  shaderc spirv-tools glslang \
  lib32-mesa lib32-libglvnd xorg-server-xvfb xorg-xauth sway wayland-utils
```

On Ubuntu, enable `i386` for the 32-bit tests:

```bash
sudo dpkg --add-architecture i386
sudo apt update
sudo apt install build-essential jq dbus-daemon \
  fonts-noto-cjk fonts-noto-color-emoji \
  libvulkan1 mesa-vulkan-drivers vulkan-validationlayers \
  glslc spirv-tools glslang-tools \
  libegl1 libegl-mesa0 libgles2 libgl1-mesa-dri \
  libegl1:i386 libegl-mesa0:i386 libgles2:i386 libgl1-mesa-dri:i386 \
  xvfb xauth sway wayland-utils
```

`scripts/virtual-desktop -race` starts and stops its own Xvfb and Sway instances.
The native suite needs an active Wayland desktop with X11 or XWayland.
Use a Vulkan 1.3 driver that supports [buffer sharing](./hosts#vulkan-zero-copy-and-readback) and check access to `/dev/dri` and `/dev/udmabuf`.
See the [testing guide](./testing#run-all-local-suites) for individual commands and skip reporting.

If you installed Xvfb and Sway only for testing, remove them with `sudo pacman -R xorg-server-xvfb sway` on Arch or `sudo apt remove xvfb sway` on Ubuntu.
Keep Sway if it runs your desktop.

## Preview the documentation

From the repository root, start the VitePress site:

```bash
cd docs
npm ci
npm run examples
npm run dev
```

To build one development example, run `npm run examples -- -only hello` from `docs/`.
Each `::: example` block loads `public/examples/<name>.wasm` as its canvas approaches the viewport.
Each running example keeps its own Go runtime and heap for the life of the page.

Run `npm run build` to build the site in `.vitepress/dist`.
The build reuses unchanged modules from `.vitepress/cache/wasm` and compresses the output for deployment.

## Writing documentation

Start with the reader's task. Tell readers what they can do and what they
need before they begin. Use headings that help them find the next step.
These practices come from Google's [Technical Writing One](https://developers.google.com/tech-writing/one/summary)
and [Technical Writing Two](https://developers.google.com/tech-writing/two/summary).

Run these commands from `docs/` after `npm ci`:

```sh
npm run vale -- guide/first-app.md
npm run lint:writing
```

The first command shows [Vale](https://vale.sh/) feedback for one page.
The second runs the same checks as the pull request build on Markdown in
`guide/`, `components/`, and `reference/`. The first run downloads the pinned
Google style package. Later runs reuse the local copy.

Fix every finding before submitting. The build fails on structural issues,
Vale errors, warnings, and suggestions. If a rule conflicts with technical
accuracy, report the rule and passage. Ask for explicit approval before
adding any exception.

Rasm adds these rules to the Google style checks:

- Start with one `#` page title and an introductory paragraph. Never skip a heading level.
- Limit a sentence to 30 words and a paragraph to seven sentences.
  The check includes list items and table cells. Each inline code span counts
  as one word. Fenced code and link destinations don't count.
- Name the subject instead of opening with `there is` or `there are`.
  Replace `in order to` with `to` and `due to the fact that` with `because`.
  Cut `at this point in time` and `it is important to note that`.

Before submitting, read the page as someone new to the task.
Check what the linter can't judge:

- Does each paragraph lead with its main point and stay on one topic?
- Can you tell who does what? Prefer active voice and specific verbs.
- Do you define unfamiliar terms and use the same name throughout?
- Do ordered steps start with verbs? Use parallel phrasing and bullets when order doesn't matter.
- Can you follow the example and recognize the expected result?

## Go readability

Run `golangci-lint run ./...` to check for write-only private fields.
The `unused` linter treats exported fields as public API. Run
`scripts/test --quick` to check widget ownership and API boundaries.

- Use the original type or define a new type directly. The architecture check rejects `type X = Y` and `type X Y`. You can define types such as `type Mode int` from built-in primitives.
- Use the field type directly instead of a single-field struct unless the struct defines methods or directly embeds `rasm.Base`.
- Use type switches or generic assertions instead of reflection, including in tests.
- Document packages and exported APIs with one useful sentence about behavior, units, or edge cases.
- Use one import block per file. Declare types, constants, variables, and functions in that order.
- Put exported functions before private functions. For each type, put constructors before methods and exported methods before private methods.
- Put embedded fields first, then leave a blank line before named fields. Give mutexes a field name.
- Prefer guard clauses and explicit returns. Keep functions within 40 statements and cognitive complexity 25.
- Limit functions to 60 lines. Longer tests must contain inline subtests.
- Use at most 12 parameters and 6 results. Prefer domain types when they clarify the operation.
- Separate functions and methods with a blank line before any doc comment.
- Expand nonempty named function and method bodies. Put each statement on its own line.
- Separate loops and switches from unrelated work. Keep directly related setup together.
- Leave a blank line before `return` unless it's the first statement in its block.
- Separate measurement, placement, and bounds checks with blank lines. Short local names are fine.
- Split runs of ten assignments, declarations, increments, or calls into logical groups.
- Split mixed-purpose functions at phase boundaries. In `if` conditions, use at most four predicates joined by `&&` or `||`. Preserve short-circuit order.
- Return computed values directly, including multiple results. Keep pointer parameters for inputs or in-place updates.
- Run `golangci-lint run --fix ./...` for spacing, then `golangci-lint run ./...` and `go test ./internal/architecture -run TestFunctionLayout`.

## Local feedback

Run from the repository root. Start with `go build ./...` or a focused test.

```bash
scripts/test --doctor
scripts/test --quick
scripts/test --changed
scripts/test --json ./coretest -run '^TestRecording_Replay$'
```

`--doctor` checks Linux tools and displays their paths and display variables.
`--quick` checks Go license headers, line-leading block comments, test names,
layout, and widget structure. It also checks that each test file has a matching source file.
The widget regression cases listed in `scripts/check` must run and pass.
CI fails if a required case is missing or skipped.

`golangci-lint` checks exported documentation. `internal/architecture` checks
import boundaries and rejects named package variables in library code.
Tests, commands, and examples must explain each allowed package variable with `// shared: reason`.

`--changed` compares the working tree to `HEAD`, including staged and untracked
files. It selects Go packages, embedded inputs, and reverse dependencies including
test imports for the current build configuration. Module changes, removed
package directories, and deleted non-Go files trigger all headless tests.
Go packages might embed those files. With no affected tests it builds any selected packages and
runs `--quick`. Run platform suites separately for build tags and native changes.

Put `--json` first to get one object with `ok`, `status`, `suites`, and `output`.
`suites` lists counts for each completed summary. `output` contains diagnostics.
Check the exit status even without counts. Failed Go test runs retain `events.jsonl` in a unique
`.artifacts/test.*` directory. Inspect failed cases with
`jq 'select(.Action=="fail")' path/to/events.jsonl`.

## Inspect a widget

Use a package name from `widgetSamples` in `doc_test.go`. The script loads
a temporary test through Go's `-overlay` and uses the same 256 × 192 software
fixtures as `TestDrawTree`. For a running app, use `go run ./cmd/showcase`
and **Ctrl+Shift+I** to [inspect a frame](./architecture.md#inspect-a-frame).

```bash
scripts/ui inspect button
scripts/ui render button .artifacts/baseline/button
cat > .artifacts/hover.json <<'EOF'
[
  {"kind":"resize","width":256,"height":192},
  {"kind":"motion","x":80,"y":50}
]
EOF
scripts/ui replay button .artifacts/hover.json .artifacts/hover
scripts/ui diff .artifacts/baseline/button/actual.png \
  .artifacts/hover/actual.png .artifacts/diff.png
```

`inspect` prints the widget hierarchy and exclusive pixel bounds as JSON.
It also reports focus, hover, and grab state. `render` and `replay` write
`tree.json`, `actual.png`, and `recording.json` to the specified directory.
Use a fresh directory per run.

Replay takes a `coretest.Recording` starting with `resize` and draws a final
frame. Durations use nanoseconds. Use the same fixture for each run because
a recording stores only actions. It omits the app and its initial state.

`diff` requires ImageMagick 7 and reports the changed pixel count.
It exits with 0 for identical images, 1 for differences, and 2 for an error.

On a failing `TestDrawTree/<name>`, `scripts/test` rerenders the fixture in
the failure directory, forwarding `-tags` and `-race`. Save a known-good render
with matching flags under `.artifacts/baseline/<name>`
before editing to also get `expected.png` and `diff.png`. A hash can't recover
the old pixels. Other tests retain the event log. Reproduce gestures with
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
- For animation changes, test both `ctx.SetAnimations(false)` and `ctx.SetAnimations(true)`.

For live benchmarks run `go test -tags=live -run '^$' -bench . -benchmem . ./gpu/backends/vulkan ./host/wayland`.

## License

Rasm uses the `GPL-3.0-or-later` license. Include the
`SPDX-License-Identifier` header in every source file.

## Next

- [Troubleshooting](/guide/troubleshooting)
- [Component Index](/reference/components)

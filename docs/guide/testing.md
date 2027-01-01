# Headless testing

Every context can render without a display. That's how the project tests
widgets, input, and pixels.

Production `rasm` imports no widget plugin. Tests import the widget packages
they construct, like any other code.

For a pull request, run `scripts/test --ci` from the repository root after
[one-time platform setup](#run-ci-tests-locally).

## Runnable widget examples

From `docs/`, run `npm ci` and `npx playwright install chromium --only-shell`
once. `npm run build` checks every widget's catalog entry, live example, and
compiled WebAssembly. Run `npm run test:live` after the build to check that
Suzanne keeps rotating as the landing page scrolls, the showcase starts on
demand, and each component player draws in headless Chromium.

`scripts/test --headless ./cmd/showcase -run '^TestDemo_BuildPages$'` checks
the desktop Showcase against every `widgets/*/widget.go` package. The
test records painted widgets and their layout containers as it visits pages,
opens popups, and activates modal tools. Add a reachable example for every new
widget. If it needs a gesture to appear, exercise it in the test too.

## Widget pixels and performance

`go test . -run 'TestDrawTree|TestBase_BaseWidget/SampleCoverage'`
requires a sample of every public widget in `doc_test.go`. For each sample,
the tests compare `sha256` hashes of the 256 × 192 software raster.
Use deterministic data, including fixed image pixels for media.
Graph nodes render inside an editor.
Input-only modal tools exercise input rather than drawing their own content.

CI runs the same goldens on Linux, macOS, Windows, and Go WebAssembly under Node.
`scripts/android-widgets` uses Android Debug Bridge to run the ARM64 binary
on an authorized device. Set `ANDROID_SERIAL` if you connect several devices.
The `rasm-android` runner uses this on main when `RASM_ANDROID_RUNNER=true`.
Cross-compilation alone
doesn't verify Android output. Separate tests check GPU presentation.

Windows file browser tests require permission to create symbolic links.
Use Developer Mode or an elevated shell.

## Widget benchmarks

See [Performance](./performance) for build, layout, and paint times by widget.
For reproducible comparisons, run these commands from the repository root,
on the same idle machine and Go version, before and after the change:

```bash
scripts/benchmark-widgets -count=10 -benchtime=100ms > before.txt
scripts/benchmark-widgets -count=10 -benchtime=100ms > after.txt
benchstat before.txt after.txt
```

Put `BenchmarkWidget` in `widget_bench_test.go` beside `widget_test.go`.
Use `coretest.MeasureWidget` to measure the cost of building a fresh tree,
forcing layout and painting a full 256 × 192 frame after warmup.
The script checks all three results for each widget. To measure one widget, run:

```bash
go test ./widgets/timeline -run '^$' -bench '^BenchmarkWidget$' -benchmem
```

Run `scripts/benchmark-widgets --check-budget` to reproduce the CI check.
Each push and pull request must keep the median paint time at or below
1 ms for every built-in widget in `widgets/`.

The check draws one frame before timing starts. It then measures seven
50 ms samples, one package at a time with `GOMAXPROCS=1`. Each sample
reports the average time per full redraw, including frame overhead.
The limit applies to the median of these averages. Individual frames and
the first draw can take longer.

Pull requests report time and allocation changes with `benchstat` when the
base revision includes the suite.

## Windows rendering and presentation

On an interactive Windows desktop with a Direct3D 11 device, run:

```powershell
$env:CGO_ENABLED = "0"
go test -tags live -count=1 ./gpu/backends/d3d11 ./host/win32
```

The offscreen test reads pixels back from a retained GPU texture and checks
blending, clipping, texture sampling, text, and resize. The window tests exercise
presentation through DirectX Graphics Infrastructure, software fallback,
pixels from the Graphics Device Interface, input, and window lifetime.

## macOS window smoke test

On a Mac with a logged-in desktop, run:

```bash
CGO_ENABLED=0 RASM_GPU=software go test -tags=integration \
  -count=1 -timeout=90s -v ./host/cocoa
CGO_ENABLED=0 RASM_GPU=metal MTL_DEBUG_LAYER=1 \
  go test -tags=integration,metaltest -count=1 -timeout=90s -v \
  ./gpu/backends/metal ./host/cocoa
CGO_ENABLED=0 go test -tags=integration -run '^$' \
  -bench '^BenchmarkBackend_Sink$' -benchmem -count=6 ./gpu/backends/metal
```

The window tests exercise AppKit on the main thread: keyboard and mouse
events, marked and committed text, a private pasteboard, multiple windows,
timers, close veto, and weak references after cleanup. They check the native
backing size and simulate a 1× → 2× → 1× transition. To check physical
display changes, run `go run ./cmd/showcase` and move the window between displays of different scales.

The second command requires a Metal device. It checks native presentation
without fallback and compares offscreen GPU pixels to the software reference
before and after resize. A clipped update must preserve the rest of the frame.
The recovery test closes the active backend and checks the subsequent software
frame. After warmup, the benchmark measures 1080p drawing through GPU completion.
It excludes window presentation and pixel readback.

## Render a frame

```go
a := app.New()
window := a.NewWindowWith("test", [2]int{320, 200}, app.Opts{},
	rasm.Init(&text.Text{String: "hello"}),
)
defer a.Close()

raster := window.RenderRaster(320, 200, true)
if raster == nil {
	t.Fatal("no raster")
}
```

With a manual context:

```go
root := &column.Column{Content: []rasm.Widget{&text.Text{String: "hello"}}}
ctx := rasm.NewContext(root)
defer ctx.Free()
menu.Bind(ctx)
defer rasm.Unbind(ctx)

raster := gpu.NewRaster(320, 200)
ctx.Configure(320, 200)
if _, err := ctx.Render(raster, 320, 200, true); err != nil {
	panic(err)
}
```

## Click a widget

Keep a reference to the node, render once so it has a rect, then drive input:

```go
clicked := false
button := &button.Button{
    String:  "Go",
    OnClick: func() { clicked = true },
}
a := app.New()
window := a.NewWindowWith("test", [2]int{320, 200}, app.Opts{}, button)
defer a.Close()

window.RenderRaster(320, 200, true)

x := button.X + button.W/2
y := button.Y + button.H/2
window.Ctx.Press(x, y, 0)
window.Ctx.Release(x, y, 0)

require.True(t, clicked)
```

`Press` and `Release` simulate the left button. For a right click, call
`ctx.ContextMenu(x, y, mods)` on press and `ctx.Button(x, y, 3, true, mods)` on release.
See [Headless input](/guide/events#headless-input) for all three button sequences.

Use `ctx.Motion(x, y, mods)` to move the pointer, `ctx.Key(text, keysym, mods)`
to press a key, and `ctx.Wheel(x, y, delta, mods)` to scroll.

## Run all local suites

From the repository root on Linux x86-64, run:

```bash
scripts/test --all
```

This runs headless, headless with the race detector, 32-bit bounds
and GLES3, offscreen GPU with the race detector, virtual desktop with the race
detector, and native presentation. It continues after suite failures, prints
each suite's counts and exits nonzero if any suite fails. Counts overlap.
Every suite fails if any selected test skips. The live suite uses the
current desktop, including the native Wayland compositor.

Install Go, Bash, `jq`, the [GPU and desktop dependencies](#linux-gpu-validation),
and 32-bit Mesa. Install `dbus-daemon` for private Linux shell tests.
Use Noto fonts for Chinese, Japanese, Korean, and color emoji.

On Ubuntu, enable `i386` with `sudo dpkg --add-architecture i386`,
run `sudo apt update`, then
install `libegl1:i386 libegl-mesa0:i386 libgles2:i386 libgl1-mesa-dri:i386`.
On Arch, use `lib32-mesa` and `lib32-libglvnd` from multilib.

Go's race detector needs `CGO_ENABLED=1` and a C compiler such as GCC.
On Ubuntu, install `build-essential`. The native suite needs an active X11 and
Wayland session with GPU buffer sharing and access to `/dev/dri` and
`/dev/udmabuf`. A virtual display alone can't complete it.

Benchmarks, lint, cross-platform builds and pull request comparisons run
separately.

## Run CI tests locally

After the platform setup below, run this command from the repository root
on Linux x86-64 before opening a pull request:

```bash
scripts/test --ci
```

It runs local equivalents of the Linux, Windows, Android, and macOS GitHub
Actions jobs. It continues after failures, writes
individual logs under `.artifacts/ci.*`, and exits nonzero for failed or blocked
jobs, including missing guests. Counts can overlap across jobs. The Linux job
also writes coverage and benchmark output files. Add `--json` for
machine-readable output. Put `--json` before the platform or test arguments:

```bash
scripts/test --json --windows
scripts/test --json --headless ./...
```

Run a single platform without JSON output with:

```bash
scripts/test --linux
scripts/test --windows
scripts/test --android
scripts/test --macos
```

These commands don't run the separate GitHub Actions vulnerability job, post
GitHub status, or publish artifacts. The Linux job uses the merge base of
`HEAD` and `origin/main` for pull-request comparisons. Fetch `origin/main` or
set `RASM_CI_BASE` to a nonempty base revision to enable the comparisons.
An unavailable default base marks the comparisons `NOT RUN` and the Linux job
`BLOCKED`. Shared-state and widget-budget checks still run. An invalid explicit
base fails the base stage, and the widget-budget check still runs. Native
desktop presentation remains opt-in:

```bash
RASM_GPU_RUNNER=true scripts/test --ci
```

`RASM_GPU_RUNNER=true` requires an active Linux desktop with GPU buffer sharing
and access to `/dev/dri` and `/dev/udmabuf`.

### Linux

The Linux job needs the [Linux test dependencies](./contributing#test-dependencies),
`golangci-lint` 2.16.0, Git, Docker Engine, Node.js, npm, and
[Chromium dependencies](https://playwright.dev/docs/browsers#install-system-dependencies).
Run as a regular user with access to Docker's local `default` context. The job
runs desktop tests in Ubuntu 24.04 and 26.04 containers. Other checks use the host.

### Windows

For a direct run, use Windows x64, Git Bash, `jq`, and the Go version from `go.mod`:

```bash
scripts/test --windows
```

From Linux x86-64, the Windows guest uses Docker Engine's local `default`
context and `/dev/kvm`. A first managed setup also needs `curl`, `openssl`,
`flock`, `sha256sum`, and the OpenSSH client tools `ssh` and `ssh-keygen`.
Review Microsoft's Windows Server 2025 Evaluation terms before opting in:

```bash
RASM_WINDOWS_EVAL=true scripts/test --windows
```

The setup downloads the roughly 7.6 GiB evaluation installer and tools. It
stores the private guest disk and cache in
`${XDG_CACHE_HOME:-$HOME/.cache}/rasm/windows`. It starts and stops the guest
automatically, then reuses it on later runs, including `scripts/test --ci`,
without another opt-in. To use an existing Windows host
instead, set `RASM_WINDOWS_HOST` to an SSH alias. The host needs OpenSSH Server
and Git Bash. The alias must use key-based, noninteractive SSH, with Git Bash
as the remote shell. For example:

```bash
RASM_WINDOWS_HOST=rasm-windows scripts/test --windows
```

If the first setup stops before completion, retry with `RASM_WINDOWS_EVAL=true`.
After the runner stops, if setup is still broken, move the entire managed cache
directory aside before opting in again. This preserves the original private disk.

Windows requires
[symbolic link permissions](#widget-pixels-and-performance).

### macOS

For a direct run, use an Apple silicon Mac with a logged-in desktop and working
Metal device. Install the Go version from `go.mod`, Git, Bash, and `jq`.
On Linux, Reims also requires `flock` for exclusive access.

```bash
scripts/test --macos
```

From Linux with an OpenSSH client, configure an SSH alias for an existing
Apple silicon Mac with those tools, Remote Login enabled, and a ready desktop.
SSH must work noninteractively, and the remote account must have a usable Bash
shell. Configure key-based access in `~/.ssh/config`, then store the alias
once in the repository:

```bash
git config --local rasm.macosHost rasm-mac
```

The runner doesn't create a Mac guest. For an optional Reims-managed VM,
install `reims-ctl` on the supported host invoking `scripts/test` and store
the name of an existing ARM64 macOS VM:

```bash
git config --local rasm.macosVM rasm-ci
```

To use a dedicated SSH profile instead of `~/.ssh/config`, also set:

```bash
git config --local rasm.macosSSHConfig /path/to/ssh_config
```

The bare `scripts/test --ci` command uses this stored profile.
An explicit `RASM_MACOS_HOST` overrides the stored profile, including its VM
and SSH file. Set `RASM_MACOS_VM` alongside an explicit host to use Reims
for that run.

The script reuses a running VM and stops it only if it started it.
During startup, the runner retries for
30 minutes until the tools are available and the SSH account owns `/dev/console`.
Enable automatic login on a dedicated test VM for unattended runs. Remote runs
use `caffeinate` to keep the guest display awake during tests.

For slow emulated guests, set `ConnectTimeout 120` in the SSH alias.
Integration tests default to the original GitHub timeout of 90 seconds.
To allow more time without skipping checks, set `RASM_MACOS_TEST_TIMEOUT=20m`
in the guest's noninteractive remote environment. For zsh, export it in
`~/.zshenv`.

### Android

The Linux runner provides an ARM64 Android guest through the official
[Cuttlefish](https://source.android.com/docs/devices/cuttlefish) container.
The host still needs `adb`, the Android Debug Bridge, including for managed
Cuttlefish. Docker requires `/dev/kvm`, `/dev/net/tun`, `/dev/vhost-net`, and
`/dev/vhost-vsock`. On the first run, the runner downloads the Android image
and matching host tools into a Docker volume. ARM64 emulation on x86-64 can
take several minutes to boot. Later `scripts/test --ci` runs reuse that volume.

Alternatively, use an authorized ARM64 device with `adb`. Set
`ANDROID_SERIAL` to select among multiple devices. The runner executes
`scripts/android-widgets` through `adb`, then stops its container.

## Check for skipped tests

Use `scripts/test` from the repository root with Bash and `jq`. It disables
test caching, prints skipped test names and reasons, and fails on Go failures,
GPU validation errors, no passing tests, or unexpected skips.

```bash
scripts/test --headless ./...   # strict checks without a display
scripts/test --headless -race ./...
scripts/test --386              # 32-bit bounds and GLES3 checks
scripts/test --gpu              # strict offscreen Vulkan and OpenGL validation
scripts/test --live             # strict desktop, app, host and GPU checks
scripts/test -tags=live ./host/wayland  # current Wayland session only
scripts/test ./gpu/backends/vulkan -run '^TestNewWithConfig$/^ValidationOptIn$'
```

The `live` build tag includes desktop tests and tests for the Linux
`dma-buf` buffer sharing framework. `--live` and
`scripts/virtual-desktop` select it automatically. The latter uses a private
display and excludes hardware-only cases.

Default builds omit live tests.
`--headless` also clears the display variables.
Mixed tests register their subtests using `coretest.Live`.

Run `scripts/test --quick` for the architecture checks below and selected
widget and history regressions. Run `scripts/test ./internal/architecture`
for the full architecture suite.

| Architecture test | Quick | Full |
|---|---|---|
| `TestGlobals` | Yes | Yes |
| `TestIndependentType` | Yes | Yes |
| `TestMatchingSourceFiles` | Yes | Yes |
| `TestMatchingStructFiles` | Yes | Yes |
| `TestMatchingTestFunctions` | Yes | Yes |
| `TestFunctionLayout` | Yes | Yes |
| `TestMethodFiles` | Yes | Yes |
| `TestBoundaries` | No | Yes |

`TestBoundaries` links the WebAssembly example and checks imports for the
current platform, Android, WebAssembly, macOS, and Windows. CI runs this
suite in both `scripts/test --headless ./...` and `scripts/test --headless -race ./...`.

## Linux GPU validation

The Linux backend tests require shader tools, a Vulkan 1.3 device, the Khronos
validation layer, and OpenGL ES with `libEGL` and `GL_KHR_debug`. Software Mesa works for
offscreen validation. Missing validators fail even in the headless test suite.

```bash
# Arch
sudo pacman -S --needed jq shaderc spirv-tools glslang \
  vulkan-validation-layers mesa vulkan-swrast
# Ubuntu
sudo apt install jq glslc spirv-tools glslang-tools vulkan-validationlayers \
  mesa-vulkan-drivers libegl1 libegl-mesa0 libgles2 libgl1-mesa-dri
```

Both GPU commands verify that the Vulkan layer reports synchronization checks
as active and that the GL debug queue delivers a probe. They check the GL
program against driver state, link the OpenGL ES shaders with `glslangValidator`,
validate embedded Vulkan binaries with `spirv-val`, and compare recompiled
shader assembly, allowing reordered decorations. Use the scripts to detect
driver errors printed outside Go assertions.

`--gpu` excludes Direct Rendering Manager device tests and `dma-buf` export
tests. `--live` includes them and requires X11, Wayland, `dma-buf` support,
and an awake display.

### Desktop checks in CI {#github-actions-desktop-checks}

GitHub Actions runs `scripts/virtual-desktop -race` on every push and pull request.
Xvfb supplies an X11 display. Sway runs inside it and supplies a Wayland seat, pointer, and
compositor. The drag test uses `swaymsg` on that private socket to press the
pointer button and waits for the compositor to accept the drag.
Mesa renders OpenGL with LLVMpipe and Vulkan with Lavapipe.
The job requires both X11 presenters, Wayland Vulkan readback, and the shared
memory fallback. Missing displays, missing validators, and unexpected skips fail the job.

To reproduce on Ubuntu, install `xvfb xauth sway wayland-utils` alongside the
GPU packages in [Linux GPU validation](#linux-gpu-validation).
On Arch, install `xorg-server-xvfb xorg-xauth sway wayland-utils`.

The virtual job excludes physical Direct Rendering Manager devices, `dma-buf`
export, modifier negotiation with real hardware, and zero-copy presentation.
Its summary reports when native coverage didn't run. To automate native checks, register
a dedicated Linux Actions runner with the `rasm-gpu` label and set the repository
variable `RASM_GPU_RUNNER=true`. Run the service in an active desktop session
with access to X11, Wayland, `/dev/dri` and `/dev/udmabuf`. The hardware job
runs `scripts/test --live` on pushes to `main` only.

## Record and replay interactions

`coretest` drives a bound tree with a virtual clock and an in-memory
clipboard. `New` lays out the tree immediately. Use session methods to record
input, and `Frame` wherever the test needs a full raster:

```go
field := rasm.Init(&textfield.TextField{})
s := coretest.New(&column.Column{Content: []rasm.Widget{field}}, 320, 100)
defer s.Close()
s.Frame()
s.Click(field.X+field.W/2, field.Y+field.H/2, 0)
require.Same(t, field.BaseWidget(), s.Focus())
s.SetClipboard("hello")
s.Key("", "v", input.Ctrl)
s.KeyRelease("v", input.Ctrl)
s.Advance(50 * time.Millisecond)
s.Resize(400, 120)
want := s.Frame()

data, err := json.Marshal(s.Recording())
require.NoError(t, err)
var trace coretest.Recording
require.NoError(t, json.Unmarshal(data, &trace))

fresh := rasm.Init(&textfield.TextField{})
got, err := trace.Replay(&column.Column{Content: []rasm.Widget{fresh}})
require.NoError(t, err)
defer got.Close()
require.Equal(t, "hello", fresh.Edit.Text)
require.Equal(t, want.Pixels(), got.Frames[1].Pixels())
```

`Recording()` snapshots the initial size and ordered actions, including
frame boundaries. Each `Frame()` retains a separate raster in `Frames`.
The JSON contains only inputs, including typed and pasted text. Replay
trusted fixtures on a fresh tree with the same initial state and callbacks.
Direct changes through `s.Ctx` and app state are outside the trace.

Use `Press`, `Motion`, `Release` and `Cancel` for drags, or `Button` for
extra buttons. `Touch` takes `(id, phase, x, y, mods)` and timestamps the
contact automatically. `CancelTouches`, `Wheel`, `Scroll`, `ScrollPx`,
`SetScrollPhase`, `Magnify` and `Rotate` cover gestures.

`s.Now()` returns a `time.Time` starting at the Unix epoch. Only `Advance` moves time, running due host
timers in deadline order, then registration order for ties. Durations in
JSON are nanoseconds. Call `Frame` explicitly after advancing to draw the
new state. Each session owns a private image cache.

Virtual time drives input events such as `Touch`, scheduled widget callbacks,
and local transitions. Session frames don't advance real-time media or the
context's numeric animations. Call `s.Ctx.Playback.Tick(s.Now())` before
each frame to drive those animations with the session clock.

## Frame performance

Keep correctness tests in `name_test.go` and benchmarks in `name_bench_test.go`.
Both require `name.go` in the same directory. Use `-run '^$'` to run only benchmarks.

```bash
go test -tags=live ./host/wayland -run '^$' \
  -bench '^BenchmarkWaylandPresent$' -benchtime=200x
go test -tags=live ./gpu/backends/vulkan -run '^$' -bench . -benchmem
```

For a frame comparison:

```bash
go test . -run '^$' -bench '^BenchmarkFrame$' -benchmem -count=10 > before.txt
# Repeat after the change, writing after.txt.
go run golang.org/x/perf/cmd/benchstat@v0.0.0-20261209194708-331cfee220ce \
  before.txt after.txt
```

Use the same toolchain and idle machine for both runs. The suite exercises idle
frames, 1,000 buttons, 64 nested containers, scrolling, typing, menus, movement,
and a changing dashboard. It includes trace overhead. `p95-ns` samples the last
1,024 frames at most. `px/op` counts painted area including overlap.
`commands/sample` measures a separate untimed command-stream frame.

The hard budgets are deterministic: no layout, paint, or submission on an idle
frame, and only 64 painted pixels for an isolated 8×8 invalidation. Review
timing and allocation changes in the pull request comparison.
Use `s.Ctx.Now()` in time-dependent callbacks.

## Sample pixels

```go
px := raster.Pixels()
width := raster.Width()
p := px[y*width+x]

r := p >> 16 & 0xff
g := p >> 8 & 0xff
b := p & 0xff
```

Compare against `ctx.ThemeSnapshot()` colors or known values. Allow a small
tolerance for antialiased edges.

## Keep tests deterministic

```go
window.Ctx.SetAnimations(false)
require.True(t, window.Ctx.SetTheme("dark"))
window.Ctx.SetScale(1)
```

Give each test a fresh context so changes to the theme, scale, or font
affect only that test.

## Golden frames

The project hashes the frame buffer for pixel-exact tests. The test helper
`frameHash` in `gpu/raster_test.go` shows the encoding. Keep the expected hash
inline in the test and regenerate it only for an intentional rendering change.
For antialiased or font-dependent scenes, prefer targeted pixel samples over a
whole-frame hash.

## Parallel contexts

Give each context its own raster and goroutine. Use `sync.WaitGroup` to
finish both frames before reading pixels or freeing the contexts:

```go
var wg sync.WaitGroup
var errA, errB error
wg.Go(func() { _, errA = ctxA.Render(ra, 800, 600, true) })
wg.Go(func() { _, errB = ctxB.Render(rb, 800, 600, true) })
wg.Wait()
require.NoError(t, errA)
require.NoError(t, errB)
```

Run those tests under `go test -race`. A single context must stay on one
goroutine. Each context owns its motion clock. Use `ctx.Playback.Tick(s.Now())`
to advance widget tweens in virtual time. Rasm synchronizes access to shared
font, icon, and image caches internally.

## Fuzzing

Run each target in its owning package:

```bash
go test ./internal/expr -run '^$' -fuzz '^FuzzParseExpr$' -fuzztime 10s
go test ./widgets/screen -run '^$' \
  -fuzz '^FuzzParseThemeJSON$' -fuzztime 10s
go test ./gpu/imbuf -run '^$' -fuzz '^FuzzDecode$' -fuzztime 10s
```

These exercise expressions, screen-layout JSON and image decoders respectively.
Their seed corpora run with the normal test suite.

## Test the callback, not the window

A headless test doesn't need the X11 loop. Render, press, release, then assert
on your own state or on typed getters such as `n.TextValue()` or
`browser.Result()` from `widgets/filebrowser`. This keeps tests fast
and works in CI without a display.

## Next

- [Raw Rasm and gpu](/guide/raw-rasm)
- [Troubleshooting](/guide/troubleshooting)

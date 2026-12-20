# Installation

## Requirements

- Go 1.27.5 or newer (the minimum in `go.mod`).
- Native windows: [Windows](/guide/hosts#windows) (Win32), Linux (Wayland or X11/XWayland) or [macOS](/guide/hosts#macos) (AppKit).
- Experimental [Android ARM64](https://github.com/emad-elsaid/rasm/tree/main/experiments/android) support uses NativeActivity and software rendering.
- A browser with `GOOS=js GOARCH=wasm` for the canvas host.
- No C compiler, CMake or cgo.
- Headless rendering works on any OS: only `gpu` and `rasm` are used.

## Add the module

```bash
go get github.com/emad-elsaid/rasm
```

Then import the app helpers and the widget packages you use:

```go
import (
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/text"
)
```

`app` uses `host` for the default window factory. Raw `rasm`
applications must import `host` themselves to open
windows. Headless rendering needs no display; `rasm.NewHeadlessSurface` provides
a surface when needed.

## Run the demos

From a clone of the repository:

```bash
go run ./cmd/demo -mode ui
go run ./cmd/showcase
go run ./cmd/demo -mode rasm
```

`demo -mode ui` and `showcase` open a platform window. `demo -mode rasm` renders headlessly and
writes `/tmp/opencode/rasm-demo.png`.

On Linux, if you see `no X11 display` or `no window host`, set `DISPLAY`, start a Wayland
session, or use a headless demo:

```bash
DISPLAY=:0 go run ./cmd/demo -mode ui
RASM_HOST=wayland go run ./cmd/demo -mode ui
```

## Choose a host or renderer

On Windows, Win32 prefers Direct3D 11 with GDI software fallback.
Set `RASM_GPU=d3d11` to require Direct3D 11 when opening the window.

On macOS, call `Open` or `Run` from the main goroutine. The Cocoa host
prefers Metal and falls back to software.

On Linux, `host` prefers Wayland when the session has one and falls back to
X11/XWayland, then headless. Force a host with `RASM_HOST=wayland` or
`RASM_HOST=x11`. The renderer is automatic per host (Vulkan, then GL, then
software on X11; Vulkan then software on Wayland; WebGL then software in the
browser). Force one with `RASM_GPU=software`, `RASM_GPU=gl` or
`RASM_GPU=vulkan` (also `vk`). See [Hosts](/guide/hosts) and
[Renderers](/guide/renderers).

## Build the documentation

The docs are a VitePress site under `docs/`. Node 20+ and npm are needed only
for the docs, not for the library.

```bash
cd docs
npm install
npm run examples
npm run dev
```

Then open the local URL VitePress prints. `npm run build` produces
`docs/.vitepress/dist`.

## Verify the source

Install the [test dependencies](./testing.md#run-all-local-suites) for the
full Linux suite, then run from the repository root:

```bash
go build ./...
scripts/test --all
go vet ./...
```

For a display-free run, use `scripts/test --headless ./...` and inspect the
reported skips.

## Next

- [Quick Start](/guide/quick-start)
- [Hosts](/guide/hosts)
- [Renderers](/guide/renderers)
- [Mental Model](/guide/mental-model)

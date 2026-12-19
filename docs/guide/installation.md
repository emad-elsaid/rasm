# Installation

## Requirements

- Go 1.27.5 or newer (the minimum in `go.mod`).
- Native windows: Linux (Wayland or X11/XWayland) or [macOS](/guide/hosts#macos) (AppKit).
- A browser with `GOOS=js GOARCH=wasm` for the canvas host.
- No C compiler, CMake or cgo.
- Headless rendering works on any OS: only `gpu` and `kit` are used.

## Add the module

```bash
go get github.com/emad-elsaid/bui-go
```

Then import the app helpers and the widget packages you use:

```go
import (
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
)
```

`kit/app` uses `kit/host` for the default window factory. Raw `kit`
applications must import `kit/host` themselves to open
windows. Headless rendering needs no display; `kit.NewHeadlessSurface` provides
a surface when needed.

## Run the demos

From a clone of the repository:

```bash
go run ./cmd/demo -mode ui
go run ./cmd/showcase
go run ./cmd/demo -mode kit
```

`demo -mode ui` and `showcase` open a platform window. `demo -mode kit` renders headlessly and
writes `/tmp/opencode/kit-demo.png`.

On Linux, if you see `no X11 display` or `no window host`, set `DISPLAY`, start a Wayland
session, or use a headless demo:

```bash
DISPLAY=:0 go run ./cmd/demo -mode ui
BUI_HOST=wayland go run ./cmd/demo -mode ui
```

## Choose a host or renderer

On Windows, Win32 prefers Direct3D 11 with GDI software fallback.
Set `BUI_GPU=d3d11` to require Direct3D 11 when opening the window.

On macOS, call `Open` or `Run` from the main goroutine. The Cocoa host
prefers Metal and falls back to software.

On Linux, `kit/host` prefers Wayland when the session has one and falls back to
X11/XWayland, then headless. Force a host with `BUI_HOST=wayland` or
`BUI_HOST=x11`. The renderer is automatic per host (Vulkan, then GL, then
software on X11; Vulkan then software on Wayland; WebGL then software in the
browser). Force one with `BUI_GPU=software`, `BUI_GPU=gl` or
`BUI_GPU=vulkan` (also `vk`). See [Hosts](/guide/hosts) and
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

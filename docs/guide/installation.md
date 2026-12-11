# Installation

## Requirements

- Go 1.27 or newer (the version in `go.mod`).
- Linux for a native window: X11/XWayland, or a Wayland compositor.
- A browser with `GOOS=js GOARCH=wasm` for the canvas host.
- No C compiler, CMake or cgo.
- Headless rendering works on any OS: only `gpu` and `kit` are used.

## Add the module

```bash
go get github.com/emad-elsaid/bui-go
```

Then import the facade, the standard widget set and the host bundle:

```go
import (
	_ "github.com/emad-elsaid/bui-go/builtin"
	_ "github.com/emad-elsaid/bui-go/kit/host"
	"github.com/emad-elsaid/bui-go/ui"
)
```

`builtin` registers the widget plugins; `kit/host` installs the platform window
factory. Applications that only render headlessly can omit `kit/host` and use
`kit.NewHeadlessSurface` when they need a surface.

## Run the demos

From a clone of the repository:

```bash
go run ./cmd/demo -mode ui
go run ./cmd/showcase
go run ./cmd/demo -mode kit
```

`demo -mode ui` and `showcase` open a platform window. `demo -mode kit` renders headlessly and
writes `/tmp/opencode/kit-demo.png`.

If you see `no X11 display` or `no window host`, set `DISPLAY`, start a Wayland
session, or use a headless demo:

```bash
DISPLAY=:0 go run ./cmd/demo -mode ui
BUI_HOST=wayland go run ./cmd/demo -mode ui
```

## Choose a host or renderer

`kit/host` prefers Wayland when the session has one and falls back to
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
npm run dev
```

Then open the local URL VitePress prints. `npm run build` produces
`docs/.vitepress/dist`.

## Verify the source

```bash
go build ./...
go test ./...
go test -race ./core ./gpu ./kit ./ui
go vet ./...
```

## Next

- [Quick Start](/guide/quick-start)
- [Hosts](/guide/hosts)
- [Renderers](/guide/renderers)
- [Mental Model](/guide/mental-model)

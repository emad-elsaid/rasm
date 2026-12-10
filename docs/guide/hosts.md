# Hosts

A host turns the kit into a real application window: it owns the platform
window, delivers input, runs timers and presents the raster. Hosts live behind
the window factory; `kit` itself imports no platform package.

| Host | Package | Build | Presentation |
|---|---|---|---|
| X11 / XWayland | `kit/host/x11` | Linux | `XPutImage`, or opt-in EGL/Vulkan |
| Wayland | `kit/host/wayland` | Linux, not js | `wl_shm` buffers |
| Browser | `kit/host/wasm` | `js && wasm` | canvas `ImageData` |
| Headless | `kit.NewHeadlessSurface` | any | keeps the last raster |

## Choosing a host

Import the host bundle once, next to `builtin`:

```go
import (
	_ "github.com/emad-elsaid/bui-go/builtin"
	_ "github.com/emad-elsaid/bui-go/kit/host"
	"github.com/emad-elsaid/bui-go/kit"
)
```

`kit/host` is a build-tagged bundle:

- `host_linux.go` installs the Wayland/X11 factory on Linux.
- `host_js.go` installs the browser factory for `GOOS=js GOARCH=wasm`.
- `host_stub.go` registers nothing elsewhere, so `kit.NewWindow` returns
  `kit.ErrNoHost`.

On Linux the factory picks a host in this order:

1. `BUI_HOST=wayland` forces Wayland.
2. `BUI_HOST=x11` or `BUI_HOST=xlib` forces X11.
3. With `BUI_HOST` unset, a non-empty `WAYLAND_DISPLAY` that
   `wayland.Supported()` can connect selects Wayland.
4. Everything else, including XWayland sessions, uses X11.

Forcing `BUI_HOST=wayland` without a compositor makes `NewWindow` fail; it does
not fall back. The automatic path checks `wayland.Supported()` first, so it
falls back to X11.

`kit.Supported()` reports whether the registered factory can open a window.
`kit.NewWindow(title, ctx, w, h)` returns `kit.ErrNoHost` when no factory is
registered.

### Environment

| Variable | Values | Effect |
|---|---|---|
| `BUI_HOST` | `wayland`, `x11`, `xlib` | Force the Linux host; `xlib` is an alias for `x11` |
| `BUI_GPU` | `gl`, `vulkan`, `vk` | Opt into a native presenter on X11 |
| `BUI_UI_SCALE` | positive float | X11/Wayland UI scale; overrides the display DPI |
| `BUI_X11_DEBUG` | any non-empty value | Print X11 setup, presenter and loop diagnostics to stderr |
| `BUI_WAYLAND_DEBUG` | any non-empty value | Print Wayland protocol and setup diagnostics to stderr |

`BUI_HOST` is matched exactly. `BUI_GPU` is trimmed and lowercased, so `GL` and
`Vulkan` work too; `vk` means Vulkan. With neither set, the platform default is
Wayland-if-available, X11 otherwise, and software rendering.

## X11

`kit/host/x11` is a port of `kit_window_x11.c` over `jezek/xgb`, a pure-Go X
protocol client. It needs no cgo and works under XWayland.

The window provides:

- A toplevel with `WM_DELETE_WINDOW`, title, size, move/resize, above,
  maximized and opacity hints.
- Clipboard get/set, xcursor pointers, pointer warp and timers through
  `kit.Host.After`.
- Damage-only presentation: only damaged regions reach `XPutImage`.
- `WM`/`WMGet` window controls and `SetProgress` (reports unsupported).
- UI scale from `BUI_UI_SCALE`, else `Xft.dpi / 96`, clamped to at least 1.

```bash
BUI_UI_SCALE=1.5 go run ./cmd/uidemo
BUI_X11_DEBUG=1 go run ./cmd/uidemo
```

`BUI_X11_DEBUG` prints X11 setup and loop diagnostics to stderr.

### GPU opt-in

X11 presents with the software raster by default. Two presenters can replace
`XPutImage`:

```bash
BUI_GPU=gl go run ./cmd/uidemo
BUI_GPU=vulkan go run ./cmd/uidemo
```

`BUI_GPU` accepts `gl`, `vulkan` and `vk` (case-insensitive). A window can also
ask with `win.SetGPU(true)`; the environment picks the API, and with no
`BUI_GPU` that means GL. `win.GPU()` reports whether a presenter is attached.

The presenter attaches on the render goroutine before a frame draws.
`raster.AttachSink` replaces `XPutImage`; the window keeps no GPU state in
`kit`. Any attach or swap failure detaches the sink, marks the raster dirty and
continues on software. Transparent (32-bit ARGB) windows stay on software.

`kit/host/x11` also exposes `SetKeepAlive` and `SetStopCheck` for hosts that
drive `Pump` themselves.

Live tests open real toplevels: `TestX11WindowLive`, `TestX11PresentDamageLive`,
`TestX11ClipboardExternalLive`, `TestX11WMLive`; the GPU paths are
`TestLiveX11GLPresent` and `TestLiveX11VulkanPresent`.

## Wayland

`kit/host/wayland` is a native port of `kit_window_wayland.c` over
`github.com/rajveermalviya/go-wayland/wayland` and `github.com/unxed/xkb-go`.
It is pure Go and needs no cgo or X server.

- **W1** — registry, `wl_compositor`/`wl_shm`, xdg-shell toplevels, two shared
  memory buffers with damage-only copies, frame callbacks, configure/resize/
  close, pointer, XKB keyboard with repeat, timers/wake and xcursor cursors.
- **W2** — `wl_data_device` clipboard, outputs and fractional scale through
  `wp_viewporter` (falling back to integer buffer scale), `xdg-decoration`,
  touch contacts and pinch gestures.
- **W3** — `zwp_text_input_v3` IME and `zwp_primary_selection_v1`. Preedit,
  commit and delete-surrounding arrive in protocol order as
  `Context.ImeEvent`/`Context.ImeDeleteSurrounding`; the focused widget reports
  its caret rect. Middle click pastes the primary selection; a copy sets it.

Deliberate limitations:

- Vulkan presentation is blocked. `vkCreateWaylandSurfaceKHR` needs the
  connection's `wl_display*` and the surface's `wl_surface*`, and the pinned
  pure-Go client keeps object ids only. Wayland stays on the software raster.
- `xdg_popup` is not bound: every kit popup (menus, pie menus, tooltips,
  popovers) draws in-window, so no popup surface is needed.
- `wlr-layer-shell` and drag-and-drop are not implemented; `WM("layer")` is
  the same no-op the X11 host has.
- The compositor-drawn cursor uses `wp_cursor_shape_manager_v1` when present,
  with the fixed xcursor client cursor as fallback.

```bash
BUI_HOST=wayland BUI_WAYLAND_DEBUG=1 go run ./cmd/uidemo
BUI_UI_SCALE=1.5 go run ./cmd/uidemo
```

Live tests: `TestWaylandWindowLive`, `TestWaylandPresentDamageLive`,
`TestWaylandPointerLive`, `TestWaylandKeyboardLive`,
`TestWaylandTouchHandlersLive`, `TestWaylandTextInputLive`,
`TestWaylandCursorShapeLive`, `TestWaylandResizeViewportLive` and the bundle's
`TestBundlePrefersWaylandLive`.

## WASM

`kit/host/wasm` is a browser host built on `syscall/js`. It implements the same
`kit.HostWindow` contract as the native hosts.

- **Canvas** — looks for the element named by `wasm.CanvasID` (default
  `bui-canvas`), then creates one if the document has a body. `SetCanvasID`
  renames it.
- **Injected canvas** — when the embedder sets `globalThis.__bui_canvas` to an
  `HTMLCanvasElement`, the host captures it once per instance and uses it
  instead of looking up the id.
- **Frames** — the raster's damaged rects are copied into canvas `ImageData`
  rows at their stride offset; `requestAnimationFrame` drives frames.
- **Scale** — `devicePixelRatio` becomes the kit scale; the canvas backing
  size is the CSS size times DPR. A `ResizeObserver` follows the CSS box when
  the browser has one, and the `resize` event is a fallback.
- **Input** — DOM mouse, touch, wheel, key and paste events are queued to the
  window loop and mapped to kit input.
- **Clipboard** — writes go to `navigator.clipboard.writeText`, with an
  `execCommand` textarea fallback. Reads are asynchronous, so `ClipGet` serves
  the cached text from a resolved `readText`, a paste event or a write.
- **Timers** — `Host.After` uses `setTimeout`; `CanSchedule` is true.

The window has no pointer warp (`Warp` records nothing), no IME overlay, no
native window id (`Handle` returns 0) and no taskbar progress
(`SetProgress` returns false). `WM`/`WMGet` cover canvas opacity, visibility,
focus, screen size and scale.

The WASM host has no GPU path of its own; [WebGL](/guide/renderers#webgl) is a
separate `gpu.Backend` you attach to a raster.

### Documentation player

The docs use the injected-canvas mode. `docs/.vitepress/theme/examples.js`
loads `wasm_exec.js` once, instantiates one Go program per example and
serializes startup because the host reads the canvas from
`globalThis.__bui_canvas`. `cmd/docsexamples` builds each
`docs/examples/<name>` to `docs/public/examples/<name>.wasm`. The page clears
the global once the canvas has been claimed.

## Host contract

`kit.Host` is the part the context calls:

```go
type Host interface {
	Request()
	SetCursor(cursor int)
	Warp(x, y int)
	ClipGet() (string, bool)
	ClipSet(text string)
	Data() any
	CanSchedule() bool
	After(ms int, f func()) Timer
}
```

`Timer` has one method, `Stop`. `kit.NoHost` is the all-no-op headless default;
`kit.HostFuncs` adapts functions for tests and custom loops. A context adopts a
host with `ctx.SetHost(h)`.

`kit.HostWindow` is one toplevel. It combines `Host` and `Surface` with the loop
and query methods:

```go
type HostWindow interface {
	Host
	Surface

	Show()
	Close()
	Free()
	IsOpen() bool
	Run()
	RunFor(d time.Duration)
	Pump() int
	Running() bool
	Quit()

	GetSize() (w, h int)
	SetSize(width, height int)
	SetTitle(title string)

	Raster() *gpu.Raster
	Renderer() *Renderer
	RenderNow()
	RequestFrame(vsync bool)

	SetCallbacks(cb WindowCallbacks)
	Handle() uint32
	Frames() int

	WM(key string, a, b float64)
	WMGet(key string) (a, b float64, ok bool)
	SetProgress(state int, value float32) bool
}
```

`kit.Surface` is the smaller target contract:

```go
type Surface interface {
	Size() (w, h int)
	Resize(w, h int)
	Present(regions []Rect, r *gpu.Raster)
	Close()
}
```

`kit.NewHeadlessSurface(w, h)` implements `Surface` for tests and embedding. It
keeps the last presented raster in `Raster()` and counts calls in `Frames()`.

`kit.WindowCallbacks` carries the optional hooks a host calls:

```go
type WindowCallbacks struct {
	Data    any
	OnTimer func(data any, win HostWindow, id int)
	OnClose func(data any, win HostWindow) bool
	OnFrame func(data any, win HostWindow)
	OnFocus func(data any, win HostWindow, active bool)
	HitTest func(data any, win HostWindow, x, y int)
}
```

### Registering a host

A bundle installs a constructor and a probe from `init`:

```go
func init() {
	kit.SetWindowFactory(func(title string, ctx *kit.Context, w, h int) (kit.HostWindow, error) {
		return myWindow(title, ctx, w, h)
	})
	kit.SetWindowSupported(func() bool { return myWindowSupported() })
}
```

With no factory, `kit.NewWindow` returns `kit.ErrNoHost` and
`kit.Supported()` is false. A custom host only has to implement
`kit.HostWindow`; the kernel imports nothing platform-specific.

## Live tests

Tests whose names contain `Live` open real displays and skip when the display
is missing. Run the suite without them:

```bash
go test ./... -skip Live
```

See [Headless Testing](/guide/testing) for the display-free path.

## Next

- [Renderers](/guide/renderers)
- [Raw kit and gpu](/guide/raw-kit)
- [Architecture](/guide/architecture)

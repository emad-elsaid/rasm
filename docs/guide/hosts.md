# Hosts

A host turns the toolkit into a real application window: it owns the platform
window, delivers input, runs timers and presents the raster. Hosts live behind
the window factory; `rasm` itself imports no platform package.

| Host | Package | Build | Presentation |
|---|---|---|---|
| X11 / XWayland | `host/x11` | Linux | `XPutImage` (software), EGL/GL or Vulkan swapchain |
| Cocoa | `host/cocoa` | macOS | Metal via `CAMetalLayer` or software via Core Graphics |
| Win32 | `host/win32` | Windows 10 1703 or later | Direct3D 11 via DXGI or software via GDI `StretchDIBits` |
| Wayland | `host/wayland` | Linux, not js | `wl_shm` buffers (software), or Vulkan (zero-copy dmabuf, readback fallback) |
| Browser | `host/wasm` | `js && wasm` | WebGL, else canvas `ImageData` |
| Android (experimental) | `host/android` | `android && arm64` | `NativeActivity` and software RGBA buffers |
| Headless | `rasm.NewHeadlessSurface` | any | keeps the last raster |

## Choosing a host

Import the host bundle:

```go
import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/host"
)
```

`host` is a build-tagged bundle:

- `host_linux.go` selects Wayland or X11 on Linux.
- `host_android_arm64.go` selects Android when the [NativeActivity bootstrap](https://github.com/emad-elsaid/rasm/tree/main/experiments/android) initialized the event pipe.
- `host_darwin.go` selects Cocoa on macOS.
- `host_windows.go` selects Win32 on Windows.
- `host_js.go` selects the browser for `GOOS=js GOARCH=wasm`.
- `host_stub.go` has no window host elsewhere, so `host.NewWindow` returns
  `rasm.ErrNoHost`.

On Linux the bundle resolves a host in this order:

1. **Wayland**, when `WAYLAND_DISPLAY` is set and `wayland.Supported()` can
   connect.
2. **X11/XWayland**, when `DISPLAY` works, including XWayland sessions.
3. **Headless**, when neither connects; `host.NewWindow` returns
   `rasm.ErrNoHost`.

`RASM_HOST` or `host.SetHost` replaces the automatic plan:

- `RASM_HOST=wayland` or `host.SetHost("wayland")` forces Wayland.
- `RASM_HOST=cocoa` or `host.SetHost("cocoa")` forces AppKit on macOS.
- `RASM_HOST=win32` or `host.SetHost("windows")` forces Win32 on Windows.
- `RASM_HOST=x11`/`xlib` or `host.SetHost("x11")` forces X11.
- `host.SetHost("auto")`, or `RASM_HOST=auto` when no Go override is set, clears
  the override and restores the automatic order. `headless` is accepted to
  force the no-window choice.

Forcing `RASM_HOST=wayland` without a compositor makes `NewWindow` fail; it does
not fall back. `host.SetHost` validates the forced host up front and returns
`selection.ErrHostUnavailable` (or `selection.ErrUnknownHost` for a name it does
not know) instead of silently choosing another. The automatic path checks
`wayland.Supported()` first, so it falls back to X11, then headless.

`host.Supported()` reports whether the selected host can open a window.
`host.NewWindow(title, ctx, w, h)` returns `rasm.ErrNoHost` when none is available.

### Inspecting the choice

```go
import "github.com/emad-elsaid/rasm/host"

host.HostName()         // wayland, x11, cocoa, win32, android, wasm or headless
host.RendererName()     // vulkan, gl, metal, d3d11, webgl or software
host.RendererCandidates()
sel, err := host.Selected() // both selections plus the candidate lists
```

Each `HostOption` and `RendererOption` has `Name`, `Available` and a `Detail`
explaining a miss, such as `WAYLAND_DISPLAY is not set` or
`libvulkan does not load`. `Available` is an optimistic display/library probe,
not proof that a window or presenter will attach. `host.Selected()` returns a
`selection.Selection` with the resolved `Host` and `Renderer` infos; each info
also carries `Mode` (`auto` or the forced name) and its ordered candidate list.
See [Renderers](/guide/renderers#detecting-the-choice) for the renderer probe
details.

On Linux, `RASM_HOST_DEBUG=1` prints one `rasm host: <name> (<mode>)` line to
stderr when the window factory resolves a host. `RASM_X11_DEBUG` and
`RASM_WAYLAND_DEBUG` print the same line plus their platform diagnostics.

### Environment

| Variable | Values | Effect |
|---|---|---|
| `RASM_HOST` | `auto`, `wayland`, `x11`, `xlib`, `cocoa`, `win32`, `windows`, `android`, `wasm`, `headless` | Force a host; `auto` is the default |
| `RASM_GPU` | `auto`, `vulkan`, `vk`, `gl`, `metal`, `d3d11`, `webgl`, `software` | Force a renderer; `auto` is the default |
| `RASM_UI_SCALE` | positive float | X11/Wayland UI scale; overrides the display DPI |
| `RASM_X11_DEBUG` | any non-empty value | Print X11 setup, presenter and loop diagnostics to stderr |
| `RASM_WAYLAND_DEBUG` | any non-empty value | Print Wayland protocol and setup diagnostics to stderr |
| `RASM_WAYLAND_DMABUF` | `0` | Disable Wayland Vulkan zero-copy (dmabuf); present through readback |
| `RASM_HOST_DEBUG` | any non-empty value | On Linux, print the selected host and mode when the window factory runs |

`RASM_HOST` and `RASM_GPU` are trimmed and lowercased. `xlib` is `x11`, `vk` is
`vulkan`, `cpu`/`raster` are `software`, and `none` is `headless`. With no
variable set, the platform default is Wayland-if-available, X11 otherwise, and
the host-aware renderer priority below. `RASM_GPU=software` is the deterministic
opt-out for tests and pixel comparisons.

## Automatic renderers

Host selection runs first, then the renderer plan is derived from the chosen
host:

| Host | Priority |
|---|---|
| X11 | Vulkan (Xlib swapchain), GL (EGL-on-X11), software |
| Cocoa | Metal, software |
| Win32 | Direct3D 11, software |
| Wayland | Vulkan (dmabuf zero-copy, `wl_shm` readback fallback), software |
| Browser | WebGL, software `ImageData` |
| Headless | software |

On attach or context-creation failure the host tries the next candidate,
ending with software. A forced renderer is tried alone: `RASM_GPU=gl` never silently
selects Vulkan, and an unavailable forced renderer returns a clear error
(`selection.ErrRendererUnavailable` or `selection.ErrRendererUnsupported`).

`rasm.HostWindow` reports the attached renderer through `win.RendererName()`.
The concrete X11 and Wayland windows also expose `SetGPU` and `SetRenderer`.
`SetGPU(true)` requests automatic selection unless a renderer was forced;
`SetGPU(false)` returns to software.

### Handling frame failures

`ctx.Render` and `app.Render` return `(regions, err)`. A failed submission
returns zero regions and leaves a full redraw pending. `win.RenderNow()` and
`win.Present()` return errors directly, even when a software repaint is queued.

For automatic rendering, install `OnRenderError` before opening the window
to observe fallback on the UI thread. `Run` and `RunFor` return errors that
stop the loop, including failures to open the window when using `app.App`.

```go
a.Ctx.OnRenderError = func(err error) {
    log.Printf("renderer fallback: %v", err)
}
if err := a.Run(); err != nil {
    return err
}
```

## Desktop shell

`shell` provides desktop integration independently of the chosen renderer.
Call it from the window's UI loop (the main thread on macOS). Use
`shell.ShellFeatures()` to discover transports, then check each operation's
result: a desktop service may disappear or deny permission.

| Feature | Linux (X11 and Wayland) | Windows | macOS |
| --- | --- | --- | --- |
| `ShellFeatureTray` | StatusNotifierWatcher, icon theme name and D-Bus menu | Notification area, `.ico` file | Status bar, image file or named image |
| `ShellFeatureNotify` | Freedesktop Notifications | Notification-area balloon | UserNotifications in an identified `.app` bundle |
| `ShellFeatureProgress` | KDE JobView service | Taskbar button | Shared Dock badge (latest update wins) |
| `ShellFeatureRecent` | XDG `recently-used.xbel` | Recent Documents | NSDocumentController |

Open the window before registering a tray. For example, with a `rasm.HostWindow`
named `win` and a platform icon string named `icon`:

```go
shell.ShellSetAppID("org.example.Editor")
tray, err := shell.NewTray(win, icon, "Editor")
if err != nil {
    return err
}
defer tray.Close()
if !shell.TraySetMenu(tray, []rasm.MenuItem{
    {Text: "Show", Enabled: 1, Checked: -1, Fn: func(any) { win.Show() }},
    {Text: "Quit", Enabled: 1, Checked: -1, Fn: func(any) { win.Quit() }},
}) {
    return errors.New("could not install tray menu")
}
if err := win.Run(); err != nil {
    panic(err)
}
return nil
```

Keep the host alive until `tray.Close()`. Its `After` queue delivers activation
and menu callbacks. `ShellSetCallbacks` installs a process-wide listener for
`rasm.EvActivate` and `rasm.EvClick` (the menu item's `Ref` follows its `Fn`).
`TraySetIcon` and `TraySetTooltip` update the registered item.

`ShellNotify(title, body, icon)` returns zero on submission failure. A nonzero
result means a request, not proof of display: macOS asks permission asynchronously
and uses the bundle icon. `WindowSetProgress(win, shell.ProgressNormal, 0.5)`
shows 50%; use `ProgressNone` to clear it. On KDE, `ProgressError` ends the job.

`ShellAddRecent(path)` always remembers nonempty paths in memory and returns
one when submitted to the desktop. `ClearRecentFiles` and `SetRecentLimit`
affect only the in-memory list. Browser and mobile hosts have only this list.

## Windows

Create, run and free each window on the same goroutine. `NewWindow` pins
that goroutine to its OS thread until `Free`. Windows created together share
the thread's message queue. Running one window also drives its siblings.
Use `After` to schedule UI work from other goroutines.

Client sizes and pointer coordinates are physical pixels. The host tracks
per-monitor DPI and uses Unicode keyboard and clipboard text.

Direct3D 11 keeps a BGRA texture on the GPU between frames. The renderer
updates damaged regions and copies the texture to the DXGI swap chain.
It uses the system `d3dcompiler_47.dll` to compile the built-in HLSL shaders.
Set `RASM_GPU=d3d11` to require device creation or `RASM_GPU=software` to use
GDI. In automatic mode a failed device setup falls back to GDI. A presentation
failure requests a full software repaint and reports the frame error.

See [Windows verification](testing.md#windows-rendering-and-presentation) for
the offscreen and desktop tests.

## macOS

Call `Open`, `Run` and `Close` from the main goroutine. Cocoa pins that
goroutine to the initial OS thread. One AppKit event loop services all
open windows. Window creation and `SetSize` take points; `GetSize` returns
backing pixels. Each context follows its window's backing scale.

```bash
RASM_GPU=metal go run ./cmd/showcase
RASM_GPU=software go run ./cmd/showcase
```

Metal retains the previous frame in a GPU texture, updates damaged regions
and copies the result to a `CAMetalLayer`. An unavailable drawable schedules
a retry. A failed GPU command detaches the sink and requests a complete
software redraw. Check `win.RendererName()` for the active renderer.

Command shortcuts use Rasm's Ctrl modifier. AppKit delivers marked and
committed text through `NSTextInputClient`. The host supports plain-text
clipboard access and a shared Dock progress badge; pointer warping is unavailable.

## X11

`host/x11` is a port of `kit_window_x11.c` over `jezek/xgb`, a pure-Go X
protocol client. It needs no cgo and works under XWayland.

The window provides:

- A toplevel with `WM_DELETE_WINDOW`, title, size, move/resize, above,
  maximized and opacity hints.
- Clipboard get/set, xcursor pointers, pointer warp and timers through
  `rasm.Host.After`.
- Damage-only presentation: only damaged regions reach `XPutImage`.
- `WM`/`WMGet` window controls and `SetProgress` through the KDE JobView service.
- UI scale from `RASM_UI_SCALE`, else `Xft.dpi / 96`, clamped to at least 1.

```bash
RASM_UI_SCALE=1.5 go run ./cmd/demo -mode ui
scripts/test -tags=live ./host/wayland
RASM_X11_DEBUG=1 go run ./cmd/demo -mode ui
```

`RASM_X11_DEBUG` prints X11 setup and loop diagnostics to stderr.

### GPU presentation

X11 tries Vulkan, GL and then software. Force one with:

```bash
RASM_GPU=gl go run ./cmd/demo -mode ui
RASM_GPU=vulkan go run ./cmd/demo -mode ui
RASM_GPU=software go run ./cmd/demo -mode ui
```

A window can also ask with `win.SetGPU(true)`; without a forced renderer that
is the automatic priority. `win.GPU()` reports whether a presenter is attached
and `win.RendererName()` names it (`vulkan`, `gl` or `software`).

The presenter attaches on the render goroutine before a frame draws.
`raster.AttachSink` replaces `XPutImage`; the window keeps no GPU state in
`rasm`. An attach failure walks to the next candidate, then software; a swap
failure detaches the sink, marks the raster dirty and continues on software.
Transparent (32-bit ARGB) windows stay on software.

`host/x11` also exposes `SetKeepAlive` and `SetStopCheck` for hosts that
drive `Pump` themselves.

Live tests open real toplevels: `TestNewWindow/X11WindowLive`, `TestWindow_RenderNow`,
`TestWindow_ClipGet/X11ClipboardExternalLive`, `TestWindow_WMGet/X11WMLive`; the GPU paths are
`TestWindow_Present/LiveX11GLPresent` and `TestWindow_Present/LiveX11VulkanPresent`.

## Wayland

The compositor applies each device's natural-scroll preference. The host
combines both axes of a pointer frame and converts touchpad and continuous
motion from surface coordinates to raster pixels. Wheel events use notches.

`host/wayland` is a native port of `kit_window_wayland.c` over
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
  The host registers its own text-input proxy: events route by surface id, so a
  stale focus enter for an already destroyed surface is ignored instead of
  panicking the reader.
- **W4** — Vulkan presentation, layer-shell and drag-and-drop. The frame
  renders into exported dmabuf images the compositor samples (or, as a fallback,
  the headless target copied into the `wl_shm` buffer the software path
  presents). `zwlr_layer_shell_v1` v4 maps
  a window onto a background/bottom/top/overlay layer, and `wl_data_device`
  carries drag sources and destinations.

### Vulkan zero-copy and readback

```bash
RASM_GPU=vulkan go run ./cmd/demo -mode ui
RASM_GPU=vk RASM_WAYLAND_DEBUG=1 go run ./cmd/demo -mode ui
RASM_WAYLAND_DMABUF=0 RASM_GPU=vulkan go run ./cmd/demo -mode ui
```

With no `RASM_GPU` the Wayland host tries Vulkan and falls back to software.
`RASM_GPU=vulkan` (or `vk`) forces Vulkan with the best present path, in this
order: **zero-copy dmabuf**, then **Vulkan readback** into the `wl_shm` buffer
the software path presents, then **software**.

Zero-copy: the presenter renders into three exportable dmabuf images and the
host hands them to the compositor as `wl_buffer`s from the hand-written
`zwp_linux_dmabuf_v1` client. It is tried only when the compositor advertises
ARGB8888 (used for every window, premultiplied like the raster), the Vulkan
device exports a modifier the compositor accepts, and the device matches
(the v4 feedback `main_device` against the Vulkan DRM nodes; on a hybrid GPU
only a tranche whose target device is the Vulkan device counts). Modifiers go
in compositor tranche order with LINEAR last. Every buffer is probed with the
asynchronous `params.create` (`created`/`failed` are non-fatal, unlike
`create_immed`), so a rejected modifier just moves to the next one; frames use
the readback path until a probe succeeds. A display error or any Vulkan error
afterwards demotes the window to readback (and then software) and is reported
as a frame error. Resizes and scale changes recreate the images and buffers.
`Window.GPUZeroCopy()` reports the path; `Window.GPUInfo()` and
`RASM_WAYLAND_DEBUG` add the modifier and device-match result.
`RASM_WAYLAND_DMABUF=0` forces readback.

Known limits: a hybrid GPU whose compositor has no tranche on the Vulkan device
reads back; a compositor without `zwp_linux_dmabuf_v1` reads back; only the
default (not per-surface) feedback is used, so later feedback changes are
ignored; synchronisation is a CPU wait on the frame fence before commit, not
explicit sync (`wp_linux_drm_syncobj`); `VK_KHR_wayland_surface` stays unbound
because the pinned client has object ids only.

Each zero-copy image keeps its pixels between uses. Rasm repaints the current
damage and any changes the image missed while the compositor held it. Only
the new damage is reported to the compositor.

The readback path updates damaged regions of a retained Vulkan target and
copies new and missed changes into the acquired `wl_shm` buffer.
Transparent windows keep Vulkan (premultiplied `0xAARRGGBB`, ARGB8888 on both
paths). Any attach or present failure drops the sink and continues on the
software raster. `win.SetGPU(true)` asks for the
automatic priority, and `win.GPU()` reports whether one is attached.

### Layer-shell

`WM("layer", layer, keyboard)` recreates the surface role. The layer is `0`
background, `1` bottom, `2` top or `3` overlay; `-1` returns to a regular
toplevel. `keyboard` is the layer surface's keyboard interactivity (`0` none,
`1` exclusive, `2` on demand). `WM("anchor", edges, exclusive)` sets the anchor
bitfield (`rasm.AnchorN|AnchorS|AnchorW|AnchorE`) and exclusive zone; anchoring
both ends of an axis asks the compositor for that axis' size. Without the
protocol the window stays an xdg toplevel; `WMGet("layer")` reports whether
the compositor has it (`0`/`1`) and the window's current layer.

### Drag and drop

`Window.DragStart(text, uris)` starts a drag from the window over
`wl_data_device`, offering `text/plain` and/or `text/uri-list`. The serial is
the last input event's, as the protocol requires (pointer button, touch or
keyboard); a synthetic test has none, so a drag cannot start unattended. `Window.SetDragHandler(fn)` receives `DragEvent`s
(`DragEnter`, `DragMotion`, `DragLeave`, `DragDrop`) with window-local
coordinates, the chosen MIME type, and the text or parsed URI list at drop.

Deliberate limitations:

- `xdg_popup` is not bound: every Rasm popup (menus, pie menus, tooltips,
  popovers) draws in-window, so no popup surface is needed.
- The compositor-drawn cursor uses `wp_cursor_shape_manager_v1` when present,
  with the fixed xcursor client cursor as fallback.

```bash
RASM_HOST=wayland RASM_WAYLAND_DEBUG=1 go run ./cmd/demo -mode ui
RASM_UI_SCALE=1.5 go run ./cmd/demo -mode ui
```

Live tests: `TestNewWindow/WaylandWindowLive`, `TestHostState_Present`,
`TestHostState_PointerButton`, `TestHostState_KeyboardKey/WaylandKeyboardLive`,
`TestHostState_TouchDown`, `TestHostState_SetupTextInput`,
`TestHostState_EnsureCursorShape`, `TestWindow_ApplyViewport/WaylandResizeViewportLive`,
`TestLayerShell_GetLayerSurface/WaylandLayerShellLive`, `TestWindow_Vulkan/WaylandVulkanLive` and the bundle's
`TestSupported`. Missing required compositor features or drivers fail the
live suite. `TestWindow_DragStart/WaylandDragLive` needs an input serial
from the compositor. The virtual desktop suite supplies a pointer press
through its private Sway socket. The
synthetic routing tests (`TestHostState_DragEnter/DragEnterMotionDropURIList`, `TestHostState_DragLeave`,
`TestDragMime`, `TestWindow_DragStart/DragStartGuards`) pass headless.

## WASM

`host/wasm` is a browser host built on `syscall/js`. It implements the same
`rasm.HostWindow` contract as the native hosts.

- **Canvas** — looks for the element named by `wasm.CanvasID` (default
  `rasm-canvas`), then creates one if the document has a body. `SetCanvasID`
  renames it.
- **Injected canvas** — when the embedder sets `globalThis.__rasm_canvas` to an
  `HTMLCanvasElement`, the host captures it once per instance and uses it
  instead of looking up the id.
- **Frames** — WebGL draws the sink stream straight to the canvas through
  `webgl.NewFromElement`. When WebGL is unavailable or `RASM_GPU=software` is
  set, the raster's damaged rects are copied into canvas `ImageData` rows at
  their stride offset. A failed automatic WebGL attach reports the error; if the attempt
  locked the canvas, the host replaces it with a fresh 2D canvas and continues
  on `ImageData`. `requestAnimationFrame` drives frames.
- **Scale** — `devicePixelRatio` becomes the toolkit scale; the canvas backing
  size is the CSS size times DPR. A `ResizeObserver` follows the CSS box when
  the browser has one, and the `resize` event is a fallback.
- **Input** — DOM mouse, touch, wheel, key and paste events are queued to the
  window loop and mapped to Rasm input.
- **Clipboard** — writes go to `navigator.clipboard.writeText`, with an
  `execCommand` textarea fallback. Reads are asynchronous, so `ClipGet` serves
  the cached text from a resolved `readText`, a paste event or a write.
- **Timers** — `Host.After` uses `setTimeout`; `CanSchedule` is true.

The window has no pointer warp (`Warp` records nothing), no IME overlay, no
native window id (`Handle` returns 0) and no taskbar progress
(`SetProgress` returns false). `WM`/`WMGet` cover canvas opacity, visibility,
focus, screen size and scale.

The browser host tries WebGL first, then software `ImageData`. `RASM_GPU=webgl`
forces WebGL and `RASM_GPU=software` keeps the deterministic Canvas2D path;
either way the canvas sizing, DPR, cursor and clipboard behavior are unchanged.
WebGL text uses the Canvas2D fallback, so glyph shapes can differ from the
software raster; use `RASM_GPU=software` for pixel comparisons. The shared docs
example runner, `docs/examples/example.Run`, calls `host.SetRenderer("software")`
so every example canvas stays on the deterministic `ImageData` path. See
[WebGL](/guide/renderers#webgl).

### Documentation player

The docs use the injected-canvas mode. `docs/.vitepress/theme/examples.js`
loads `wasm_exec.js` once, instantiates one Go program per example and
serializes startup because the host reads the canvas from
`globalThis.__rasm_canvas`. `cmd/docsexamples` builds each
`docs/examples/<name>` to `docs/public/examples/<name>.wasm`. The page clears
the global once the canvas has been claimed.

## Host contract

`rasm.Host` is the part the context calls:

```go
type Host interface {
	Request()
	SetCursor(cursor int)
	Warp(x, y int)
	ClipGet() (string, bool)
	ClipSet(text string)
	Data() any
	CanSchedule() bool
	After(delay time.Duration, f func()) Timer
}
```

`Timer` has one method, `Stop`. `rasm.NoHost` is the all-no-op headless default;
`rasm.HostFuncs` adapts functions for tests and custom loops. A context adopts a
host with `ctx.SetHost(h)`.

`rasm.HostWindow` is one toplevel. It combines `Host` and `Surface` with the loop
and query methods:

```go
type HostWindow interface {
	Host
	Surface

	Show()
	Close()
	Free()
	IsOpen() bool
	Run() error
	RunFor(d time.Duration) error
	Pump() int
	Running() bool
	Quit()

	GetSize() (w, h int)
	SetSize(width, height int)
	SetTitle(title string)

	Raster() *gpu.Raster
	Renderer() *Renderer
	RenderNow() error
	RequestFrame(vsync bool)

	SetCallbacks(cb WindowCallbacks)
	Handle() uint32
	Frames() int
	RendererName() string

	WM(key string, a, b float64)
	WMGet(key string) (a, b float64, ok bool)
	SetProgress(state int, value float32) bool
}
```

`rasm.Surface` is the smaller target contract:

```go
type Surface interface {
	Size() (w, h int)
	Resize(w, h int)
	Present(regions []Rect, r *gpu.Raster) error
	Close()
}
```

`rasm.NewHeadlessSurface(w, h)` implements `Surface` for tests and embedding. It
keeps the last presented raster in `Raster()` and counts calls in `Frames()`.

`rasm.WindowCallbacks` carries the optional hooks a host calls:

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

### Frame pacing

Windows pace animation frames by default. Use `app.AppOpts{DisableVSync: true}`
to request unpaced rendering when creating a window. To change it on the UI
thread after opening the window:

```go
if window, ok := a.Window.(rasm.VSyncWindow); ok {
    accepted := window.SetVSync(false)
    fmt.Println("accepted:", accepted, "pacing enabled:", window.VSync())
}
```

`VSync()` reports host pacing, not the monitor's scanout. Check it after the
first frame, when the presenter has attached. Disabling pacing does not
schedule redraws on an idle window. `RequestFrame` still requests individual
callbacks; it does not change the window's presentation mode.

- Wayland can skip frame callbacks, but still waits for free buffers.
- X11 uses the RandR mode of the output with the largest window overlap.
  Missing mode timing falls back to 60 Hz. Unpaced mode requests EGL swap
  interval zero or Vulkan immediate presentation; FIFO-only surfaces stay paced.
- Win32 targets 60 Hz for paced animation and uses swap interval one on Direct3D 11.
- Cocoa waits for AppKit events and timer deadlines while idle. Paced animation
  follows a Core Video display link, falling back to the screen's maximum frame
  rate or 30 Hz if both sources are unavailable. Unpaced mode disables Metal
  layer display sync.
- Browsers control pacing and do not implement `rasm.VSyncWindow`. The input
  queue preserves discrete events and coalesces adjacent pointer positions.

For X11 and Wayland, `hostutil.SetClipboardBudget(bytes)` and
`hostutil.SetClipboardTimeout(duration)` configure native clipboard transfers.
Nonpositive values restore 16 MiB and 300 ms. X11 uses incremental transfers
when the selection exceeds the connection's request size.

### Using a custom host

Pass a constructor to the app:

```go
opts := app.AppOpts{NewWindow: myWindow}
```

A custom window implements `rasm.HostWindow`; the kernel imports nothing
platform-specific.

## Live tests

Tests whose names contain `Live` open real displays and skip when the display
is missing. Run the suite without them:

```bash
go test ./... -skip Live
```

See [Headless Testing](/guide/testing) for the display-free path.

## Next

- [Renderers](/guide/renderers)
- [Raw Rasm and gpu](/guide/raw-rasm)
- [Architecture](/guide/architecture)

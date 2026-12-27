# Hosts

Choose a host to open a window for your app. The host owns the platform
window, delivers input, runs timers, and presents the raster. The window
factory selects the host. `rasm` itself imports no platform package.

| Host | Package | Build | Presentation |
|---|---|---|---|
| X11 or XWayland | `host/x11` | Linux | Software via `XPutImage`, GL via `libEGL`, or a Vulkan swapchain |
| Cocoa | `host/cocoa` | macOS | Metal via `CAMetalLayer` or software via Core Graphics |
| Win32 | `host/win32` | Windows 10 1703 or later | Direct3D 11 via the DirectX Graphics Infrastructure (DXGI) or software via `StretchDIBits` in the Graphics Device Interface (GDI) |
| Wayland | `host/wayland` | Linux, not js | Software via `wl_shm` buffers or Vulkan via zero-copy dmabuf with a readback fallback |
| Browser | `host/wasm` | `js && wasm` | WebGL, else canvas `ImageData` |
| Android | `host/android` | `android && arm64` | `NativeActivity` with Vulkan or software rendering |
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
- `host_android_arm64.go` selects Android when the [NativeActivity bootstrap](https://github.com/emad-elsaid/rasm/tree/main/cmd/androiddemo#how-it-works) initialized the event pipe.
- `host_darwin.go` selects Cocoa on macOS.
- `host_windows.go` selects Win32 on Windows.
- `host_js.go` selects the browser for `GOOS=js GOARCH=wasm`.
- `host_stub.go` has no window host elsewhere, so `host.NewWindow` returns
  `rasm.ErrNoHost`.

On Linux the bundle resolves a host in this order:

1. **Wayland**, when the environment defines `WAYLAND_DISPLAY` and `wayland.Supported()` can
   connect.
2. **X11/XWayland**, when `DISPLAY` works, including XWayland sessions.
3. **Headless**, when neither connects. `host.NewWindow` returns
   `rasm.ErrNoHost`.

### Opening another window

Create one app per process. Call `Run` once with at least one window.
In a button callback, call `NewWindow` on the same app:

```go
a := app.New()
defer a.Close()

a.NewWindow("Editor", rasm.Init(&column.Column{
	Content: []rasm.Widget{
		rasm.Init(&button.Button{
			Caption: text.Text{Text: "Open tools"},
			OnClick: func() {
				a.NewWindow("Tools", rasm.Init(&text.Text{Text: "Tools"}))
			},
		}),
		rasm.Init(&button.Button{Caption: text.Text{Text: "Quit"}, OnClick: a.Close}),
	},
}))
return a.Run()
```

Each click builds a fresh widget tree on the UI goroutine. The loop opens
the window after the callback returns. You don't need another `Run` call
or a goroutine. If opening fails, `Run` returns the error.

- `window.Close()` closes just that window. Closing the editor leaves any
  tools windows running.
- Closing the last window returns control to the caller of `Run`.
- `a.Close()` stops the loop and releases all windows and shared resources.
  The deferred call also covers errors and is safe after the Quit button.
- `a.RunFor(d)` returns after a positive timeout and leaves open windows intact.

The browser creates a separate canvas for each additional window. The
Android host supports one window per activity.
See [Build for Android](/guide/android) to package and run your app.

### Choosing a window factory

Use `host.Options` to choose a host and renderer for one app and its child windows.
On Linux, windows from the same factory share an event loop. Create a separate
factory for each independent window group. The first successful open selects
the host for the group.

```go
opts := host.Options{Host: "x11", Renderer: "software"}
a := app.New()
a.WindowFactory = opts.WindowFactory()
root := rasm.Init(&column.Column{})
window := a.NewWindowWith("Demo", [2]int{640, 480}, app.Opts{}, root)
```

An empty `Host` uses `RASM_HOST`. An empty `Renderer` uses `RASM_GPU`.
Set either field to `"auto"` to use the automatic order regardless of the environment.
Host names include `wayland`, `cocoa`, `win32` or `windows`, `x11` or `xlib`,
and `headless` for no window.

Without a compositor, `RASM_HOST=wayland` makes `NewWindow` fail without
fallback. Call `opts.Selected()` to check the host before opening a window. It returns
`selection.ErrHostUnavailable` for an unavailable host or `selection.ErrUnknownHost`
for an unknown name instead of choosing another host. The automatic path checks
`wayland.Supported()` first, so it falls back to X11, then headless.

`host.Supported()` reports whether the selected host can open a window.
`host.NewWindow(title, ctx, w, h)` returns `rasm.ErrNoHost` when none is available.

### Inspecting the choice

```go
import "github.com/emad-elsaid/rasm/host"

host.Name()         // wayland, x11, cocoa, win32, android, wasm or headless
host.RendererName()     // vulkan, gl, metal, d3d11, webgl or software
host.RendererCandidates()
sel, err := host.Selected() // both selections plus the candidate lists
```

Each `HostOption` and `RendererOption` has `Name`, `Available` and a `Detail`
explaining a miss, such as `WAYLAND_DISPLAY is not set` or
`libvulkan does not load`. `Available` checks the display or library.
Even if the check passes, a window or presenter can fail to attach. `host.Selected()` returns a
`selection.Selection` with the resolved `Host` and `Renderer`. Each includes
an ordered candidate list and a `Mode` of `auto` or the forced name.
See [Renderers](/guide/renderers#detecting-the-choice) for the renderer probe
details.

On Linux, `RASM_HOST_DEBUG=1` prints one `rasm host: <name> (<mode>)` line to
stderr when the window factory resolves a host. `RASM_X11_DEBUG` and
`RASM_WAYLAND_DEBUG` print the same line plus their platform diagnostics.

### Environment

| Variable | Values | Effect |
|---|---|---|
| `RASM_HOST` | `auto`, `wayland`, `x11`, `xlib`, `cocoa`, `win32`, `windows`, `android`, `wasm`, `headless` | Force a host. The default is `auto`. |
| `RASM_GPU` | `auto`, `vulkan`, `vk`, `gl`, `metal`, `d3d11`, `webgl`, `software` | Force a renderer. The default is `auto`. |
| `RASM_UI_SCALE` | positive float | Override the display DPI for UI scaling on X11 and Wayland |
| `RASM_X11_DEBUG` | any non-empty value | Print X11 setup, presenter, and loop diagnostics to stderr |
| `RASM_WAYLAND_DEBUG` | any non-empty value | Print Wayland protocol and setup diagnostics to stderr |
| `RASM_WAYLAND_DMABUF` | `0` | Use Vulkan readback instead of zero-copy dmabuf on Wayland |
| `RASM_HOST_DEBUG` | any non-empty value | On Linux, print the selected host and mode when the window factory runs |

Rasm trims whitespace from `RASM_HOST` and `RASM_GPU` and converts both values to lowercase.
`xlib` is `x11`, `vk` is
`vulkan`, `cpu`/`raster` are `software`, and `none` is `headless`. With no
variable set, Linux prefers Wayland and falls back to X11. The host determines
renderer priority. Use `RASM_GPU=software` for deterministic tests and pixel comparisons.

## Automatic renderers

Rasm selects a host first, then tries renderers in this order:

| Host | Priority |
|---|---|
| X11 | Vulkan with an Xlib swapchain, GL via `libEGL` on X11, software |
| Cocoa | Metal, software |
| Win32 | Direct3D 11, software |
| Wayland | Vulkan with zero-copy dmabuf or `wl_shm` readback, software |
| Android | Vulkan with zero-copy presentation or readback, software |
| Browser | WebGL, software `ImageData` |
| Headless | software |

On attach or context-creation failure the host tries the next candidate,
ending with software. If you force a renderer, the host tries only that renderer.
For example, `RASM_GPU=gl` never selects Vulkan. If the host can't use your
choice, it returns `selection.ErrRendererUnavailable` or `selection.ErrRendererUnsupported`.

`rasm.HostWindow` reports the attached renderer through `win.RendererName()`.
The concrete X11 and Wayland windows also expose `SetGPU` and `SetRenderer`.
`SetGPU(true)` requests automatic selection unless you force a renderer.
`SetGPU(false)` returns to software.

### Handling frame failures

`ctx.Render` and `window.Render` return `(regions, err)`. A failed submission
returns zero regions and leaves a full redraw pending. `win.RenderNow()` and
`win.Present()` return errors directly, even when the host queues a software repaint.

For automatic rendering, install `OnRenderError` before opening the window
to observe fallback on the UI thread. `Run` and `RunFor` return errors that
stop the loop, including failures to open the window when using `app.App`.

```go
window.Ctx.OnRenderError = func(err error) {
    log.Printf("renderer fallback: %v", err)
}
if err := a.Run(); err != nil {
    return err
}
```

## Desktop shell

`shell` provides desktop integration independently of the chosen renderer.
Call it from the window's UI loop. On macOS, this loop runs on the main thread. Use
`shell.Features()` to discover transports, then check each operation's
result: a desktop service may disappear or deny permission.

On Linux, both X11 and Wayland support these features.

| Feature | Linux | Windows | macOS |
| --- | --- | --- | --- |
| `ShellFeatureTray` | StatusNotifierWatcher, icon theme name, and D-Bus menu | Notification area, `.ico` file | Status bar with an image file or named image |
| `ShellFeatureNotify` | Freedesktop Notifications | Notification-area balloon | UserNotifications in an identified `.app` bundle |
| `ShellFeatureProgress` | K Desktop Environment (KDE) JobView service | Taskbar button | Shared Dock badge showing the last update |
| `ShellFeatureRecent` | Desktop history in `recently-used.xbel` | Recent Documents | NSDocumentController |

Use one `shell.Session` per app. Windows that share a session also
share its app ID, tray callbacks, and in-memory history.
Open the window before registering a tray. For example, with a `rasm.HostWindow`
named `win` and a platform icon string named `icon`:

```go
var session shell.Session
session.SetAppID("org.example.Editor")
tray, err := session.NewTray(win, icon, "Editor")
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
and menu callbacks. `session.SetCallbacks` listens to all trays in the session for
`rasm.EvActivate` and `rasm.EvClick`. For each `rasm.MenuItem`, `Ref` follows `Fn`.
`TraySetIcon` and `TraySetTooltip` update the registered item.

`session.Notify(title, body, icon)` returns zero on submission failure. A nonzero
result means a request, not proof of display: macOS asks permission asynchronously
and uses the bundle icon. `WindowSetProgress(win, shell.ProgressNormal, 0.5)`
shows 50%. Use `ProgressNone` to clear it. On KDE, `ProgressError` ends the job.

`session.AddRecent(path)` always remembers nonempty paths in memory and returns
one when submitted to the desktop. `ClearRecentFiles` and `SetRecentLimit`
affect only the in-memory list. Browser and mobile hosts have only this list.

## Windows

Create, run and free each window on the same goroutine. `NewWindow` pins
that goroutine to its OS thread until `Free`. Windows created together share
the thread's message queue. Running one window also drives its siblings.
Use `After` to schedule UI work from other goroutines.

Client sizes and pointer coordinates are physical pixels. The host tracks
per-monitor DPI and uses Unicode keyboard and clipboard text.

Direct3D 11 keeps a texture on the GPU between frames. Its channels follow
blue, green, red, and alpha order. The renderer
updates damaged regions and copies the texture to the DXGI swap chain.
It uses the system `d3dcompiler_47.dll` to compile the built-in High Level Shading Language (HLSL) shaders.
Set `RASM_GPU=d3d11` to require device creation or `RASM_GPU=software` to use
GDI. In automatic mode a failed device setup falls back to GDI. A presentation
failure requests a full software repaint and reports the frame error.

See [Windows verification](testing.md#windows-rendering-and-presentation) for
the offscreen and desktop tests.

## macOS

Call `Open`, `Run` and `Close` from the main goroutine. Cocoa pins that
goroutine to the initial OS thread. One AppKit event loop services all
open windows. Window creation and `SetSize` take points. `GetSize` returns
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
clipboard access and a shared Dock progress badge. It doesn't support pointer warping.

## X11

`host/x11` is a port of `kit_window_x11.c` over `jezek/xgb`, a pure-Go X
protocol client. It needs no cgo and works under XWayland.

The window provides:

- A top-level window with `WM_DELETE_WINDOW` and hints for title, size,
  moving, resizing, always-on-top behavior, maximization, and opacity.
- Clipboard reads and writes, xcursor pointers, pointer warping, and timers through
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

X11 tries Vulkan, GL, and then software. Force one with:

```bash
RASM_GPU=gl go run ./cmd/demo -mode ui
RASM_GPU=vulkan go run ./cmd/demo -mode ui
RASM_GPU=software go run ./cmd/demo -mode ui
```

`win.SetGPU(true)` requests the same order unless you force a renderer.
`win.GPU()` reports whether the window has a GPU presenter.
`win.RendererName()` returns `vulkan`, `gl`, or `software`.

The presenter attaches on the render goroutine before a frame draws.
`raster.AttachSink` replaces `XPutImage`. The window keeps no GPU state in
`rasm`. If attachment fails, the host tries the next candidate, then software.
If a swap fails, the host detaches the sink, marks the raster dirty, and continues on software.
Transparent windows stay on software and use 32-bit pixels with alpha,
red, green, and blue channels in that order.

For direct control of the loop, open windows with `NewWindowWithRenderer` on
one `x11.Runtime` or `wayland.Runtime`. The runtime owns `SetKeepAlive`,
`SetStopCheck`, and `WakeInit`. Call `Wake` from another goroutine to signal
the loop.

Live tests open real toplevels: `TestNewWindow/X11WindowLive`, `TestWindow_RenderNow`,
`TestWindow_ClipGet/X11ClipboardExternalLive`, and `TestWindow_WMGet/X11WMLive`. The GPU paths are
`TestWindow_Present/LiveX11GLPresent` and `TestWindow_Present/LiveX11VulkanPresent`.

## Wayland

The compositor applies each device's natural-scroll preference. The host
combines both axes of a pointer frame and converts touchpad and continuous
motion from surface coordinates to raster pixels. Wheel events use notches.

`host/wayland` is a native port of `kit_window_wayland.c` over
`github.com/rajveermalviya/go-wayland/wayland` and `github.com/unxed/xkb-go`.
It uses pure Go and needs no cgo or X server.

- **W1**: the registry, `wl_compositor`, `wl_shm`, and xdg-shell top-level windows.
  Two shared memory buffers copy only damaged regions. The host handles frame
  callbacks, configuration, resizing, closing, timers, and wakeups. It supports
  pointer input, xcursor cursors, and the X Keyboard Extension (XKB) with key repeat.
- **W2**: the `wl_data_device` clipboard, outputs, `xdg-decoration`, touchscreen
  contacts, and pinch gestures. Fractional scaling uses `wp_viewporter` and
  falls back to integer buffer scaling.
- **W3**: input method editor support via `zwp_text_input_v3` and primary
  selection via `zwp_primary_selection_v1`. The host delivers preedit, commit,
  and delete-surrounding events in protocol order through `ctx.IME.Event`
  and `ctx.IME.DeleteSurrounding`. The focused widget reports its caret rectangle.
  Copying sets the primary selection. A middle click pastes it.
  The host registers its own text-input proxy and routes events by surface ID.
  It ignores stale focus entry events for destroyed surfaces so the reader doesn't panic.
- **W4**: presentation through Vulkan, layer-shell, and drag and drop.
  The compositor samples exported dmabuf images that hold the rendered frame.
  As a fallback, the host copies the headless target into the `wl_shm` buffer
  that the software path presents. `zwlr_layer_shell_v1` v4 maps a window
  to the background, bottom, top, or overlay layer. `wl_data_device` carries
  drag sources and destinations.

### Vulkan zero-copy and readback

```bash
RASM_GPU=vulkan go run ./cmd/demo -mode ui
RASM_GPU=vk RASM_WAYLAND_DEBUG=1 go run ./cmd/demo -mode ui
RASM_WAYLAND_DMABUF=0 RASM_GPU=vulkan go run ./cmd/demo -mode ui
```

With no `RASM_GPU` the Wayland host tries Vulkan and falls back to software.
`RASM_GPU=vulkan` or `RASM_GPU=vk` forces Vulkan. The host prefers **zero-copy
dmabuf**, then tries **Vulkan readback** into the `wl_shm` buffer that the
software path presents. **Software** is the final fallback for presentation failures.

Zero-copy: the presenter renders into three exportable dmabuf images and the
host hands them to the compositor as `wl_buffer`s from the hand-written
`zwp_linux_dmabuf_v1` client. Zero-copy requires all three conditions:

- The compositor advertises ARGB8888. Every window uses premultiplied colors, like the raster.
- The Vulkan device exports a modifier the compositor accepts.
- The tranche, a group of formats, passes the device check. If the host knows
  both the tranche target and the Vulkan device's Direct Rendering Manager (DRM)
  nodes, the target must match one of those nodes.

The host tries modifiers in compositor tranche order, with LINEAR last.
It probes each buffer with asynchronous `params.create`. Unlike `create_immed`,
this request lets the host handle `created` or `failed` without a fatal error.
If the compositor rejects a modifier, the host tries the next one.
Frames use readback until a probe succeeds.

After a successful probe, the host reports any display or Vulkan error as a
frame error and switches to readback, then software if necessary.
Resizes and scale changes recreate the images and buffers.
`Window.GPUZeroCopy()` reports the path. `Window.GPUInfo()` and
`RASM_WAYLAND_DEBUG` add the modifier and device-match result.
`RASM_WAYLAND_DMABUF=0` forces readback.

The host uses readback if the compositor lacks `zwp_linux_dmabuf_v1` or
no tranche passes these checks. It uses only default
feedback and ignores per-surface feedback and later changes.

The CPU waits on the frame fence before commit instead of using explicit
sync through `wp_linux_drm_syncobj`. The pinned client exposes only object IDs,
so the host can't bind `VK_KHR_wayland_surface`.

Each zero-copy image keeps its pixels between uses. Rasm repaints the current
damage and any changes the image missed while the compositor held it. Rasm
reports only the new damage to the compositor.

The readback path updates damaged regions of a retained Vulkan target and
copies new and missed changes into the acquired `wl_shm` buffer.
Transparent windows keep Vulkan. Both paths use premultiplied ARGB8888
pixels in `0xAARRGGBB` format. Any attach or present failure drops the sink
and continues on the software raster. `win.SetGPU(true)` requests automatic
selection. `win.GPU()` reports whether the window has a GPU presenter.

### Layer-shell

`WM("layer", layer, keyboard)` recreates the surface role. Set `layer` to `0`
for background, `1` for bottom, `2` for top, or `3` for overlay. Use `-1` to
return to a regular top-level window. Set `keyboard` to `0` for no keyboard
input, `1` for exclusive input, or `2` for input on demand.

`WM("anchor", edges, exclusive)` sets the anchor bitfield
`rasm.AnchorN|AnchorS|AnchorW|AnchorE` and the exclusive zone. Anchoring
both ends of an axis asks the compositor to set the size along that axis.
Without the protocol, the window stays an xdg top-level window.
`WMGet("layer")` reports protocol support as `0` or `1` and returns the window's current layer.

### Drag and drop

`Window.DragStart(text, uris)` starts a drag from the window over
`wl_data_device`, offering `text/plain`, `text/uri-list`, or both. The protocol
requires the serial from the last pointer button, touchscreen, or keyboard event.
A synthetic test lacks that serial, so it can't start a drag unattended.

`Window.SetDragHandler(fn)` registers a handler for four `DragEvent` types:
`DragEnter`, `DragMotion`, `DragLeave`, and `DragDrop`. Events include
window-local coordinates and the chosen media type. On drop, the handler
also receives the text or parsed URI list.

Deliberate limitations:

- Rasm draws all popups inside the window, including menus, pie menus,
  tooltips, and popovers. The host doesn't bind `xdg_popup` or need a popup surface.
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
`TestLayerShell_GetLayerSurface/WaylandLayerShellLive`, `TestWindow_Presenter/WaylandVulkanLive` and the bundle's
`TestSupported`. Missing required compositor features or drivers fail the
live suite. `TestWindow_DragStart/WaylandDragLive` needs an input serial
from the compositor. The virtual desktop suite supplies a pointer press
through its private Sway socket. These synthetic routing tests pass headless:
`TestHostState_DragEnter/DragEnterMotionDropURIList`, `TestHostState_DragLeave`,
`TestDragMime`, and `TestWindow_DragStart/DragStartGuards`.

## Wasm

`host/wasm` runs WebAssembly in the browser through `syscall/js`. It implements the same
`rasm.HostWindow` contract as the native hosts.

- **Canvas**: the host looks for `rasm-canvas` and creates it if needed.
  Use `wasm.NewWindowOnCanvas` to select a different DOM ID for each window.
- **Injected canvas**: when the embedder sets `globalThis.__rasm_canvas` to an
  `HTMLCanvasElement`, each new window uses it unless you specify a canvas ID.
- **Frames**: the host uses `webgl.Driver.OpenCanvas` to draw the sink stream
  directly to the canvas with WebGL. If WebGL is unavailable or you set
  `RASM_GPU=software`, the host copies damaged raster rectangles into canvas
  `ImageData` rows at their stride offset. The host reports any error during
  automatic WebGL attachment. If the attempt locked the canvas, the host
  replaces it with a fresh 2D canvas and continues
  on `ImageData`. `requestAnimationFrame` drives frames.
- **Scale**: `devicePixelRatio` becomes the toolkit scale. The canvas backing
  size is the CSS size times the device pixel ratio. A `ResizeObserver` follows the CSS box when
  the browser has one, and the `resize` event is a fallback.
- **Input**: click, tap, or scroll over a canvas to give it focus. Only the
  focused canvas receives keystrokes and pasted text. When focus moves, the
  previous canvas stops dragging, clears held keys, and cancels active touches.
- **Clipboard**: writes go to `navigator.clipboard.writeText`, with an
  `execCommand` textarea fallback. `ClipGet` returns the text cached by
  `ClipSet` or a paste event.
- **Timers**: `Host.After` uses `setTimeout`. `CanSchedule` returns true.

The browser lacks pointer warping, an input method editor overlay, a native
window ID, and taskbar progress. `Warp` records nothing, and
`shell.WindowSetProgress` returns false. `WM` and `WMGet` cover canvas opacity,
visibility, focus, screen size, and scale.

The browser host tries WebGL first, then software `ImageData`. `RASM_GPU=webgl`
forces WebGL and `RASM_GPU=software` keeps the deterministic Canvas2D path.
Both paths use the same canvas sizing, device pixel ratio, cursor, and clipboard behavior.
WebGL and the software raster use the same Go fonts and text layout. See
[WebGL](/guide/renderers#webgl).

### Documentation player

The docs use the injected-canvas mode. `docs/.vitepress/theme/examples.js`
loads `wasm_exec.js` once, instantiates one Go program per example and
serializes startup because the host reads the canvas from
`globalThis.__rasm_canvas`. `cmd/docsexamples` builds each
`docs/examples/<name>` to `docs/public/examples/<name>.wasm`. The page clears
the global once the host claims the canvas.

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

`Timer` has one method, `Stop`. The headless default, `rasm.NoHost`, does nothing.
`rasm.HostFuncs` adapts functions for tests and custom loops. A context adopts a
host with `ctx.SetHost(h)`.

`rasm.HostWindow` is one toplevel. It combines `Host` and `Surface` with the loop
and query methods:

```go
type HostWindow interface {
	Host
	Surface

	Show()
	Free()
	IsOpen() bool
	Run() error
	RunFor(d time.Duration) error
	Pump() int
	Running() bool
	Quit()

	Raster() *gpu.Raster
	Renderer() *Renderer
	RenderNow() error
	RequestFrame(vsync bool)

	SetCallbacks(cb WindowCallbacks)
	Frames() int
	RendererName() string
}
```

Use `Size`, `Resize`, and `Close` from `Surface`. Check `controls, ok := win.(rasm.WindowControls)`
before calling `SetTitle`, `WM`, or `WMGet`. Android manages its own title and placement.

Desktop hosts expose `Handle() uint32` for diagnostics and `SetProgress(int, float32) bool`
for taskbar progress. `shell.WindowSetProgress` returns false if the host lacks
`SetProgress` or rejects the update.

`rasm.Surface` is the smaller target contract:

```go
type Surface interface {
	Size() (w, h int)
	Resize(w, h int)
	Present(regions []image.Rectangle, r *gpu.Raster) error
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
}
```

### Frame pacing

Windows pace animation frames by default. Use `app.Opts{DisableVSync: true}`
to request unpaced rendering when creating a window. To change it on the UI
thread after opening the window:

```go
if window, ok := window.Host.(rasm.VSyncWindow); ok {
    accepted := window.SetVSync(false)
    fmt.Println("accepted:", accepted, "pacing enabled:", window.VSync())
}
```

`VSync()` reports host pacing, not the monitor's scanout. Check it after the
first frame, when the presenter has attached. Turning off pacing doesn't
schedule redraws on an idle window. `RequestFrame` still requests individual
callbacks without changing the window's presentation mode.

- Wayland can skip frame callbacks, but still waits for free buffers.
- X11 uses the RandR mode of the output with the largest window overlap.
  Missing mode timing falls back to 60 Hz. Unpaced mode requests a `libEGL` swap
  interval zero or Vulkan immediate presentation. Surfaces that support only
  `VK_PRESENT_MODE_FIFO_KHR` stay paced.
- Win32 targets 60 Hz for paced animation and uses swap interval one on Direct3D 11.
- Cocoa waits for AppKit events and timer deadlines while idle. Paced animation
  follows a Core Video display link, falling back to the screen's maximum frame
  rate or 30 Hz if both sources are unavailable. Unpaced mode disables Metal
  layer display sync.
- Browsers control pacing and don't implement `rasm.VSyncWindow`. The input
  queue preserves discrete events and coalesces adjacent pointer positions.

On X11 and Wayland, call `win.SetClipboardBudget(bytes)` and
`win.SetClipboardTimeout(duration)` on each window to limit native transfers
and the wait for a clipboard owner. Nonpositive values restore the defaults
of 16 MiB and 300 ms. X11 uses incremental transfers when the selection
exceeds the connection's request size. Wayland also applies the receiving
window's limits to primary selection and drag-and-drop reads. On Windows,
`win.SetClipboardBudget(bytes)` limits clipboard reads in `image/png` format.

### Using a custom host

Pass a constructor to the app:

```go
a := app.New()
a.WindowFactory = myWindow
```

A custom window implements `rasm.HostWindow`. All windows from the factory
must share an event loop. When a native window closes, call `ctx.OnHostClosed`
on the UI goroutine if the callback isn't nil.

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

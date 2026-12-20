# Architecture

Dependencies point from application wiring to widgets and the kernel:

```text
kit/app       → kit/host, kit/a11y, widget packages, kit
kit/widgets/* → kit, other widget packages
kit           → kit/anim, kit/theme, kit/icons, internal helpers, core, gpu
```

## Frame order and state ownership

An application owns its windows. Each `kit.Context` owns one widget tree, input
state, animation player, frame callbacks and damage list. Keep a context, its tree and its raster
on one goroutine. `Context.Free` detaches subscriptions and runs cleanup hooks.
`App.Close` also releases the host window.

When a widget is hidden or disabled through its base setters, its optional
`CancelInteraction()` runs before the context releases focus and capture.
Rich text uses this to clear a selection shared by adjacent blocks.

`App.Run` and `App.RunFor` finish deferred cleanup after the loop unwinds.
When driving `win.Run()` yourself after `app.Open()`, use `defer app.Close()`
in the driving function. A close request during dispatch asks the loop to quit;
the deferred call releases the window and context once dispatch has stopped.

1. **Input.** The host sends window coordinates to the context. Hit testing checks
   popups before the header and root. Capture can redirect the gesture. Callbacks
   can change state and request layout or damage a rectangle.
2. **Frame.** `Render` adopts the theme and processes media, transitions and
   scrolling. A resize can trigger layout immediately, even outside `Render`.
3. **Layout.** Measure natural sizes, arrange the viewport and popups, then
   invalidate old and new bounds. View changes and frame callbacks can require
   another layout before painting.
4. **Paint.** With no damage, return zero. Otherwise clip and paint each region:
   viewport, popups, then tooltip. Keep tree mutations out of drawing code.
5. **Submit.** The raster ends the full or partial frame. The host owns display
   presentation. The context clears consumed damage and publishes accessibility
   changes. Media notifications queue damage for the owning context's next frame.

### Resources

Use an image cache per application or share one explicitly. Install a cache
before rendering. `SetImageCache` detaches previous subscriptions. A caller
that supplied a cache owns `Exit` after its last window closes.

```go
images := kit.NewImageCache()
defer images.Exit()
window := app.NewAppWith("Editor", [2]int{800, 600}, app.AppOpts{Images: images})
defer window.Close()
themes := kit.NewThemeRegistry()
if err := themes.LoadJSON([]byte(`{"themes":[{"name":"Studio","font.size":15}]}`)); err != nil {
    return err
}
themes.Apply(window.Ctx, "Studio")
```

`Apply` pins a snapshot, including font selection, size and shadow overrides.
Replacing a named definition takes effect on the next `Apply`. Child windows
inherit the parent’s resources unless configured separately. Font bytes and
glyph caches are shared by the GPU package. Package-level theme and image
operations use the shared defaults.

### Inspect a frame

Run `go run ./cmd/showcase` on a desktop and press **Ctrl+Shift+I**. Click
**Pick widget** in Developer Tools, move over the application and click a widget.
The app displays the highlight and dimensions. The picker consumes the click.
Press **Escape** to cancel.

To add the same tools to your own `*app.App`, import
`github.com/emad-elsaid/bui-go/kit/inspector` and bind a callback before `Run`:

```go
tools := inspector.New(window.Ctx)
show := func() {
    if err := tools.Show(); err != nil {
        log.Print(err)
    }
}
window.Bind("f12", show)
window.Add(button.New("Inspect", button.Opt{OnClick: show}))
```

Call `Show` on the UI goroutine once the target window is open. It uses the
context's child window factory and reserves its trace slot while open. Repeated
calls reuse the window. Close it normally or call `tools.Close()` to detach.
Freeing the target context also closes the inspector.

In **Elements**, drag the divider to resize the tree and properties panes.
Click an ancestor in the Properties breadcrumb to reveal it in the tree.
**Copy widget path** includes the full path even when the panel is narrow.
Padding and gap accept pixel expressions such as `2 * 6 px`.
Double-click the divider to restore the default split. The properties pane
scrolls independently, and its Layout, State and Live properties sections collapse.

| Tool | What to try |
| --- | --- |
| Elements | Hover a tree row to highlight its widget. Select it to inspect geometry, clip and state. **Ctrl+F** focuses search; **Ctrl+Shift+C** toggles the picker in Developer Tools. Edit enabled state, fill, weight, height, padding and gap. **Undo edit** or **Ctrl+Z** reverses an edit on its original widget; **Ctrl+Y** or **Ctrl+Shift+Z** reapplies it. A drag counts as one edit. Edits persist after closing the tools. |
| Console | Run `help`, `inspect`, `children`, `parent`, `find button`, `focus`, `frame`, `pick`, `repaint`, `undo` or `clear`. Call `tools.Log(message)` from UI callbacks to add application output while open. |
| Events | Filter the last 500 delivered events by name or target, pause capture, copy the log or select a row to reveal its widget. |
| Performance | Click a [table](/components/table) header to sort the last 180 painted frames. Click again to reverse the order or drag a header divider to resize columns. Filter by a minimum duration (ms) or count, or show only frames over the 60 Hz budget. Click a timeline bar to reveal its matching row. The timeline and summary cover the full recording. **Copy CSV** exports filtered rows in table order with durations in nanoseconds. Times include diagnostic work and exclude display presentation. |
| Memory | Inspect Go process metrics and image-cache activity. Set a baseline and compare widget counts after navigation. |
| Rendering | Toggle widget boundaries, selection highlighting and damage borders on the application. Inspect individual paint regions. |
| Accessibility | Search the accessibility tree, inspect focus and state or filter interactive entries missing names. |
| Network | Filter the last 500 HTTP exchanges from instrumented clients by status, method or URL. Select one to inspect protocol, content type and declared length. |

To connect an HTTP client, wrap its transport once before starting requests:

```go
client := &http.Client{Transport: tools.Transport(nil)}
```

Pass an existing `http.RoundTripper` instead of `nil` to retain custom behavior.
The wrapper measures time until response headers or failure. It records the
scheme, host and path, omitting URL userinfo, query strings and request and
response bodies. Paths and content type parameters are shown verbatim.
**Clear** removes completed requests, including queued results. Requests still
in flight can appear when they finish. Capture runs only while the window is open. The Network tab
reports records dropped when the UI cannot drain the queue fast enough.

The waterfall shows time to headers or failure relative to the earliest matching
request. Each bar matches one list row, newest completion first; red marks
failures and HTTP errors. Select a bar or row to inspect it. Scroll the chart
to see more requests, Ctrl-scroll to zoom and Shift-scroll to pan. New results
and filter changes fit the time range to the matching requests. Shift-drag to
measure an interval and count overlapping requests. Shift-click to clear it.

For a headless tree, call `inspector.Attach(ctx)` before rendering.
Mount the returned `Panel` in a separate tree on the
same goroutine. Call `Refresh()` after rendering the target and `Close()` to
detach. `Strict` catches nested rendering and layout during paint.

For custom tools, install `Context.Trace` instead. `Phase` receives `true` on
entry and `false` on exit. `Event` observes delivery before application handlers.
`Draw` counts widget draw calls, not GPU commands. `Overlay` draws over the
application inside each damage clip after tooltips. `Pick` intercepts primary
presses and receives the deepest visible widget, or nil on Escape or a miss.
Trace callbacks are synchronous and must not mutate the observed tree.

## Widget composition

Constructors return concrete pointers. Containers, `kit.On`, and `kit.NewContext`
accept `kit.Widget`. `Child`, `Children` and `ParentWidget` expose the original
instances. The kernel links the embedded bases for traversal and dispatches
optional behaviors through their owners.

Mount a detached widget as a root or header. `NewContext` leaves the root
empty if the widget is already mounted. `SetHeader` ignores mounted widgets
and clears capture, focus and popups from the previous header when replacing
it. `Add` and `AddAt` return false for live roots and headers. Ordinary
children can move between containers. Use these operations rather than writing
`Parent`, `Kids` or `CtxRoot` directly.

`kit.Base` manages tree membership, geometry, layout invalidation, input routing
and lifecycle. A setting belongs on `Base` only if it makes sense for every
widget. Widgets own their specialized state and expose typed methods. Shared
capabilities such as `kit.NumericRange` and `kit.VerticalScroll` are embedded
only where supported. In a custom constructor, pass each embedded component
by address, for example `kit.InitBase(w, &w.Caption, &w.LeadingIcon)`.
This connects setters to the owning widget for layout and redraw.

```go
area := textarea.New("Draft", textarea.Opt{Rows: 8})
area.SetRows(12)
area.SetTextValue("Revised draft")
```

`SetTextValue` replaces the buffer silently. `SetValueString` also records
undo during input and notifies listeners when the value changes.

### Text interaction

Each context owns a `textInteraction` that coordinates editor focus, menus,
selection controls and IME state. Clipboard operations use the current host
with a shared in-process fallback. Widgets and hosts use the `Context` API.

Hosts send contacts to `Context.Touch`. Tapping an editor places the caret;
holding selects a word. The text subsystem draws handles above the widget tree
and routes their drags to the focused editor. The floating toolbar offers Cut,
Copy, Paste and Select All. Mouse presses and typing dismiss the touch controls.

Right-clicking a text field, search field or text area opens an edit menu
with Undo, Redo, Cut, Copy, Paste, Delete and Select All. The selection and
edit history survive opening or dismissing the menu. `App` binds this menu
automatically; standalone contexts use `menu.Bind(ctx)`. The same editing
operations are available with Ctrl+Z, Ctrl+Shift+Z or Ctrl+Y, Ctrl+X, Ctrl+C,
Ctrl+V, Delete and Ctrl+A. On macOS use Command in place of Ctrl.

Single-line fields use `kit.Editing` and `Renderer.TeDraw`. Custom layouts
implement `kit.SelectionEditor` and `kit.DoublePresser`, and record both
endpoints with `kit.ImeSetCaret` and `ImeComp.SetAnchor` in window pixels.
An empty anchor rectangle means the selection is collapsed. The editor owns
text offsets, line wrapping and scrolling. It needs no platform APIs.

### Motion targets

`kit` turns `Initial`, `Animate` and `Transition` into tracks for
`kit/anim`. A `*kit.Base` satisfies `anim.Target` through `AnimationValue`
and `SetAnimationValue`. Custom targets should use a comparable type, usually
a pointer, because the engine indexes active tracks by target and property.

Hidden widgets and children of collapsed containers stop driving frames.
Their tweens resume from the same playhead when shown. A shared timeline
keeps its children synchronized while any target remains visible. Each
window requests frames only for its own widgets and unbound playback.

The timeline and caller each hold a running motion. `kit` releases its
handle immediately. An application that needs playback controls can keep
the handle and release it later. The last release calls `ReleaseAnimation`
on targets implementing `anim.TargetLifecycle`, then runs the motion's
`Cleanup` callback. See [Animations](/guide/theming#animations).

### Calling the API

Each widget has one constructor, `New`. Pass required inputs first, then
one `Opt` value, then children. Use `Opt{}` for defaults. Widgets without
configuration omit `Opt`. A split takes two named panes before its options.

```go
column.New(column.Opt{Padding: 12},
    label.New("Name", label.Opt{Bold: true}),
    text.New("", "Cube", text.Opt{}),
    button.New("Save", button.Opt{OnClick: save}),
)
```

## Widget plugins

Import one package per widget, including layout containers and composite editors:

```go
import (
    "github.com/emad-elsaid/bui-go/kit/widgets/button"
    "github.com/emad-elsaid/bui-go/kit/widgets/column"
    "github.com/emad-elsaid/bui-go/kit/widgets/label"
    "github.com/emad-elsaid/bui-go/kit/widgets/text"
)
```

### The production boundary

The rule is one-way:

- The `kit` kernel package imports no `kit/widgets/*` package.
- `kit.Context` runs the tree without knowing concrete widgets. It provides
  window creation and event dispatch; widgets construct dialogs and menus.
- Composite widgets import the packages they build.
- Applications, demos and `_test` packages import the plugin packages they
  construct.
- Inside `kit`, a widget behavior is found by capability, never by naming a concrete leaf type. `kit/widgets/*` may import `kit` and each other (acyclic); the
  kernel may not import them.

## Kernel API

`kit/kernel_api.go` is the generic surface a widget package uses. Nothing in it
names a leaf widget type.

- **Node and frame helpers** — `CancelPress`, `Is`, `Emit`, `Changed`,
  `Invalidate`, `NodeHasImage`, `NodeRect`, `AlphaOr`, `StateOf`,
  `FormatNumber`, `Snap`.
- **Editing** — `BeginEdit`, `EditKey`, `EditNext`, `RecordUndo`.
- **Drawing** — `Renderer.DrawNodeImage`, `Renderer.DrawNodeImageFit`.
  `ctx.RD.Sample(x, y)` reads a packed ARGB pixel from the last rendered buffer.
- **Behaviors** — the kernel checks optional interfaces such as `kit.Measurer`,
  `kit.Drawer` and `kit.Presser` at the point of use.

`kit.Widget` requires `BaseWidget() *kit.Base`, provided by embedding `kit.Base`.
The tree holds pointers to that embedded state. Each base stores its owner:
its `Widget` field points back to the concrete instance for behavior dispatch.
`WidgetInfo()` supplies optional metadata defaults.

### Capabilities

`Metadata.Caps` is a `kit.Capability` bit set that tells the kernel what role a
widget plays without naming it. Bits name kernel mechanisms only: `CapTextInput`, `CapTabStop`,
`CapMultilineInput`, `CapNoIme`, `CapPopupOwner`, `CapBorrowedBody`,
`CapCanvas`, `CapSplit`, `CapColumn`, `CapRow` and `CapCurrent`. Other behavior
uses optional methods (`PopupPick`, `RowText`, `ForwardEvent`, ...) or widget flags (`ClsCollapsible`, `ClsUnclamped`).

For example, `CapTextInput` opens an edit on focus and `CapPopupOwner` opens a
popup. Methods define how each instance responds.

### Typed constructors

Widget constructors such as `button.New("", button.Opt{})` return concrete pointers.
`kit.InitBase(w, components...)` initializes the embedded base and binds
the supplied components to their owner. APIs such as `Add`,
`NewContext` and `SetHeader` accept constructed widgets without initializing
them. Use `w.BaseWidget()` when an API requires `*kit.Base`.
`kit.Is[*button.Button](n)` checks the Go type of the widget. `Base.Type()`
returns its descriptive metadata name.

## Host factory

`host.NewWindow` opens a window using the selected platform host. Apps can
provide their own constructor through `app.AppOpts.NewWindow`.

The contracts are `kit.HostWindow` (toplevel, loop and query methods),
`kit.Host` (input, clipboard, cursor, timers) and `kit.Surface`
(`Size`/`Resize`/`Present`/`Close`). `kit.NewHeadlessSurface` implements
`Surface`; `kit.NoHost` and `kit.HostFuncs` cover headless and test hosts.

`kit/host` is the build-tagged bundle: Linux selects Wayland/X11, macOS selects
Cocoa, Windows selects Win32 and `js/wasm` selects the canvas host. Before
opening a window, the bundle asks `kit/host/selection` for the host plan and
calls the selected platform constructor. `BUI_HOST_DEBUG` (or either platform
debug variable) prints the resolved host and mode. See [Hosts](/guide/hosts).

## Host selection

`kit/host/selection` is the platform-free policy. It owns:

- **Names** — `auto`, `wayland`, `x11`/`xlib`, `cocoa`, `win32`/`windows`, `wasm`/`browser`,
  `headless`/`none`; renderers `auto`, `vulkan`/`vk`, `gl`/`gles`/`egl`,
  `metal`, `d3d11`/`direct3d11`, `webgl`/`webgl2`, `software`/`cpu`/`raster`.
- **Requests** — a Go override from `SetHost`/`SetRenderer` beats `BUI_HOST`/
  `BUI_GPU`, which beats `auto`.
- **Plans** — `HostOption` and `RendererOption` carry `Name`, `Available` and
  a `Detail` for a miss. `PlanHosts` and `PlanRenderers` walk only available
  candidates for `auto`; an explicit name is planned alone and fails with
  `ErrHostUnavailable`, `ErrRendererUnavailable` or `ErrRendererUnsupported`
  instead of switching.
- **Host-aware renderer support** — `SupportedRenderers(host)` is X11
  Vulkan/GL/software, Wayland Vulkan/software, browser WebGL/software and
  headless software.
- **Resolution** — `ResolveHost` and `ResolveRenderer` apply the request to the
  real probes. `Selection` holds both `HostInfo` and `RendererInfo`, each with
  the chosen name, request mode and ordered candidate list.

The `kit/host` bundle exposes the reads as `HostName`, `RendererName`, `RendererCandidates` and `Selected`, and the
writes as `SetHost` and `SetRenderer`. Platform hosts import `selection` for
their `RendererCandidates` and plans; `kit` does not.

## Renderer seam

`gpu.Sink` is the primitive stream. GPU backends provide `Sink()` and
`Close()`. `gpu.Raster.AttachSink`
switches a raster from pixels to stream emission, and `DetachSink` switches it
back.

Two Go-only extensions widen the stream without changing the raster API.
`Sink.Mesh` carries indexed triangles with per-vertex UVs and colors plus a
texture id, so a texture-capable backend draws the mesh rather than an
untextured triangle list. `TextRun.Glyphs()` exposes one coverage mask per
glyph at its actual pen phase; GL and Vulkan pack those masks with
`frame.GlyphAtlas` in `gpu/backends/internal/frame` and draw one quad per glyph, falling back to the whole-run
mask when a run cannot be split. Backends that do not consume an extension
degrade to the older primitive: an untextured triangle list, or a single
text-mask quad.

The host owns the presenter decision through `kit/host/selection`. Each
platform host reports `RendererCandidates` with availability and a `Detail`;
`selection.PlanRenderers` keeps only the renderers
`selection.SupportedRenderers(host)` allows and preserves the host's order. On
X11, `kit/host/x11` walks Vulkan then GL and attaches the winner to the window
raster; `BUI_GPU` or `SetGPU(true)` sets the request, `SetRenderer` forces one,
and attach or context-creation failures walk to the next candidate, then
software. A present or swap failure after attach drops straight to software; it
does not retry the remaining candidates. On Wayland, `kit/host/wayland` attaches
the Vulkan presenter and renders straight into exported dmabuf images the
compositor samples (zero-copy), falling back to a `ReadFrame` copy into the
`wl_shm` buffer, then to software. The browser host
attaches WebGL to the canvas and falls back to Canvas2D `ImageData`. Only `auto`
walks the attach plan; a forced renderer is tried alone. See
[Renderers](/guide/renderers).

## Adding a widget plugin

1. Create `kit/widgets/<name>` with a type embedding `kit.Base` and implement
   the needed methods (`Measure`, `Draw`, ...) on pointer receivers.
2. Return `kit.Metadata` from `WidgetInfo()` for kernel roles or accessibility.
3. Define `X` and `New` in `widget.go`. Return `*X`; call `kit.InitBase(w, components...)` once in the constructor.
4. Put `Opt` in `opt.go` when the widget has options.
5. Keep `kit` free of the import.
6. Add headless tests in `widget_test.go`. Run `go test . -run TestWidgetStructure`.

`kit/widgets/badge` is a worked example: it imports `kit` and
defines the `badge` widget and its constructor. See
[Widget Plugins](/guide/plugins).

## Adding a host

1. Create a package under `kit/host/<platform>` with a type implementing
   `kit.HostWindow` (or at least `kit.Surface` for an embedded target).
2. Add a `selection.HostOption` to the matching bundle's `hostCandidates`, with
   an `Available` probe and a `Detail` for a miss.
3. Report renderers with `selection.RendererOption` values from the package,
   and add each supported name to `selection.SupportedRenderers` for that host.
4. Add its constructor to the host bundle's explicit selection.
5. Put the platform behind a build tag and import it from the matching
   `kit/host` bundle (`host_linux.go`, `host_js.go`, `host_stub.go`).
6. Keep `kit` free of the platform package. The host imports `kit`, not the
   reverse.
7. Add display-free unit tests for mapping and protocol helpers, and a `Live`
   test that skips without a display.

See [Hosts](/guide/hosts).

## Adding a renderer

1. Consume `gpu.Sink` in a new package under `gpu/backends/<name>`. Do not
   change `gpu.Raster`.
2. Expose `Sink() gpu.Sink` and release any owned context in `Close()`.
3. Use `gpu.FuncSink` and leave unsupported callbacks nil.
4. Compare against `gpu.SoftwareBackend` and the software raster in a headless
   parity test. Software remains the pixel reference.
5. If it presents into a window, add a `selection.RendererOption` from its
   availability probe to the host's `RendererCandidates`, and add its name to
   `selection.SupportedRenderers` for that host.
6. On setup (attach/context) failure, fall back to the next automatic candidate
   (then software); a present/swap failure goes straight to software. A forced
   renderer must fail instead of switching.

See [Renderers](/guide/renderers).

## Next

- [Widget Plugins](/guide/plugins)
- [Hosts](/guide/hosts)
- [Renderers](/guide/renderers)
- [Raw kit and gpu](/guide/raw-kit)

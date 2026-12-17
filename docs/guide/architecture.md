# Architecture

> **Contributor reference.** This page documents implementation boundaries and
> extension points. To learn the library as an app developer, start with
> [Build a to-do app](/guide/first-app) and [How the pieces fit](/guide/how-it-fits).

Feature examples use `github.com/emad-elsaid/bui-go/ui/widgets`.

The tree is layered bottom-up. Each layer is usable without the one above it.

```
core        rects, strings, UTF-8 cursor, width, expressions, search
gpu         software raster, text, images, the Sink stream
  ↑ (kit also imports core)
kit         node tree, layout, input, drawing, host contracts
kit/anim    easing, springs, timelines and tween targets
  ↑
ui/core     shared options, events, motion, containers
  ↑
ui/*        widgets, views, editors, nodes, menus, screens, media
```

Application composition adds two independent bundles:

```
application
  ├─ kit/widgets/* (the ones it constructs)
  ├─ kit/host ──────────> kit/host/selection
  │           └─────────> x11 | wayland | wasm
   └─ ui ──> ui/core ──> kit ──> gpu
                 │       └────> core
   └─ ui/app ───────────> kit/host
```

`ui` exposes application lifecycle and shared `ui/core` helpers. Applications
import feature packages under `ui/*` separately.
`kit/host` is a wiring point, not a layer. Production `kit` imports no widget
plugin; `ui` packages import the plugins they build; `ui/app` imports `kit/host`,
while `ui/core` and `kit` import no platform host. The platform-free
`kit/host/selection` package holds the host and renderer policy shared by the
bundles and the platform hosts.

## `ui/core`

`ui/core` is the shared foundation every `ui` package imports:

- Option structs: `Opts`, `StackOpts`, `GridOpts`, `PanelOpts`, `TabsOpts`,
  `SidebarOpts`, `ScrollOpts`.
- Event helpers: `Handlers`, `On`, `Callbacks`, `Bind`, `Unbind`.
- Shared values: `Align` (`AlignLeft`, `AlignCenter`, `AlignRight`),
  `Color` (an alias of `kit.Color`), `Color3`.
- Motion metadata and mounting: `Motion`, `MotionOf`.
- The structural containers: `Column`, `Row`, `Box`, `Grid`, `Split`, `Panel`,
  `Tabs`, `SideTabs`, `Sidebar`, `ScrollView`.

Constructors build a `*kit.Node` with typed kit/widget constructors and apply
shared options with `Opts.Apply`.

### Motion targets

`ui/core` turns `Initial`, `Animate` and `Transition` into tracks for
`kit/anim`. A `*kit.Node` satisfies `anim.Target` through `AnimationValue`
and `SetAnimationValue`. Custom targets should use a comparable type, usually
a pointer, because the engine indexes active tracks by target and property.

The timeline and caller each hold a running motion. `ui/core` releases its
handle immediately. An application that needs playback controls can keep
the handle and release it later. The last release calls `ReleaseAnimation`
on targets implementing `anim.TargetLifecycle`, then runs the motion's
`Cleanup` callback. See [Animations](/guide/theming#animations).

### Calling the API

Basic control constructors take zero or one trailing option struct:

```go
widgets.Label("Name")
widgets.Label("Name", widgets.LabelOpts{Bold: true})
widgets.Button("Save", widgets.ButtonOpts{OnClick: save})
```

Containers take their children directly and offer a `With` form for options:

```go
ui.Column(widgets.Label("Name"), widgets.TextField("", "Cube"))
ui.ColumnWith(ui.StackOpts{Padding: 12}, children...)
ui.Panel("Settings", children...)
ui.PanelWith("Settings", ui.PanelOpts{OnToggle: toggled}, children...)
```

`Tabs`, `SideTabs`, `Sidebar`, `ScrollView` and `Split` take an optional
trailing options value the same way. `NewApp(title, children...)` builds an app
with the default size; `NewAppWith(title, size, opts, children...)` sets it.
Passing more than one options value panics.

### Feature packages

Widget implementations live in `ui/widgets`, `ui/views`, `ui/editors`,
`ui/nodes`, `ui/menus`, `ui/screen`, `ui/media`, `ui/templates` and
`ui/popover`. Import the packages whose constructors and option types you use;
the root `ui` package does not re-export them. Implementations depend on
`ui/core`, `kit`, and sometimes `ui/widgets`, never on the root `ui`.

A plugin package should import `ui/core`, not the application-facing root `ui`.

`ui/editors`, `ui/popover` and `ui/templates` also import `ui/widgets` for the
shared leaf option types (numbers, text fields, pickers). That is the accepted
layer: they depend on `ui/core` and `ui/widgets`, never on the root `ui`.

## Widget plugins

Leaf widgets are separate packages under `kit/widgets/*`:

| Package | Classes |
|---|---|
| `kit/widgets/controls` | `button`, `checkbox`, `toggle`, `decorator`, `radio` |
| `kit/widgets/text` | `text`, `search`, `hotkey`, multiline `textarea` |
| `kit/widgets/number` | `number`, `slider` |
| `kit/widgets/meter` | `progress`, `meter` |
| `kit/widgets/menus` | `dropdown`, `enum`, `popover`, `menubutton`, `menubar`, menus, pie menus |
| `kit/widgets/colorpicker` | colour picker popup, eyedropper, `swatch` |
| `kit/widgets/media` | `image`, `video` |
| `kit/widgets/panel` | panels, tabs, side tabs |
| `kit/widgets/lists` | list, tree, grid view |
| `kit/widgets/filebrowser` | file browser |
| `kit/widgets/nodeedit` | node editor, graph nodes |
| `kit/widgets/coloreditors` | color ramp, curves, normal ball, histogram |
| `kit/widgets/screen` | screens, areas, regions |

Leaf plugins import only the kernel. Composite widgets import the lower-level plugins they build: `filebrowser` imports `controls`, `text`, `panel` and `menus`; `colorpicker` imports `controls`, `text`, `number` and `menus`. The graph is acyclic; Go rejects cycles.

An application imports exactly the widget packages it constructs:

```go
import (
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/ui"
)
```

Structural layout containers remain in `kit`; panels, data views and editors
live in the widget packages above.

### The production boundary

The rule is one-way:

- The `kit` kernel package imports no `kit/widgets/*` package.
- `ui` and `ui/core` import the plugins they build.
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
- **Containers** — `kit.NewColumn`, `kit.NewSeparator` and `panel.NewPanel`.
- **Behaviors** — the kernel checks optional interfaces such as `kit.Measurer`,
  `kit.Drawer` and `kit.Presser` at the point of use.

`kit.Widget` requires `BaseWidget() *kit.Base`, provided by embedding `kit.Base`.
The tree holds pointers to that embedded state. `Node` is an alias for `Base`;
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

Widget constructors such as `controls.NewButton()` return concrete pointers.
`kit.InitBase(w)` is reserved for custom constructors and initializes the
embedded base; there is no initialization hook. APIs such as `Add`,
`NewContext` and `SetHeader` accept constructed widgets without initializing
them. Use `w.BaseWidget()` when an API requires `*kit.Node`.
`kit.Is[*controls.Button](n)` checks the Go type of the widget. `Node.Type()`
returns its descriptive metadata name.

## Host factory

`host.NewWindow` opens a window using the selected platform host. Apps can
provide their own constructor through `ui.AppOpts.NewWindow`.

The contracts are `kit.HostWindow` (toplevel, loop and query methods),
`kit.Host` (input, clipboard, cursor, timers) and `kit.Surface`
(`Size`/`Resize`/`Present`/`Close`). `kit.NewHeadlessSurface` implements
`Surface`; `kit.NoHost` and `kit.HostFuncs` cover headless and test hosts.

`kit/host` is the build-tagged bundle: Linux selects Wayland/X11,
`js/wasm` selects the canvas host, other platforms have no window host. Before
opening a window, the bundle asks `kit/host/selection` for the host plan and
calls the selected platform constructor. `BUI_HOST_DEBUG` (or either platform
debug variable) prints the resolved host and mode. See [Hosts](/guide/hosts).

## Host selection

`kit/host/selection` is the platform-free policy. It owns:

- **Names** — `auto`, `wayland`, `x11`/`xlib`, `wasm`/`browser`,
  `headless`/`none`; renderers `auto`, `vulkan`/`vk`, `gl`/`gles`/`egl`,
  `webgl`/`webgl2`, `software`/`cpu`/`raster`.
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

`gpu.Sink` is the primitive stream. `gpu.Presenter` provides `Sink()` and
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
3. Return `*X` from `NewX()`; call `kit.InitBase(w)` inside custom constructors.
4. Have the application import the package it constructs; expose higher-level
   constructors from a feature package when needed.
5. Keep `kit` free of the import.
6. Add a headless test (pixels, input) and, if it draws, a golden frame.

`ui/widgets/badge` is a worked example: it imports `ui/core` and `kit` and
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
2. Implement `gpu.Presenter` (`Sink`, `Close`) if it owns a context.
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

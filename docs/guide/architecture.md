# Architecture

The tree is layered bottom-up. Each layer is usable without the one above it.

```
core        rects, strings, UTF-8 cursor, width, expressions, search, undo
  ↑
gpu         software raster, text, images, the Sink stream
  ↑
kit         node tree, layout, input, drawing, window factory
  ↑
ui/core     shared options, events, motion, App, containers
  ↑
ui/*        widgets, views, editors, nodes, menus, screens, media
```

Application composition adds two independent bundles:

```
application
  ├─ kit/widgets/* (the ones it constructs)
  ├─ kit/host ──────────> kit/host/selection
  │           └─────────> x11 | wayland | wasm
  └─ ui ──> ui/core ──> kit ──> gpu ──> core
                └──────> kit/host
```

`ui` is a compatibility bundle over `ui/core` and the `ui/*` packages.
`kit/host` is a wiring point, not a layer. Production `kit` imports no widget
plugin; `ui` packages import the plugins they build; `ui/core` imports `kit/host` for
`App`, while `kit` itself imports no platform host. The platform-free
`kit/host/selection` package holds the host and renderer policy shared by the
bundles and the platform hosts.

## `ui/core`

`ui/core` is the shared foundation every `ui` package imports:

- Option structs: `Opts`, `StackOpts`, `GridOpts`, `PanelOpts`, `TabsOpts`,
  `SidebarOpts`, `ScrollOpts`.
- Event helpers: `Handlers`, `On`, `Callbacks`, `Bind`, `Unbind`.
- Shared values: `Ptr`, `Align` (`AlignLeft`, `AlignCenter`, `AlignRight`),
  `Color` (an alias of `kit.Color`), `Color3`.
- Motion metadata and mounting: `Motion`, `MotionOf`.
- The application host: `App`, `AppOpts`.
- The structural containers: `Column`, `Row`, `Box`, `Grid`, `Split`, `Panel`,
  `Tabs`, `SideTabs`, `Sidebar`, `ScrollView`.

Every constructor builds a `*kit.Node` through `core.NewNode`, which applies
`Opts`.

### The root `ui` bundle

Widget implementations live in `ui/widgets`, `ui/views`, `ui/editors`,
`ui/nodes`, `ui/menus`, `ui/screen`, `ui/media`, `ui/templates` and
`ui/popover`. The root `ui` package re-exports their constructors and option
types as aliases, so existing applications keep the same API while the
implementations depend on `ui/core`, `kit`, and (for shared leaf options)
`ui/widgets`, never on the root `ui`.

A plugin package should import `ui/core`, never the root `ui`: importing the
root bundle would pull every widget package back in.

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

Leaf plugins import only the kernel. Composite widgets import the lower-level plugins they build: `filebrowser` imports `controls`, `text`, `panel` and `menus`; `colorpicker` imports `controls`, `text`, `number` and `menus`. The graph is acyclic; Go rejects cycles.

An application imports exactly the widget packages it constructs:

```go
import (
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/ui"
)
```

Containers, lists, trees, grids and the node editor remain in the kernel or
in `kit/widgets/*` packages that composites import directly.

### The production boundary

The rule is one-way:

- The `kit` kernel package imports no `kit/widgets/*` package.
- `ui` and `ui/core` import the plugins they build.
- Applications, demos and `_test` packages import the plugin packages they
  construct.
- Inside `kit`, a widget behavior is found by capability, never by a pointer
  to a leaf class. `kit/widgets/*` may import `kit` and each other (acyclic); the
  kernel may not import them.

## Kernel API

`kit/kernel_api.go` is the generic surface a widget package uses. Nothing in it
names a leaf class.

- **Node and frame helpers** — `CancelPress`, `SameClass`, `Emit`, `Changed`,
  `Invalidate`, `NodeHasImage`, `NodeRect`, `AlphaOr`, `StateOf`,
  `FormatNumber`, `Snap`.
- **Editing** — `BeginEdit`, `EditKey`, `EditNext`, `RecordUndo`.
- **Drawing** — `Renderer.DrawNodeImage`, `Renderer.DrawNodeImageFit`.
- **Containers** — `ColumnClass`, `PanelClass`, `SeparatorClass`.
- **Callbacks** — optional function fields on `kit.Class` (`Measure`, `Arrange`,
  `Draw`, `DrawTree`, `Press`, `Drag`, `Release`, `Key`, `Wheel`, `Ime`,
  `DeleteSelection`, and so on). A class sets only the ones it needs; a nil
  field means the class does not implement it.

`kit.Class` is one struct: metadata (`Name`, `Overhang`, `Flags`, `Caps`,
`A11yRole`, `Cursor`, `DragCursor`, `AnimTime`, `DragGroup`) plus those callback
fields. `kit.Node` is the instance (state and children); `kit.NewNode(cls)`
builds it and calls `cls.Init` when set.

### Capabilities

`Class.Caps` is a `kit.Capability` bit set that tells the kernel what role a
class plays without naming it. Bits name kernel mechanisms only: `CapTextInput`, `CapTabStop`,
`CapMultilineInput`, `CapNoIme`, `CapPopupOwner`, `CapBorrowedBody`,
`CapCanvas`, `CapSplit` and `CapColumn`. Everything else is an optional
callback (`PopupPick`, `RowText`, `ForwardEvent`, ...) or a class flag (`ClsCollapsible`, `ClsUnclamped`).

Callbacks and capability bits answer different questions: `Caps` is what the
kernel must know before a node exists; the callbacks are what the class does. A
class with `CapTextInput`, for example, opens an edit on focus; one with
`CapPopupOwner` opens a popup.

### Typed constructors

There is no runtime class table. Each class is a package-level value with an
exported `*kit.Class` and a typed constructor (`kit.NewColumn()`,
`controls.NewButton()`, ...) that calls `kit.NewNode`. `Class.Name` and
`Node.Type()` are metadata only, never used for lookup.

## Host factory

`kit` opens windows without importing a platform package. A host bundle
registers two functions from `init`:

```go
kit.SetWindowFactory(func(title string, ctx *kit.Context, w, h int) (kit.HostWindow, error) {
	return newPlatformWindow(title, ctx, w, h)
})
kit.SetWindowSupported(func() bool { return platformDisplayAvailable() })
```

`kit.NewWindow(title, ctx, w, h)` calls the factory and returns `kit.ErrNoHost`
when none is registered. `kit.Supported()` combines the factory with its probe.

The contracts are `kit.HostWindow` (toplevel, loop and query methods),
`kit.Host` (input, clipboard, cursor, timers) and `kit.Surface`
(`Size`/`Resize`/`Present`/`Close`). `kit.NewHeadlessSurface` implements
`Surface`; `kit.NoHost` and `kit.HostFuncs` cover headless and test hosts.

`kit/host` is the build-tagged bundle: Linux installs the Wayland/X11 factory,
`js/wasm` installs the canvas factory, other platforms install nothing. Before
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

`gpu.Sink` is the primitive stream. `gpu.Backend` is `Sink()` plus
`Capabilities()`; `gpu.Presenter` adds `Close()`. `gpu.Raster.AttachSink`
switches a raster from pixels to stream emission, and `DetachSink` switches it
back.

Two Go-only extensions widen the stream without changing the raster API.
`Sink.Mesh` carries indexed triangles with per-vertex UVs and colors plus a
texture id, so a texture-capable backend draws the mesh rather than an
untextured triangle list. `TextRun.Glyphs()` exposes one coverage mask per
glyph at its actual pen phase; GL and Vulkan pack those masks with
`webgl.GlyphAtlas` and draw one quad per glyph, falling back to the whole-run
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

1. Create `kit/widgets/<name>` with a package-level `&kit.Class{...}` literal
   whose callback fields (`Measure`, `Draw`, ...) are the hooks it needs.
2. Set `Caps` for any kernel role, plus `A11yRole` when the widget is not
   decoration.
3. Export the `Class` value and `New<Name>()`, which returns
   `kit.NewNode(<Name>)`. There is no `init` and no registration.
4. Have the application import the package it constructs; if `ui` should expose
   it, import the package from the `ui` constructor.
5. Keep `kit` free of the import.
6. Add a headless test (pixels, input) and, if it draws, a golden frame.

`ui/widgets/badge` is a worked example: it imports `ui/core` and `kit` and
defines the `badge` class and its constructor. See
[Widget Plugins](/guide/plugins).

## Adding a host

1. Create a package under `kit/host/<platform>` with a type implementing
   `kit.HostWindow` (or at least `kit.Surface` for an embedded target).
2. Add a `selection.HostOption` to the matching bundle's `hostCandidates`, with
   an `Available` probe and a `Detail` for a miss.
3. Report renderers with `selection.RendererOption` values from the package,
   and add each supported name to `selection.SupportedRenderers` for that host.
4. Register `kit.SetWindowFactory` and `kit.SetWindowSupported` from `init`.
5. Put the platform behind a build tag and add the blank import to the matching
   `kit/host` bundle (`host_linux.go`, `host_js.go`, `host_stub.go`).
6. Keep `kit` free of the platform package. The host imports `kit`, not the
   reverse.
7. Add display-free unit tests for mapping and protocol helpers, and a `Live`
   test that skips without a display.

See [Hosts](/guide/hosts).

## Adding a renderer

1. Consume `gpu.Sink` in a new package under `gpu/backends/<name>`. Do not
   change `gpu.Raster`.
2. Implement `gpu.Backend` (`Sink`, `Capabilities`) and, if it owns a context,
   `gpu.Presenter` (`Close`).
3. Report only the primitives you actually consume; leave unsupported
   callbacks nil and set the corresponding `Capabilities` field false.
4. Compare against `gpu.SoftwareSink` and the software raster in a headless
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

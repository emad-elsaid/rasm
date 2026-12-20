# Architecture

bui-go is an independent pure-Go UI engine derived from BUI and Blender.
Current Go contracts, interaction tests and software raster output define its behavior.
The [original port record](docs/history/port.md) is historical; no external checkout or synchronization is required.

## Start here

- Applications: `kit/app` owns the window lifecycle. Compose concrete `kit/widgets/*` values.
- Extensions: embed `kit.Base`, bind components with `kit.InitBase`, and implement the capabilities you need.
- Ownership: roots and headers must be detached before mounting. Each context drives its own `anim.Player` and wakes only its host. External loop drivers defer `App.Close` until after the loop returns.
- Engine integrations: use `kit.Context`, `kit.Host`, `kit.Renderer` and `gpu.Sink` directly.
- Text interaction: each `kit.Context` routes input and painting to its private `textInteraction`. It owns selection controls, edit commands, clipboard access and IME synchronization. Editors own text and geometry; hosts provide platform services.
- Attachments: `kit.ImageClipboard` is an optional host capability. `Context.DropFiles` routes local paths from the hit widget to ancestor `FileDropHandler` implementations.
- Streaming: the [chat example](docs/guide/chat.md) owns message data and passes immutable text through a bounded channel. Only the UI loop updates the virtual list and its visible documents.
- Android: `kit/host/android` runs `App.Run` inside an ARM64 NativeActivity. The [demo](experiments/android/README.md) packages the experimental bootstrap.
- [External renderers](docs/guide/external-renderers.md): `kit/widgets/viewport` manages the target, clipping and device lifetime. Renderers borrow native commands and own intermediate resources. BUI owns submission and composition.
- [Frame order and state ownership](docs/guide/architecture.md#frame-order-and-state-ownership) · [Testing](docs/guide/testing.md) · [Contributing](docs/guide/contributing.md)

Application widgets and built-ins use the same extension model. Implement drawing, input and lifecycle methods on the widget itself. Shared implementations may embed `kit.Base` for the widget. `TestWidgetStructure` checks that `BaseWidget` comes from `kit.Base`, rejects new widget-package interfaces that take their own widget as a delegate argument, and forbids a separate `kit/widgets/custom` package. Widgets implementing `Frame()` receive an update after layout on first display, resize and explicit `RequestFrame` calls.

## Package map

Mirrors each package's `doc.go`; `internal/architecture` enforces the import rules.

| Package | Domain | Imports allowed |
| --- | --- | --- |
| `internal/orderedjson` | Ordered JSON parser shared by themes and screen layouts; first-match duplicate lookup. | no module package |
| `core` | Blender's blenlib subset: rects, string search and cursor stepping, wcwidth, expression evaluator. | no module package |
| `internal/colorfield` | Transparency palette, HSV conversion and wheel coordinates shared by rasterizers and controls. | no module package |
| `gpu` | Raster drawing, text engine and the Sink primitive stream. Attaching a sink releases the CPU frame. | gpu/internal/software, internal/colorfield |
| `gpu/internal/software` | Lazy CPU pixel storage and previous-frame damage tiles, shared by direct and streamed software rendering. | none |
| `gpu/imbuf` | Image decoding and scaling (PNG, JPEG, GIF, WebP, QOI, SVG and more) into gpu pixmaps. | gpu only |
| `gpu/backends/internal/dl` | Run-time shared-library loading for the GPU backends, without cgo. | no module package |
| `gpu/backends/internal/frame` | Shared frame builder, texture atlas, caches and native target lifetime through UI submission. | gpu only |
| `gpu/backends/gl` | Linux OpenGL rendering and EGL presentation. | gpu, gpu/backends/internal/dl and frame |
| `gpu/backends/vulkan` | Vulkan rendering, swapchains and DMA-BUF presentation. | gpu, gpu/backends/internal/dl and frame |
| `gpu/backends/webgl` | Browser WebGL rendering and canvas presentation. | gpu and gpu/backends/internal/frame |
| `gpu/backends/metal` | macOS Metal renderer with retained BGRA target, drawable presentation and offscreen readback. | gpu and gpu/backends/internal/frame |
| `gpu/backends/d3d11` | Windows Direct3D 11 renderer with retained BGRA target, DXGI presentation and offscreen readback. | gpu and gpu/backends/internal/frame |
| `kit` | The UI kernel: Context, node tree, layout primitives, input, render and host seams. | core, gpu, gpu/imbuf, kit/anim, kit/theme, kit/icons, internal/colorfield, internal/orderedjson and its internal cache/registry packages; never widgets, hosts or app |
| `kit/anim` | Easing, springs and motion clocks driving animated values. | core only |
| `kit/theme` | Theme data, presets, color parsing and key aliases. | no module package |
| `kit/icons` | The icon set: vector and SVG data with their rasterization. | gpu only |
| `kit/shell` | [Desktop integration](docs/guide/hosts.md#desktop-shell): tray events scheduled on the owning host, notifications, progress and recent files. | kit and kit/internal/desktop |
| `kit/internal/desktop` | Shared progress states, Linux session bus calls and per-window KDE job views. | no module package |
| `kit/a11y` | Accessibility tree built from a kit node tree. | kit only |
| `kit/host` | Window host selection: picks the Win32, X11, Wayland, Cocoa, Android or wasm host for the platform. | kit and the kit/host sub-packages; never app |
| `kit/host/android` | One ARM64 NativeActivity, ordered input, soft keyboard and software presentation. Android's looper owns native views and buffers; the Go UI loop owns the context. | kit, gpu and kit/host/selection |
| `kit/host/win32` | Thread-owned Win32 windows with one message loop per UI thread, Direct3D 11 and GDI fallback. | gpu, gpu/backends/d3d11, kit, kit/internal/desktop and kit/host helpers; never app |
| `kit/host/cocoa` | Main-thread AppKit host with a Metal layer and Core Graphics fallback. | gpu, gpu/backends/metal, kit, kit/internal/desktop and kit/host helpers; never app |
| `kit/host/hostutil` | Policy shared by the window hosts: clipboard and cursor shape mapping. | kit only |
| `kit/host/selection` | Host and renderer names, overrides, availability and selection plans. | no module package |
| `kit/host/wasm` | Browser window host over syscall/js and a canvas. | gpu, gpu/backends/webgl, kit and kit/host/hostutil |
| `kit/host/x11` | Pure-Go X11 window host over xgb. | gpu, gpu/backends, kit, kit/internal/desktop and kit/host helpers; never app |
| `kit/host/wayland` | Pure-Go native Wayland window host. | gpu, gpu/backends, kit, kit/internal/desktop and kit/host helpers; never app |
| `kit/host/internal/livelock` | Serializes live-window tests across test binaries. | no module package |
| `kit/widgets/*` | Concrete widgets, constructors, options and behavior. | kit, internal/colorfield and other widget packages; no app or host |
| `kit/widgets/table` | Typed columns, sorting, filtering and resizing over shared row layout and scrolling. | kit and kit/widgets/internal/rowview |
| `kit/widgets/timeline` | Track layout, child clipping, time navigation and transactional event edits. Applications own clip sources and playback. | kit |
| `kit/widgets/zoomview` | Camera, guides, selection and measurement around an ordinary child. | kit |
| `kit/app` | Application lifecycle, window and service wiring. | kit, gpu, host, accessibility and widgets |
| `kit/coretest` | Virtual-time interaction recording and replay. | kit, gpu |
| `kit/inspector` | Window-scoped developer tools, target overlays, UI diagnostics and opt-in HTTP tracing. | kit, kit/a11y and widgets |
| `kit/internal/imagecache` | Image processing helpers. | gpu/imbuf |
| `kit/internal/themeregistry` | Ordered named definitions. | no module package |
| `cmd/internal/demoutil` | Helpers shared by the demo commands. | gpu and kit |
| `docs/examples/example` | Harness that runs and renders the documentation examples. | kit, kit/widgets/*, kit/host and kit/app |

**Boundary enforcement.** `internal/architecture` checks native and wasm dependencies: `core`/`gpu` independence, `kit` never importing widgets, hosts or app, `kit/app` never importing cmd, and components never importing the runtime. Intra-widget imports and host-to-host helper imports are intentionally permissive (the compiler prevents cycles); the table documents intended layering, not an exhaustive allowlist.

**Plugin contract.** Each `kit/widgets/<name>` package defines one widget and its `New` constructor in `widget.go`. Pass required inputs, then a single `Opt` value from `opt.go` if configurable, then any variadic children. The result is a concrete pointer. `TestWidgetStructure` checks this contract and requires `widget_test.go`. Shared implementations live under `kit/widgets/internal`. Constructors bind embedded components explicitly, e.g. `kit.InitBase(w, &w.Caption, &w.LeadingIcon)`. Widgets without components call `kit.InitBase(w)`. A plugin imports the kernel and the lower-level widget packages it composes. Apps import the feature packages they use. Widget names are metadata, never used for lookup.

# Architecture

Rasm is an independent pure-Go UI engine derived from BUI and Blender.
Current Go contracts, interaction tests and software raster output define its behavior.
The [original port record](docs/history/port.md) is historical; no external checkout or synchronization is required.

## Architecture goals

- Adding a rendering backend requires zero changes to applications, examples, widgets, or existing host implementations.

## Start here

- Input handlers receive `*input.Event`. The `input` package owns key names, shortcuts, modifiers, cursor shapes and gesture phases.
- `events.go` defines the built-in event payloads and routing keys. For events sent to `Base.On` and `Context.On`, `N` is the source widget's base.
- Text fields use `text.Editor` for live edits, selection, local history and masking. `Context.History` groups committed edits across widgets.
- `Context.Free` ends input and discards history once. Accessibility and cleanup hooks run before the caller can remount the detached root and header.
- A composite can implement `ChildUndo` to capture a restore function for a child’s scalar or text edit. Each interaction gets a separate model snapshot, even when a popup borrows the child. Returning `nil` uses the child’s own value and normal undo grouping.
- At input completion, `ChildRedo(child *Base) func()` optionally captures the after-state instead of `ChildUndo`. A composite can keep that snapshot current without changing its undo baseline.
- `CoalesceChildText(*Base) bool` lets a composite reuse a child snapshot when a rewrite or later drag step still targets the same item. This query must not mutate the tree or history.
- `Context.Clipboard` reads from the current host and keeps a local text fallback. `PasteText` distinguishes an empty selection replacement from unavailable data and rejects reads that lose focus. `Context.Popups` owns popup lifetime and input capture. A capturing popup keeps the underlying focus and can dismiss itself without consuming a key.
- `colors` converts and blends colors. `Renderer.Shape` builds a rounded `gpu.WidgetBase` from a palette. `Renderer.Box` draws it directly. Control-specific painting belongs to the widget that owns the style.
- `widgets/menu` owns popup fades and anchor-based reveals. `widgets/tooltip` paints the background for hover and drag hints. Both compose `Renderer.ShadowRect` and `Renderer.Box`.

- Applications: create one `app.App` per process. It owns the event loop, window factory, caches and GPU resources. Each `app.Window` mounts one caller-supplied root widget directly in its context. `App.Close` releases windows before caches and the GPU.
- Caches: `rasm.Cache[T](ctx)` returns one zero-initialized `*T` per application on its UI goroutine. Standalone contexts have private storage. A nil context gets a temporary value. The defining package owns keys, bounds and invalidation. Closing a window drops its image subscriptions; `SetImageCache` borrows an explicit override.
- Images: `ImageCache` keeps up to 256 idle sources plus active playback, loads and subscriptions across windows. Repainting protects covered fits, including replacement pixels, until the region finishes drawing. `Stats().Sources` counts source records separately from decoded pixel bytes. Idle playback buffers share the pixel budget with decoded fits. The pixel store retains sizing metadata while any fit is pending or resident. `Clear` retains pending requests. For each fit the first success from the newest successful refresh wins. A failed replacement leaves the previous pixels available for display while the next lookup retries. Publishing pixels queues repaint damage for views waiting on that fit or displaying its previous pixels. A draw tracks its deferred request through header probes and retries lookup once if publication changes the required fit to one that is missing. Draws interrupted by `Clear` retry sizing and lookup or queue a repaint. `Exit` cancels outstanding readbacks and discards pending playback and subscriptions. Failed filesystem probes and decodes release the failed snapshot so the next request can reopen it.
- Windows: `rasm.HostWindow` combines context services, presentation and event dispatch. `rasm.WindowControls` adds optional title and window manager operations. The shell checks for progress support independently.
- Linux windows: the application's `host.Options.WindowFactory()` shares a Wayland display or X11 loop across its windows.
- Style: each context owns its palette, text settings, scale and layout epoch. `Context.ApplyTheme` takes a snapshot. Reloading a definition never wakes a window.
- Geometry: `Measure` and `Natural` return `float32` sizes. `Arrange` stores exact `Rect` bounds in `Base.LayoutRect` for child placement. It snaps both edges to derive `X`, `Y`, `W` and `H` for drawing and hit testing. `image.Rectangle` describes those discrete bounds, clipping and damage.
- Root scrolling: `Arrange` can call `rasm.AllowScrollTranslation` when moving the widget vertically moves every child by the same amount without other work. `Context.Layout` reuses placement only for a clean, fully eligible tree. It translates bounds, queues configure events and damages the scrolling band.
- Child layout: Flex owns linear and wrapping layout. Containers embed `flex.Flex`. Composite controls keep `flex.Layout` private and delegate `Measure`, `Arrange` and `Detached`. Use `flex.Measure` and `flex.Arrange` for groups of existing children. Frame and Canvas own pack, grid and place rules through `frame.Layout`. Area owns region settings. Removing a child clears its parent’s rules.
- Width-dependent layout: `Base.Reflow` requests another measurement after placement. `Context.Layout` runs up to four passes and retains pending work for the next layout. `Context.Reflowing` identifies retries so a viewport can reuse its scrollbar decision at unchanged bounds.
- Extensions: embed `rasm.Base` and bind the concrete owner and all components in one `rasm.InitBase` call. `Widget.Init()` initializes a literal at its final address. Widgets embedding `column.Column` implement `Init()` with `w.Column.InitFor(w, parts...)` so the outer widget owns dispatch.
- Redraw: `Base.Redraw` invalidates layout for the live subtree and its ancestors and damages the subtree's drawing reach. `Context.Redraw` covers every window layer and calls `MeasureReset`. Both call the optional `InvalidateContent()` on widgets that cache rendered content. `Base.Invalidate` only requests paint.
- Damage: `DrawTree` controls paint order and can draw children outside the widget. Viewports that implement `ViewportDamage()` clip children to their bounds and report changes such as a moving scrollbar thumb after layout settles. Explicit `Geom.Clip` rectangles bound damage for the widget and its descendants. A clip change also damages the previous coverage.
- Button declares its permanent text caption as a fixed child. Split declares an enclosing widget's pane fields and manages standalone panes and the optional divider through a private `ChildList`. `SetResizable` applies immediately; layout applies direct `Resizable` edits. Removing the divider cancels a drag and restores the drag-start ratio. A double-click restores the initial ratio.
- Swatch opens a fresh ColorPicker on activation. Its two inline HSV controls share the picker's color state. Only the optional alpha slider enters the picker's `ChildList`. The popup stack releases the picker on dismissal, including its active eyedropper.
- Identity: custom event kinds, accessibility nodes and pixmap frames use comparable keys. Compare them with `==`. They need no registry or process-wide sequence.
- Shared data: `internal/architecture` rejects named package variables in library Go files, including generated and platform-specific files. Use constants or functions that return values.
- Timing: UI and media deadlines use `time.Time` from `time.Now` to preserve monotonic readings. `Context.Now` follows the virtual host during replay. Media stays on real time. `Context` owns one host timer and preserves remaining frame and long-press delays across clock changes. Intervals use `time.Duration`.
- EGL: overlapping clients of a native display must use the same `gpu.Runtime`. Its final lease terminates the display.
- Rendering: `gpu/backends.Drivers()` lists built-in drivers in preference order. `host/selection` filters them by the presentation interfaces in `gpu`. Hosts supply native resources. Drivers probe, initialize and close their own backends.
- Rounded boxes: Vulkan and capable GLES 3 contexts use `FuncSink.RoundedRectFunc` to pack each eligible `RoundRect` or `WidgetBase` into a 96-byte instance. The GPU expands adjacent boxes with the same clip into one draw in paint order, even across style changes. High-precision GLES 2 uses non-instanced quads. Unfilled borders, checkerboards, oversized shapes and sinks without the callback use tessellated geometry.
- Native resources: X11 closes its private Xlib display after the attached surface. Metal and Direct3D backends hold their libraries until teardown. Each Cocoa display link owns its frame callback.
- Native dispatch: Cocoa views retain window callbacks until close. Win32 subclasses pin each window until native destruction. New owners can join a live loop through native windows. Each Windows tray owns its class and DLL references.
- Android: the UI thread owns an `android.Activity` across NativeActivity recreation. The bootstrap initializes a pthread key once and installs the bridge in each NativeActivity instance. The initial Go stack carries the bridge and a mailbox for synchronous Vulkan calls on a dedicated native thread.
- X11 connections: each window handles unknown extension errors on its own connection so a disconnected monitor completes pending RandR requests without changing XGB's process-wide decoder tables.
- Ownership: roots and headers must be detached before mounting. Each context drives its own `anim.Player` and wakes only its host. `Base.AnimationPlayer()` follows the widget's clock while `Player.For` stays on the supplied player. Context and detached players resolve embedded bases to concrete widgets. Mounting transfers all detached clocks before dispatching interrupts. External loop drivers defer `App.Close` until after the loop returns.
- Press tracking: the context delivers captured motion after raw callbacks. Checkboxes sweep the segment between samples. Panels sweep vertically from the original press.
- Interaction motion: `DrawTree` scopes paint tracks to each `Base`. `Context` samples its animation clock once per frame and damages only active widgets. Paint tracks never write model values or invalidate measurement. Layout transitions use `AnimBegin` when size changes.
- Engine integrations: use `rasm.Context`, `rasm.Host`, `rasm.Renderer` and `gpu.Sink` directly.
- Mesh textures: callers own `*gpu.Texture` pixels and lend them to drawing and command replay. Backends own uploaded copies and use weak keys to avoid retaining CPU pixels.
- Text resources: renderers share the application's `text.Resources` registry unless overridden by `SetTextResources`. `MeasureText` caches widths without retaining a drawable run. `Layout` returns a shared run with lazy editing geometry and raster masks. `PrepareText` also prepares the mask.
- Text layout: UTF-8 byte indices identify storage positions. Grapheme boundaries constrain edits. Shaping maps logical clusters to positioned glyph IDs in visual order. Native glyph atlases cache shaped outlines by face, glyph ID and pen phase. Joined ink shares a mask to preserve coverage. Shadows, contextual fragments and color glyphs keep whole-run masks or premultiplied images.
- Wrapped text: `Run.WrapEnd` fits a line from its first displayed grapheme. `Run.Line` retains paragraph embedding levels across soft breaks for glyphs and underlines. Static text uses backend advances when available. Switching metric sources invalidates layout. Command buffers use local fonts and retain contextual LCD runs for software replay. `Renderer.TextDirection` scopes drawing and IME geometry to the base direction. Textarea tracks soft-break affinity and reindexes affected paragraphs, rebuilding when wrap metrics or scrollbar allocation change.
- Styled text: the first character of a grapheme determines its style. `LayoutFragment` shapes directional ranges with neighboring text for joining. Documents retain contextual positions; `Run.Drawable` charges their rasterized copies to the resource cache.
- Captions: controls supply content and appearance to decorative `text.Text` children. Arrange them before painting. Custom tree drawers paint the child inside their clip and exclude it from further traversal. Scrolling collections recycle visible captions. The owner exposes accessible names and actions.
- `widgets/text` owns unpadded static text, wrapping, fitted captions, alignment, ellipses, icon placement and shortcut underlines. It uses `rasm.DrawTextAt` for baseline painting.
- Child order: `Widget.ChildCount` and `Widget.Child` define a dense, read-only view. `Base` dispatches traversal to the concrete owner, even through an embedded layout. `InitWidget` calls `Init()` only on unbound widgets. `InitBase` links fixed fields at their final addresses.
- Child mutation: ordinary containers embed `rasm.Container` and bind `w.Container.Component()` in `InitBase`. A named field keeps those methods private. Mixed owners bind `w.Container.Mixed()` and include `Members()` in their child methods for movable content alongside fixed fields. A private `ChildList` controls membership for model-owned rows. Insertion validates that view before detaching a candidate. `ChildList.Replace` fills the slot before motion cleanup. Detachment captures motion owners before cleanup callbacks can change the tree.
- `PopupStack` temporarily redirects a borrowed body's parent while preserving its slot and layout rules. Indexed reads include the slot. `Children` and `ChildBases` follow active parent links, so only the popup lays out and draws the body. Dismissal restores the parent before freeing the popup.
- `Context` mounts one passive `HoverLayer` from a `HoverProvider`. Its `Parent()` is the provider's node, but the layer is outside the child list, so it shares the window's resources, layout and frame callbacks without joining normal hit testing. The context draws it above popups and frees it on dismissal.
- `widgets/tooltip` owns timing, placement, padding and the background. It borrows a detached widget for each hover. `tooltip.Text` supplies a wrapping `widgets/text` caption. Widgets embed `tooltip.Support` to opt in. Accessibility reads `AccessibleDescription`; inspector uses `tooltip.Of`.
- Frame failures: `Sink.EndFrame` propagates submission errors through `Context.Render`. Manual `RenderNow` and `Present` return errors directly. Hosts report automatic fallback through `Context.OnRenderError` and return terminal loop errors from `Run` and `RunFor`.
- Partial frames: Vulkan derives update bounds from draw scissors. Wayland tracks damage per DMA-BUF image and adds missed regions at frame start, after recording new damage.
- Text interaction: `Context.IME` synchronizes the focused editor with the host. `Context.Clipboard` handles clipboard access. `widgets/textfield` and `widgets/textarea` supply a `TouchOverlayProvider`. The context arranges the overlay before frame callbacks and routes touch through ordinary grab, hover and event handlers. Widgets use `Context.TakeFocus` to commit the previous edit. `Context.PreservesFocus` identifies layers where pointer input leaves keyboard focus with the editor. `GrabHitAt` confines drag gestures to the captured layer while `HitAt` still sees the underlying editor. Masking the focused field dismisses the overlay and cancels pending touch actions immediately.
- Selection controls: `widgets/selectionhandles` reads `text.Composition` after the editor paints, positions the endpoints and delegates drags back to the editor. `widgets/selectionmenu` composes buttons and shares editing actions with desktop context menus. `PopupStack` keeps editor focus and routes keys to popups owned by the touch overlay or opened on the focused editor by a context click. Editor shortcuts dismiss the context menu and reach the editor. Other programmatic popups opt into key capture through `CaptureKeys`.
- Attachments: `rasm.ImageClipboard` is an optional host capability. `Context.DropFiles` routes local paths from the hit widget to ancestor `FileDropHandler` implementations.
- Streaming: the [chat example](docs/guide/chat.md) owns message data and passes immutable text through a bounded channel. Only the UI loop updates the virtual list and its visible documents.
- Android: `host/android` runs `App.Run` inside an ARM64 NativeActivity. The [demo](cmd/androiddemo/README.md) uses `host/android/export` to package the bootstrap.
- [External renderers](docs/guide/external-renderers.md): `widgets/viewport` manages the target, clipping and device lifetime. Renderers borrow native commands and own intermediate resources. Rasm owns submission and composition.
- [Frame order and state ownership](docs/guide/architecture.md#frame-order-and-state-ownership) · [Testing](docs/guide/testing.md) · [Contributing](docs/guide/contributing.md)

Application widgets and built-ins use the same extension model. Implement drawing, input and lifecycle methods on the widget itself. Shared implementations may embed `rasm.Base` for the widget. `TestBase_BaseWidget` checks that `BaseWidget` comes from `rasm.Base`, rejects new widget-package interfaces that take their own widget as a delegate argument, and forbids a separate `widgets/custom` package. Widgets implementing `Frame()` receive an update after layout on first display, resize and explicit `RequestFrame` calls.

Each context tracks the earliest delayed frame by reference. Requests can only advance a deadline. Expiry or removal of the earliest listener triggers a rescan. A detached subtree retains the remaining delay from its virtual clock until mounted again. Frame callbacks follow a tree-order snapshot and check ownership before dispatch. Modal tools handle input only, but their popups receive frames. Borrowed bodies keep their owner's slot in the snapshot unless only the popup receives frames.

## Package map

`TestFunctionLayout` restricts production structs that embed `rasm.Base` to `widgets/`, `docs/examples/` and `cmd/`. The kernel owns `Base`, `Binding` and the `Component` contract. `InitBase` calls `AttachTo` on each supplied component. Controls own their values, choices, scroll positions and active edit buffers. `widgets/textfield` handles single-line input, including keys and composition for inline renames. Lists, trees and tables share `internal/rows.Viewport` for row layout, selection and scrolling. Lists and trees embed `rows.Editable` to add renaming and marks. Each widget owns its data and row drawing.

Mirrors each package's `doc.go`; `internal/architecture` enforces the import rules.

| Package | Domain | Imports allowed |
| --- | --- | --- |
| `internal/orderedjson` | Ordered JSON parser shared by themes and screen layouts; first-match duplicate lookup. | no module package |
| `internal/scalar` | Generic range clamping, rounding and boolean conversions. | no module package |
| `internal/scope` | Rec. 709 sampling and density plots for waveform monitors and vectorscopes. | rasm, gpu |
| `internal/expr` | Expression parsing and evaluation for numeric inputs. | internal/scalar |
| `internal/scrollphysics` | Touch velocity estimation and single-axis spline flings. | no module package |
| `internal/colorfield` | Transparency palette, HSV conversion and wheel coordinates shared by rasterizers and controls. | no module package |
| `text` | Font registration, discovery, shaping, layout, glyph rasterization, bounded caches, editing and Unicode navigation. | input, internal/scalar |
| `gpu` | Raster drawing, text compositing and the Sink primitive stream. Attaching a sink releases the CPU frame. | text, gpu/internal/software, gpu/internal/egl, internal/colorfield, internal/scalar |
| `gpu/internal/egl` | EGL can return the same process-wide display handle to shaders and GL backends. Only its last user may terminate it. | none |
| `gpu/internal/software` | Lazy CPU pixel storage and previous-frame damage tiles, shared by direct and streamed software rendering. | none |
| `gpu/imbuf` | Pixel buffers, scaling and caller-owned `Decoders` with Go's `image` registry as the still-image fallback. Each `ImageCache` owns its selection. | gpu, internal/scalar |
| `gpu/imbuf/<format>` | Application-selected animation, vector and specialized raster decoders; `all` also imports standard raster formats. | gpu/imbuf and shared codec helpers |
| `gpu/backends/internal/dl` | Run-time shared-library loading for the GPU backends, without cgo. | no module package |
| `gpu/backends/internal/frame` | Shared frame builder, texture atlas, caches and native target lifetime through UI submission. | gpu and text |
| `gpu/backends/internal/parity` | Test-only scenes and pixel measurements for independent GL and Vulkan comparisons against software. | gpu |
| `gpu/backends` | Built-in renderer discovery without device initialization. | gpu and concrete backend packages |
| `gpu/backends/gl` | Linux OpenGL rendering and EGL presentation. | gpu, gpu/internal/egl, gpu/backends/internal/dl and frame |
| `gpu/backends/vulkan` | Vulkan rendering, swapchains and DMA-BUF presentation. | gpu, gpu/backends/internal/dl and frame |
| `gpu/backends/webgl` | Browser WebGL rendering and canvas presentation. | gpu and gpu/backends/internal/frame |
| `gpu/backends/metal` | macOS Metal renderer with retained BGRA target, drawable presentation and offscreen readback. | gpu and gpu/backends/internal/frame |
| `gpu/backends/d3d11` | Windows Direct3D 11 renderer with retained BGRA target, DXGI presentation and offscreen readback. | gpu and gpu/backends/internal/frame |
| `rasm` | The UI kernel: Context, node tree, layout primitives, input, render and host seams. | a11y, colors, internal/scalar, gpu, gpu/imbuf, anim, theme, icons, internal/colorfield, internal/scrollphysics, text and internal/imagecache; never widgets, hosts or app |
| `colors` | Straight-alpha RGBA values, conversions and blending. | internal/colorfield, internal/scalar |
| `anim` | Numeric setters, keyframes, easing, splines, physics and playback clocks. | internal/scalar |
| `theme` | Theme data, presets, key aliases, ordered definitions and named registries. | internal/colorfield, internal/scalar and internal/orderedjson |
| `icons` | Independently linkable artwork rasterized at the requested size and tint. `go generate ./icons` rebuilds SVG definitions and a test-only list. | gpu only |
| `shell` | [Desktop integration](docs/guide/hosts.md#desktop-shell): each `Session` owns application identity, tray callbacks and in-memory history. Hosts schedule tray events and windows handle progress. | rasm, internal/scalar and internal/desktop |
| `internal/desktop` | Shared progress states, Linux session bus calls and per-window KDE job views. | no module package |
| `internal/rename` | Platform-specific file moves that refuse to overwrite an existing path. | no module package |
| `widgets/hsvcontrol` | Edits a shared HSV color with a wheel, square, hue strip or value strip. | rasm, input, colors, internal/colorfield, internal/scalar |
| `widgets/flex` | Owns child sizing, animated growth, wrapping, alignment and placement. Row, Column, Box and Split configure this layout. | rasm, anim |
| `widgets/column` | Vertical Flex defaults. | rasm, widgets/flex |
| `widgets/number` | Numeric editing and scrubbing. One group owns the linked fields; each drag tracks its own participants. | rasm, a11y, input, internal/scalar, internal/expr, text, widgets/text, widgets/textfield and widgets/tooltip |
| `widgets/filelist` | Directory listing, selection, places and file operations. | rasm, input, colors, icons, internal/scalar, internal/rename, text, widgets/text and widgets/textfield |
| `a11y` | Roles, nodes, subtree links, reader actions and per-context publication. `rasm.Base` implements `a11y.Source` and `rasm.Context` implements `a11y.Context`. | input, text |
| `host` | Window host selection: picks the Win32, X11, Wayland, Cocoa, Android or wasm host for the platform. | rasm and the host sub-packages; never app |
| `host/android` | One ARM64 NativeActivity, ordered input and soft keyboard. The Go UI loop borrows the native window for direct presentation and repaints each acquired image in full. Android's looper owns native views, waits for borrowed frames on surface loss and posts RGBA buffers for readback or software. | rasm, gpu and host/selection |
| `host/win32` | Thread-owned Win32 windows with one message loop per UI thread, native presentation and GDI blits. | gpu, rasm, internal/desktop and host helpers; never app |
| `host/cocoa` | Main-thread AppKit host with a rendering layer and Core Graphics fallback. | gpu, rasm, text, internal/desktop and host helpers; never app |
| `host/internal/hostutil` | Policy shared by the window hosts: clipboard and cursor shape mapping. | rasm only |
| `host/selection` | Host and renderer names, per-window requests, environment defaults, availability and selection plans. | gpu and gpu/backends |
| `host/wasm` | Browser window host over syscall/js and a canvas. | gpu, rasm and host helpers |
| `host/x11` | Pure-Go X11 window host over xgb. | gpu, rasm, internal/desktop and host helpers; never app |
| `host/wayland` | Pure-Go native Wayland window host with shared memory and optional DMA-BUF presentation. | gpu, rasm, internal/desktop and host helpers; never app |
| `host/internal/livelock` | Serializes live-window tests across test binaries. | no module package |
| `widgets/*` | Concrete widgets, properties and behavior. | rasm, a11y, input, colors, internal/scalar, gpu, gpu/imbuf, anim, theme, icons, internal/colorfield and other widget packages; numeric inputs use internal/expr, text editors use text, video scopes use internal/scope and screen uses internal/orderedjson; no app or host |
| `internal/rows` | Shared viewport and editing components bound to the owning widget’s Base. | rasm, a11y, colors, icons, input, internal/scalar, text, theme, widgets/text and widgets/textfield |
| `widgets/table` | Typed columns, sorting, filtering and resizing over shared row layout and scrolling. | rasm, a11y, colors, input, internal/scalar and internal/rows |
| `widgets/timeline` | Track layout, child clipping, time navigation and transactional event edits. Applications own clip sources and playback. | rasm, a11y |
| `widgets/video` | Player, MP4 demuxing, H.264 decoding and playback timing. | rasm, a11y, internal/scalar, gpu, gpu/imbuf and widgets/image |
| `widgets/zoomview` | Camera, guides, selection and measurement around an ordinary child. | rasm, a11y and internal/scalar |
| `app` | Application lifecycle, window and service wiring. | rasm, gpu, host, theme, accessibility and widgets |
| `coretest` | Virtual-time interaction recording and replay. | rasm, a11y, gpu |
| `inspector` | Window-scoped developer tools, target overlays, UI diagnostics and opt-in HTTP tracing. | rasm, colors, internal/scalar, a11y, icons and widgets |
| `internal/imagecache` | Image processing helpers. | gpu/imbuf |
| `cmd/internal/demoutil` | Helpers shared by the demo commands. | internal/scalar, gpu and rasm |
| `docs/examples/example` | Harness that runs and renders the documentation examples. | rasm, widgets/*, host and app |

**Boundary enforcement.** `internal/architecture` checks direct imports and the transitive production dependencies of the kernel, widgets, app and Hello on native, Android, WASM, macOS and Windows. Keep optional capabilities in their owning packages. Adding an external dependency to a widget requires an explicit scope in `lightweight`; importing it through a helper still counts. Applications select [image decoders](docs/guide/media.md) themselves.

**Plugin contract.** Each `widgets/<name>` package defines one widget and its pointer method `Init()` in `widget.go`. Fill in the widget's fields before initialization. Keep its address stable afterward. `rasm.Init(&w)` calls `w.Init()` and returns the same pointer for use in expressions. `TestBase_BaseWidget` checks owner identity, initialization, component binding, traversal and sample coverage. Concrete widgets own shared behavior. Screen owns the tile graph; Area manages its regions. Filelist owns directory state and operations. Its `FBPlaces` store manages shortcuts and atomic bookmark saves independently of directory navigation. Filebrowser owns controls, layout, completion and overwrite decisions. Menu owns fuzzy ranking and recent searches. Numeric and row controls select interaction and paint policies independently of accessibility roles. Bind embedded components explicitly, e.g. `rasm.InitBase(w, &w.Field)` for numeric fields. Widgets without components call `rasm.InitBase(w)`. A plugin imports the kernel and the lower-level widget packages it composes. Apps import the feature packages they use. Widget names are metadata, never used for lookup.

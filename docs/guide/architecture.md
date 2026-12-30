# Architecture

Dependencies point from app wiring to widgets and the kernel:

```text
app       → host, a11y, widget packages, rasm
widgets/* → rasm, a11y, other widget packages
rasm      → a11y, anim, theme, icons, internal helpers, gpu
a11y      → input, text
```

## Frame order and state ownership

An app owns its windows. Each `rasm.Context` owns one widget tree, input
state, animation player, frame callbacks, and damage list. Keep a context,
its tree, and its raster on one goroutine. `Context.Free` detaches subscriptions
and runs cleanup hooks.
`App.Close` releases all windows and their shared GPU resources.

When you hide or turn off a widget through its base setters, its optional
`CancelInteraction()` runs before the context releases focus and capture.
Rich text uses this to clear a selection shared by adjacent blocks.

`App.Run` and `App.RunFor` finish deferred cleanup after the loop unwinds.
When driving `win.Run()` yourself after `window.Open()`, use `defer window.Close()`
in the driving function. A close request during dispatch asks the loop to quit.
The deferred call releases the window and context once dispatch has stopped.

1. **Input.** The host sends window coordinates to the context. Hit testing checks
   layers from front to back and skips passive widgets. Capture can redirect
   the gesture. Callbacks can change state and request layout or damage a rectangle.
2. **Frame.** `Render` adopts the theme and processes media, transitions, and
   scrolling. A resize can trigger layout immediately, even outside `Render`.
3. **Layout.** Parents pass size limits to children and use the returned sizes
   to set child positions. Rasm converts those offsets to window coordinates
   and marks old and new bounds for repainting. View changes and frame callbacks
   can require another layout before painting.
4. **Paint.** With no damage, return zero. Otherwise clip and paint each region:
   layers paint from back to front in stack order.
   Keep tree mutations out of drawing code.
5. **Submit.** The raster ends the full or partial frame. The host owns display
   presentation. The context clears consumed damage and publishes accessibility
   changes. Media notifications queue damage for the owning context's next frame.

### Resources

Each context owns a private image cache by default. Use `ctx.ImageCache()`
to access it. The context releases it when it closes or switches caches.

To share images across windows, create a cache with `rasm.NewImageCache()`
and pass it through `app.Opts.Images` or `ctx.SetImageCache`.
Call `Exit` after the last window closes.
`ctx.SetImageCache(nil)` detaches the context and restores private caching.

```go
images := rasm.NewImageCache()
defer images.Exit()
opts := app.Opts{Images: images}
a := app.New()
root := rasm.Init(&column.Column{})
window := a.NewWindowWith("Editor", [2]int{800, 600}, opts, root)
defer a.Close()
themes := theme.NewRegistry()
data := []byte(`{"themes":[{"name":"Studio","font.size":15}]}`)
if err := themes.LoadJSON(data); err != nil {
	return err
}
window.Ctx.ApplyTheme(themes, "Studio")
```

`ApplyTheme` pins a snapshot, including font selection, size, and shadow overrides.
Replacing a named definition takes effect on the next `ApplyTheme`. Child windows
inherit the parent’s theme and any explicit image cache unless configured
separately. The GPU package shares font bytes and glyph caches.

### Inspect a frame

Run `go run ./cmd/showcase` on a desktop and press **Ctrl+Shift+I**. Click
**Pick widget** in Developer Tools, move over the app, and click a widget.
The app displays the highlight and dimensions. The picker consumes the click.
Press **Escape** to cancel.

To add the same tools to your own `*app.Window`, import
`github.com/emad-elsaid/rasm/inspector` and bind a callback before `Run`:

```go
tools := inspector.New(window.Ctx)
show := func() {
	if err := tools.Show(); err != nil {
		log.Print(err)
	}
}
window.Bind("f12", show)
root.Add(&button.Button{String: "Inspect", OnClick: show})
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
scrolls independently, and its Layout, State, and Live properties sections collapse.

| Tool | What to try |
| --- | --- |
| Elements | Hover a tree row to highlight its widget or select it to inspect geometry, clip, and state. **Ctrl+F** focuses search and **Ctrl+Shift+C** toggles the picker in Developer Tools. Edit enabled state, shrink, growth, height, padding, and gap. **Undo edit** or **Ctrl+Z** reverses an edit on its original widget. **Ctrl+Y** or **Ctrl+Shift+Z** reapplies it. A drag counts as one edit. Edits persist after closing the tools. |
| Console | Run `help`, `inspect`, `children`, `parent`, `find button`, `focus`, `frame`, `pick`, `repaint`, `undo`, or `clear`. Call `tools.Log(message)` from UI callbacks to add app output while open. |
| Events | Filter the last 500 delivered events by name or target, pause capture, copy the log or select a row to reveal its widget. |
| Performance | Click a [table](/components/table) header to sort the last 180 painted frames. Click again to reverse the order or drag a header divider to resize columns. Filter by a minimum duration in milliseconds or count, or show only frames over the 60 Hz budget. Click a timeline bar to reveal its matching row. The timeline and summary cover the full recording. **Copy CSV** exports filtered rows in table order with durations in nanoseconds. Times include diagnostic work and exclude display presentation. |
| Memory | Inspect Go process metrics and image-cache activity. Set a baseline and compare widget counts after navigation. |
| Rendering | Toggle widget boundaries, selection highlighting, and damage borders on the app. Inspect individual paint regions. |
| Accessibility | Search the accessibility tree, inspect focus and state, or filter interactive entries missing names. |
| Network | Filter the last 500 HTTP exchanges from instrumented clients by status, method, or URL. Select one to inspect protocol, media type, and declared length. |

To connect an HTTP client, wrap its transport once before starting requests:

```go
client := &http.Client{Transport: tools.Transport(nil)}
```

Pass an existing `http.RoundTripper` instead of `nil` to retain custom behavior.
The wrapper measures time until response headers or failure. It records the
scheme, host, and path. It omits URL userinfo, query strings, and request and
response bodies. The inspector shows paths and media type parameters verbatim.

**Clear** removes completed requests, including queued results. Requests still
in flight can appear when they finish. Capture runs only while the window is open. The Network tab
reports records dropped when the UI can't drain the queue fast enough.

The waterfall shows time to headers or failure relative to the earliest matching
request. Each bar matches one list row, newest completion first. Red marks
failures and HTTP errors. Select a bar or row to inspect it.

Scroll the chart to see more requests, Ctrl-scroll to zoom, and Shift-scroll
to pan. New results
and filter changes fit the time range to the matching requests. Shift-drag to
measure an interval and count overlapping requests. Shift-click to clear it.

For a headless tree, call `inspector.Attach(ctx)` before rendering.
Mount the returned `Panel` in a separate tree on the
same goroutine. Call `Refresh()` after rendering the target and `Close()` to
detach. `Strict` catches nested rendering and layout during paint.

For custom tools, install `Context.Trace` instead. `Phase` receives `true` on
entry and `false` on exit. `Event` observes delivery before app handlers.
`Draw` counts widget draw calls, not GPU commands. `Overlay` draws over the
app inside each damage clip after tooltips. `Pick` intercepts primary
presses and receives the deepest visible widget, or nil on Escape or a miss.
Trace callbacks are synchronous and must not mutate the observed tree.

## Widget composition

Widgets live at stable addresses. Containers, `rasm.On`, and `rasm.NewContext`
accept `rasm.Widget`. `Child`, `Children` and `ParentWidget` expose the original
instances. The kernel links the embedded bases for traversal and dispatches
optional behaviors through their owners.

Mount a detached widget as a root or header. Rasm calls `Init()` on an
unbound widget and checks that it bound the concrete owner. `NewContext`
leaves the root empty if the widget is already mounted. `SetHeader` ignores
mounted widgets and clears capture, focus, and popups from the previous header
when replacing it.

Ordinary containers can move children between them. `Add` and `AddAt` initialize
unbound children and return false for live layer roots.
Use `Move` to reorder children and `Remove` to detach one.

### Window layers

All window layers share `ctx.Layers`. `AddAt` registers an interactive widget.
`AddPassiveAt` registers one that lets pointer input pass through. Both accept
a position and a role independently. The position sets paint order, and the role
sets behavior. `Add` and `AddPassive` use `AfterHeader` and `FillRole`.

For example, place a pointer-transparent notice in front of the header.
This uses `text` from `github.com/emad-elsaid/rasm/widgets/text`:

```go
notice := &text.Text{String: "Saved"}
if ctx.Layers.AddPassiveAt(notice, rasm.AfterHeader, rasm.FillRole) {
    ctx.Layers.SetBounds(notice, rasm.R(20, 20, 120, 30))
}
```

| Position, back to front | Placement |
| --- | --- |
| `rasm.BeforeRoot` | In front of the window background |
| `rasm.LayerRoot` | Default root position |
| `rasm.AfterRoot` | In front of the root |
| `rasm.LayerHeader` | Default header position |
| `rasm.AfterHeader` | Default position in front of the header |
| `rasm.LayerTouch` | Default selection control position |
| `rasm.AfterTouch` | In front of selection controls |
| `rasm.LayerPopup` | Default popup position |
| `rasm.AfterPopups` | In front of popups |
| `rasm.LayerHover` | Default hover overlay position |
| `rasm.AfterHover` | In front of the hover overlay |

Named positions keep this order when you remove or replace intervening roles.
An opaque root can obscure a layer at `BeforeRoot`.

Every role can start at any named position, but a nested popup can't register
below its ancestor popup. Register a fill layer as a peer at an occupied position,
or register a header at a position of your choice:

```go
ctx.Layers.AddAt(button, rasm.LayerHeader, rasm.FillRole)
ctx.Layers.AddAt(header, rasm.AfterRoot, rasm.HeaderRole)
```

The typed roles are `FillRole`, `RootRole`, `HeaderRole`, `TouchRole`,
`PopupRole`, and `HoverRole`. `FillRole` provides a reusable full-window layer.

A role determines registration, automatic layout, and cleanup. Root, header,
selection control, and hover roles each allow one widget. The popup role allows a stack.
Root and header take no anchor. Selection controls must be interactive, anchored
to the focused widget, and registered with no modal tool or open popup. A hover
overlay must implement `rasm.HoverLayer`, be passive, and have an anchor.

Popups must be interactive and have a valid anchor. Registration returns false
for an occupied singleton role or an already mounted widget.

Direct popup registration and `ctx.Popups.Open` can borrow content.
`Open` closes menus higher in the stack than its parent, or all menus when it
has no parent. It chooses the default popup position or higher to keep a submenu
in front of its moved parent.
Dismissal restores borrowed content to its owner before freeing the popup.

For a fill layer, pass an optional anchor as the fourth argument to
`AddAt` or `AddPassiveAt`. The anchor must belong to a live tree.
`Remove` detaches the layer for reuse, as does removal of its anchor.

Removing a root or header detaches it for reuse. Dismissing a popup, selection
control, or hover overlay frees it.

`SetPosition` changes a layer's current paint position without changing its role,
bounds, lifetime, or passive policy. Moving to an occupied role's paint position
makes the layer a peer without replacing that role.
`Raise` and `Lower` reorder layers within a position without crossing their
anchors or descendants. Moves that violate peer anchor or nested popup order fail. For example,
move an existing header in front of popups:

```go
if header := ctx.Header(); header != nil {
    ctx.Layers.SetPosition(header, rasm.AfterPopups)
}
```

`At(pos, i)` finds a layer at its current position, counting from the back.
`RoleAt(role, i)` finds a layer by its registered role in current paint order,
so `ctx.Layers.RoleAt(rasm.HeaderRole, 0)` still finds the moved header.
`Len(pos)` counts layers at a position, `Position(widget)` returns its current
position and index, and `All` visits layers in paint order.

`SetBounds` overrides placement in window pixels. `Bounds` returns the override.
Pass `rasm.Rect{}` to restore automatic placement. Fill layers then fill
the window. Root and header use viewport layout, while popups and hover overlays
use their role's placement. An explicit root or header rectangle bypasses its
viewport layout. Remove a layer with `ctx.Layers.Remove`.

Painting follows the shared stack from back to front. Layout establishes anchor
geometry before automatic popup placement, regardless of paint order.
Hit testing reverses paint order and skips passive layers. Redraw, frame
collection, and view and configure notifications reorder only hover and popup
entries through their own slots. This keeps hover callbacks before popup callbacks
without changing the order of unrelated peers. Moving a hover overlay damages its
old and new drawing reach.
A press outside a popup dismisses the stack unless a higher layer takes the press.

### Work with fixed children

Use fixed fields directly during layout and drawing. A popup can borrow a
dynamic child. To lend a fixed child, implement `PopupBody() *rasm.Base` on
the owner and return that child's base. For example, `Popover` lends its body
and keeps its caption.

`ChildCount()`, `Child(i)`, `ChildBase(i)` and `ChildIndex` keep the logical
order while a popup borrows a child. Use `Children()` or `ChildBases()` to
visit the children that remain with the owner. `ChildBases()` preserves their
original indices. If you saved a pointer to a child that a popup can borrow,
check `child.Parent() == &w.Base` before placing or drawing it.

`rasm.Base` manages tree links, geometry, layout invalidation, input routing,
and lifecycle. A setting belongs on `Base` only if it makes sense for every
widget. Widgets own their specialized state and expose typed methods.
In a custom widget's `Init()`, call `rasm.InitBase(w)`. If you embed components,
pass their addresses after `w` to bind them to the widget for layout and redraw.

### Choose how a widget owns its children

For fixed children, implement `ChildCount() int` and `Child(i int) rasm.Widget`
on the outer widget. Return the address of each field in drawing order,
starting at index 0. Return `nil` for every other index. Leaves inherit
`Base` methods that return 0 and `nil`.

In `Init()`, call `rasm.InitBase(w)` or `w.Column.InitFor(w)` for an embedded column.
Rasm calls each unbound child's `Init()` once and links it to its parent.
Keep the widget and its fields at those addresses. Use `SetVisible` to
hide a field. Its position and parent stay the same.

To expose `Add`, `AddAt`, `Move`, and `Remove`, embed `rasm.Container` alongside
`rasm.Base` and call `rasm.InitBase(w, w.Container.Component())`.
Use a private `children rasm.Container` field for internal controls and pass
`w.children.Component()` instead. A column already provides these operations.
They reject changes to a fixed order, even through an embedded column.

To let only the owner change membership, keep a private `rows rasm.ChildList`
field and bind it with `rasm.InitBase(w, &w.rows)`. The default child
methods read that list. `w.rows.Add` and `w.rows.AddAt` initialize an unbound
widget before mounting it. `w.rows.Move` preserves focus and active edits.

`w.rows.Replace(old, next)` installs `next` in the same slot before the old row's animation cleanup runs.
Call `w.rows.Remove` before moving a row to another owner or freeing it.
`Free()` ends the widget's lifetime. To reuse a widget, detach it instead.

To mix fixed fields and dynamic children, include both in the outer widget's
child methods. For example, put a permanent heading before the rows:

```go
func (w *Results) ChildCount() int {
    return 1 + w.rows.ChildCount()
}

func (w *Results) Child(i int) rasm.Widget {
    if i == 0 {
        return &w.heading
    }

    return w.rows.Child(i - 1)
}
```

Keep both methods read-only. The first row has index 0 in `w.rows` and
index 1 in `Results`. Only the list can add, remove, or reorder rows.
Rasm checks that the owner exposes a new row before detaching it from its previous parent.

For movable content alongside fixed fields, embed `rasm.Container` and
call `rasm.InitBase(w, w.Container.Mixed())`. Use `w.Members().ChildCount()` and
`w.Members().Child(i)` for the movable part of the order. The indices
for `AddAt` and `Move` count only those members. For example, a tab strip
can move a page without moving its caption.

### Change control values

The button embeds `text.Text` and returns `&button.Text` from `button.Child(0)`.
Call `button.TextValue()` to read the caption and `button.SetText("Save")` to change it.

```go
area := rasm.Init(&textarea.Textarea{Text: "Draft", Rows: 8})
area.SetRows(12)
area.SetTextValue("Revised draft")
```

`SetTextValue` replaces the buffer silently. `SetValueString` also records
undo during input and notifies listeners when the value changes.

### Redraw after changing properties

Assign properties on the UI goroutine, then call `Redraw()` on the smallest
widget that contains all your changes. Assignments take effect immediately,
but they don't request a frame.

For example, update a sidebar and its title in one callback:

```go
func showResults(sidebar *column.Column, title *text.Text) {
    title.String = "Search results"
    title.Bold = true
    sidebar.Padding = 20
    sidebar.Redraw()
}
```

The sidebar measures its children again and repaints even if its bounds
stay the same. If only the title changes, call `title.Redraw()`.
For changes across the window, call `ctx.Redraw()`. Neither call emits
change events, invokes change callbacks, or records undo entries.

Use `Invalidate()` for paint alone. `Relayout()` updates the widget and its
ancestors but keeps child measurements.

Use the widget's methods when an operation changes related state. For
example, `list.SetItems(items)` cancels a rename and adjusts the selection.

### Text interaction

Each context coordinates editor focus, gesture routing, and input method editor state. Clipboard operations use the current host
with a fallback in each context. Widgets and hosts use the `Context` API.

Hosts send contacts to `Context.Touch`. Tap an editor to place the caret or
press and hold to select a word. [Selection handles](/components/selection-handles) route drags to the focused editor.
The [floating toolbar](/components/selection-menu) offers Cut,
Copy, Paste, and Select All. Mouse presses and typing dismiss the handles and toolbar.

Right-clicking a text field, search field or text area opens an edit menu
with Undo, Redo, Cut, Copy, Paste, Delete, and Select All. The selection and
edit history survive opening or dismissing the menu. `App` binds this menu
automatically. Standalone contexts use `menu.Bind(ctx)`. The same editing
operations are available with Ctrl+Z, Ctrl+Shift+Z or Ctrl+Y, Ctrl+X, Ctrl+C,
Ctrl+V, Delete, and Ctrl+A. On macOS use Command in place of Ctrl.

To add selection handles to a custom editor, return `rasm.Init(&selectionhandles.SelectionHandles{Owner: editor})` from `TouchOverlay() rasm.Widget`.
Implement `rasm.IMEProvider`, `rasm.Dragger`, `rasm.DoublePresser`, `SelectingText() bool`, `ReverseSelection()`, and `CollapseSelection()`.
Use `Composition` from `github.com/emad-elsaid/rasm/text` to record both endpoints in window pixels with `SetCaret` and `SetAnchor`.
An empty anchor rectangle indicates a collapsed selection. The editor owns
text offsets, line wrapping, and scrolling. It needs no platform APIs.

### Motion targets

`anim` interpolates numeric values and calls a setter on the player's goroutine.
`node.AnimationPlayer()` returns a scope that follows the widget across contexts.
The widget owns visibility, cancellation, and optional resource hooks.
An optional comparable key identifies animations that replace each other on a player.

Hidden widgets and children of collapsed containers stop driving frames.
Their tweens resume from the same playhead when shown. A shared timeline
keeps its children synchronized while any target remains visible. Each
window requests frames only for its own widgets and unbound playback.

The timeline and caller each hold a running motion. If the scope owner implements
`anim.TargetLifecycle`, playback calls `RetainAnimation` on that owner.
The last release calls `ReleaseAnimation`, releases child motions, and runs
the motion's `Cleanup` callback. See [Animations](/guide/theming#animations).

### Calling the API

Set the fields on the widget itself. `rasm.Init` calls `Init()` and returns
the same pointer. A container initializes fresh children before it mounts them.

```go
rasm.Init(&column.Column{
	Padding: 12,
	Content: []rasm.Widget{
		&text.Text{String: "Name", Bold: true},
		&textfield.TextField{Text: "Cube"},
		&button.Button{String: "Save", OnClick: save},
	},
})
```

## Widget plugins

Import one package per widget, including layout containers and composite editors:

```go
import (
    "github.com/emad-elsaid/rasm/widgets/button"
    "github.com/emad-elsaid/rasm/widgets/column"
    "github.com/emad-elsaid/rasm/widgets/text"
    "github.com/emad-elsaid/rasm/widgets/textfield"
)
```

### The production boundary

The rule is one-way:

- The `rasm` kernel imports no widget packages.
- `rasm.Context` runs the tree without knowing concrete widgets. It provides
  window creation and event dispatch. Widgets construct dialogs and menus.
- Composite widgets import the packages they build.
- Apps, demos, and `_test` packages import the plugins whose widgets they construct.
- `rasm` finds widget behaviors by capability, never by concrete leaf type.
  Packages in `widgets/*` can import `rasm` and each other without forming cycles.

## Kernel API

`kernel_api.go` is the generic surface a widget package uses. Nothing in it
names a leaf widget type.

- **Node and frame helpers**: `CancelPress`, `Is`, `Emit`, `Changed`,
  `Invalidate`, `NodeRect`, `AlphaOr`, `StateOf`.
- **Editing**: `EditNext`, `RecordUndo`, `RecordUndoPair`.
  `Context.History.Limit` counts entries. Undo keeps the newest gesture intact
  even when it exceeds the limit and removes older gestures as a whole.
- **Drawing**: pass the widget's `*rasm.ImageData` to `Renderer.DrawNodeImage`
  or `Renderer.DrawNodeImageFit`. `ImageData.HasImage()` reports whether the
  widget has a source, even before the image loads.
  `ctx.RD.Sample(x, y)` reads a packed pixel from the last rendered buffer.
  The channel order is alpha, red, green, and blue.
- **Behaviors**: the kernel checks optional interfaces such as `rasm.Layouter`,
  `rasm.Drawer` and `rasm.Presser` at the point of use.

Embed `rasm.Base` to implement `rasm.Widget`. It provides `BaseWidget() *rasm.Base`
and the internal method that `rasm.BaseOf` uses to handle typed nil pointers.
For [widget literals](/guide/plugins#initialize-widget-literals), implement `Init()` on the concrete pointer.
The promoted `Base.Init()` panics on an unbound widget. Call `rasm.InitBase(w)` in the concrete widget's `Init()` method.

The tree holds pointers to that embedded state. Call `Widget()` on a base to
get the concrete instance that handles the widget's behavior.
`Metadata()` supplies optional widget defaults.

### Capabilities

Use `Metadata.Flags` to select widget policies. Combine `rasm.WidgetFlags`
with `|`. `Base.Has` matches any flag in the argument.

For example, `FlagTabStop` includes a widget in Tab navigation.
`FlagTextInput` starts a single-line edit when the widget receives focus.
Use `FlagPopupOwner` to identify popup controls for screen readers.

Implement `ToText`, `FromText`, or `Reset` to support the corresponding value
shortcuts and menu actions. `FromText` receives the original clipboard text.
Each parser decides how to handle whitespace.

### Owner binding

Call `Init()` at the widget's final address.
`rasm.InitBase(w, components...)` initializes the embedded base and binds
the supplied components to their owner. Embed `rasm.Binding` in a reusable component to access the owner through `OwnerBase()`.
Use `w.BaseWidget()` when an API requires `*rasm.Base`.
`rasm.Is[*button.Button](n)` checks the Go type of the widget. `Base.Type()`
returns its descriptive metadata name.

## Host factory

`host.NewWindow` opens a window using the selected platform host. Apps can
provide their own constructor through `App.WindowFactory`.

The host uses three contracts:

- `rasm.HostWindow` provides top-level window, loop, and query methods.
- `rasm.Host` handles input, the clipboard, the cursor, and timers.
- `rasm.Surface` defines `Size`, `Resize`, `Present`, and `Close`.

`rasm.NewHeadlessSurface` implements `Surface`.
`rasm.NoHost` and `rasm.HostFuncs` cover headless and test hosts.

Build tags select the `host` bundle. Linux selects Wayland or X11, macOS selects
Cocoa, Windows selects Win32, and `js/wasm` selects the canvas host. Before
opening a window, the bundle asks `host/selection` for the host plan and
calls the selected platform constructor. Set `RASM_HOST_DEBUG` or either platform
debug variable to print the resolved host and mode. See [Hosts](/guide/hosts).

## Host selection

`host/selection` is the platform-free policy. It owns:

- **Host names**: `auto`, `wayland`, `x11`/`xlib`, `cocoa`, `win32`/`windows`,
  `wasm`/`browser`, `headless`/`none`.
- **Renderer names**: `auto`, `vulkan`/`vk`, `gl`/`gles`/`egl`,
  `metal`, `d3d11`/`direct3d11`, `webgl`/`webgl2`, `software`/`cpu`/`raster`.
- **Requests**: `host.Options` selects the host and renderer for each window.
  Empty fields use `RASM_HOST` and `RASM_GPU`, which default to `auto`.
- **Plans**: `HostOption` and `RendererOption` carry `Name`, `Available` and
  a `Detail` for a miss. `PlanHosts` and `PlanRenderers` walk only available
  candidates for `auto`. An explicit request tries only the named candidate and fails with
  `ErrHostUnavailable`, `ErrRendererUnavailable` or `ErrRendererUnsupported`
  instead of switching.
- **Host-aware renderer support**: `SupportedRenderers(host)` lists the
  [renderers each host supports](/guide/hosts#automatic-renderers).
- **Resolution**: `ResolveHost` and `ResolveRenderer` apply the request to the
  real probes. `Selection` holds both `HostInfo` and `RendererInfo`, each with
  the chosen name, request mode, and ordered candidate list.

Use `host.Name`, `RendererName`, `RendererCandidates` and `Selected` to inspect
the defaults. Use `opts.Selected()` to check a specific `host.Options` value.
Platform hosts import `selection` for
their `RendererCandidates` and plans. The `rasm` package doesn't import `selection`.

## Renderer seam

`gpu.Sink` is the primitive stream. GPU backends provide `Sink()` and
`Close()`. `gpu.Raster.AttachSink`
switches a raster from pixels to stream emission, and `DetachSink` switches it
back.

Two Go-only extensions widen the stream without changing the raster API.
`Sink.Mesh` carries indexed triangles with per-vertex UVs and colors plus a
`*gpu.Texture`, so a texture-capable backend draws the mesh rather than an
untextured triangle list.

`TextRun.Glyphs()` exposes one coverage mask per glyph at its actual pen phase.
GL and Vulkan pack those masks with `frame.GlyphAtlas` in
`gpu/backends/internal/frame` and draw one quad per glyph. If they can't split
a run, they use the whole-run mask. Backends that don't consume an extension
degrade to the older primitive: an untextured triangle list, or a single
text-mask quad.

Adding a rendering backend requires zero changes to applications, examples, widgets, or existing host implementations.
Implement `gpu.Driver` and the presentation interfaces your backend supports.
List the driver in `gpu/backends.Drivers()` in preference order.
For example, `gpu.X11Driver` opens a window surface and `gpu.ReadbackDriver`
provides frames for Wayland. Implement `gpu.OffscreenDriver` to support the
showcase benchmark.

`host/selection` matches drivers to hosts by interface. Each driver probes
availability and opens its own backend using resources the host supplies.
The host attaches the backend's sink and reports the active driver's name.

Request GPU rendering with `RASM_GPU` or `SetGPU(true)`. Use `SetRenderer`
to force one renderer. Only `auto` tries multiple [renderers](/guide/renderers):

- **X11:** `host/x11` tries Vulkan, then GL, then software if context creation
  or attachment fails. After attachment, a present or swap failure switches
  straight to software.
- **Wayland:** `host/wayland` uses Vulkan to render into exported dmabuf images
  that the compositor samples directly. It falls back to copying pixels into
  the `wl_shm` buffer, then to software.
- **Win32:** the host tries Direct3D 11, then software.
- **Browser:** the host attaches WebGL to the canvas and falls back to Canvas2D `ImageData`.

## Adding a widget plugin

1. Create `widgets/<name>` with a type embedding `rasm.Base` and implement
   the needed methods such as `Layout` and `Draw` on pointer receivers.
2. Return `rasm.Metadata` from `Metadata()` for kernel roles or accessibility.
3. Define `X` and its `Init()` method in `widget.go`. Call `rasm.InitBase(w, components...)` once.
4. Declare properties on `X`. Use `ChildCount()` and `Child(i)` to expose fixed children.
5. Keep `rasm` free of the import.
6. Add headless tests in `widget_test.go` and `BenchmarkWidget` in `widget_bench_test.go`.
   Run `go test . -run TestBase_BaseWidget`.

`widgets/badge` is a worked example: it imports `rasm` and
defines the `badge` widget and its `Init()` method. See
[Widget Plugins](/guide/plugins).

## Adding a host

1. Create a package under `host/<platform>` with a type implementing
   `rasm.HostWindow`. For an embedded target, implement at least `rasm.Surface`.
2. Add a `selection.HostOption` to the matching bundle's `hostCandidates`, with
   an `Available` probe and a `Detail` for a miss.
3. Report renderers with `selection.RendererOption` values from the package,
   and add each supported name to `selection.SupportedRenderers` for that host.
4. Add its constructor to the host bundle's explicit selection.
5. Put the platform behind a build tag and import it from the matching
   `host` bundle in `host_linux.go`, `host_js.go`, or `host_stub.go`.
6. Keep `rasm` free of the platform package. The host imports `rasm`, not the
   reverse.
7. Add display-free unit tests for mapping and protocol helpers, and a `Live`
   test that skips without a display.

See [Hosts](/guide/hosts).

## Adding a renderer

1. Consume `gpu.Sink` in a new package under `gpu/backends/<name>`. Don't
   change `gpu.Raster`.
2. Expose `Sink() gpu.Sink` and release any owned context in `Close()`.
3. Use `gpu.FuncSink` and leave unsupported callbacks nil.
4. Compare against `gpu.SoftwareBackend` and the software raster in a headless
   parity test. Software remains the pixel reference.
5. If it presents into a window, add a `selection.RendererOption` from its
   availability probe to the host's `RendererCandidates`, and add its name to
   `selection.SupportedRenderers` for that host.
6. In automatic mode, try the next candidate if attachment or context creation
   fails. Use software when candidates run out or immediately if presentation
   or swapping fails. A forced renderer must fail instead of switching.

See [Renderers](/guide/renderers).

## Next

- [Widget Plugins](/guide/plugins)
- [Hosts](/guide/hosts)
- [Renderers](/guide/renderers)
- [Raw Rasm and gpu](/guide/raw-rasm)

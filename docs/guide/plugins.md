# Widget Plugins

A widget is a pointer to a Go value. Embed `kit.Base` for tree and layout
state, put your own state alongside it, and implement the behaviors you need.

## A custom widget: Lamp

Each bulb owns its `On` state. Click it to switch between lit and unlit.
To build one, embed `kit.Base`, initialize it in the constructor, and
implement the methods that handle layout, drawing, and input.

<<< @/examples/custom-widget/lamp.go

| Lamp behavior | Effect |
|---|---|
| `On` | Starts `false`. Set it to `true` before mounting to start lit. |
| `WidgetInfo` | Names the widget `lamp` and marks it interactive. |
| `Measure` | Requests a size in the renderer's UI units. |
| `Draw` | Paints the bulb in the space assigned by its parent. |
| `Press` | Toggles this instance and calls `Invalidate` to schedule a redraw. |

### Use the Lamp in your app

Put the definition above in `lamp.go` in your `main` package. To open a
window, add this `main.go` alongside it:

```go
package main

import (
    "log"

    "github.com/emad-elsaid/bui-go/ui"
)

func main() {
    lamp := NewLamp()
    lamp.On = true

    app := ui.New("Lamp", lamp.BaseWidget())
    defer app.Close()
    if err := app.Run(); err != nil {
        log.Print(err)
    }
}
```

### One lamp

Click the lit bulb to toggle it. The example adds a right-hand panel for
adjusting the shape and light. Each slider changes a field on the same
`Lamp` and requests a redraw.

::: example custom-widget
:::

<details>
<summary>Show the lampInspector function used above</summary>

<<< @/examples/custom-widget/main.go#lamp-controls

</details>

### Two independent lamps

Call `NewLamp` twice. Only the first bulb starts lit. Toggle either bulb
and check that the other keeps its state.

::: example custom-widget alternate
:::

`kit.InitBase(w)` initializes the embedded base and is only for custom widget
constructors; there is no initialization hook. Constructors return their
concrete pointer type. Pass constructed widgets directly to `Add`, `NewContext`
or `SetHeader`; those APIs do not initialize them. Use `w.BaseWidget()` when an
API requires `*kit.Node`. Keep widgets by pointer: adding a widget again moves
it, so construct a new one for each occurrence.

See the [Custom Components gallery](/guide/custom-components) for the Lamp
example alongside an animated custom-rendered component.

## Adding input and drawing

Implement only the methods you need. For example, `DrawTree` takes over
subtree traversal, so omit it to let the kernel draw children normally.

- Layout: `Measure`, `Arrange`.
- Drawing: `Draw`, `DrawTree`.
- Pointer: `Hit`, `Press`, `Dbl`, `Drag`, `Release`, `Cancel`, `PointerMove`, `Leave`,
  `Wheel`, `Gesture`, `CursorAt`.
- Keyboard and text: `Key`, `KeyUp`, `Ime`, `DeleteSelection`,
  `DeleteSurrounding`, `ToText`, `FromText`, `FinishEdit`.
- Values: `SetNum`, `GetNum`, `SetStr`, `GetStr`, `SetStrs`, `GetStrs`, `StepBy`,
  `Reset`, `Negate`, `Activate`.
- Popups and menus: `PopupPick`, `ContextItems`, `SetMenuItems`.
- Accessibility: `A11yItem`, `A11yDo`. Set `A11yRole` when the widget is not
  just decoration, or the accessibility walker will skip it.

The full list lives in `kit/widget.go`; the rest (`Destroy`, `View`, `SetView`,
`AnimTarget`, `Accept`, `Detach`, `Detached`, `ForwardEvent`, `RowText`,
`IconsChanged`) follow the same pattern.

Use grouped interfaces to check a complete behavior at compile time, for
example `var _ kit.Scrollable = (*list)(nil)`. The kernel checks `ViewProvider`
and `ViewSetter` separately so a read-only view can still report its position.

## The plugin contract

A widget plugin is a plain Go package:

- a concrete type implementing `kit.Widget`,
- a constructor returning a fresh concrete pointer; custom widgets call
  `kit.InitBase(w)` inside it.

There is no class registration or `Plugin` interface. Some built-in packages
use `init` to install kernel hooks; construction uses
typed constructors. Nothing is looked up by name: `Metadata.Name` and
`Node.Type()` are metadata for debugging, props and accessibility only.

## Wiring

An application imports exactly the widget packages it constructs:

```go
import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
)

root := kit.NewColumn()
root.Add(controls.NewButton())
```

The root `ui` package provides app and shared core helpers. Import feature
packages such as `ui/widgets` explicitly for their constructors.

Composite widgets import the lower-level plugins they build: `filebrowser`
imports `controls`, `text`, `panel` and `menus`; `colorpicker` imports
`controls`, `text`, `number` and `menus`. The import graph is acyclic, and Go
rejects cycles.

Replacing a built-in widget means writing your own constructor or composing the
existing ones. Overriding a class globally is retired.

## Plugin types

| Type | Contract | Wiring |
|---|---|---|
| Widget | `kit.Widget` and optional behavior interfaces | a package with `New<Name>()` |
| Host | `kit.HostWindow` (or `kit.Surface`) | `ui.AppOpts.NewWindow` or direct construction |
| Renderer/backend | `gpu.Sink`; `gpu.Presenter` when it owns a context | `raster.AttachSink(backend.Sink())` |

Widgets live under `kit/widgets/*`; hosts under `kit/host/*`; renderers under
`gpu/backends/*`. An app selects its host constructor, and a
renderer is attached to a raster by the host or application.

## Boundaries

A widget plugin package may import `kit` (and `gpu` through `kit.Renderer`) and
the lower-level widget packages it composes. The `kit` kernel package imports
no `kit/widgets/*` package.

`kit/plugin_example_test.go` is the reference for a private widget: it lives in
`package kit_test`, builds a widget from its own Go type, renders it and checks a
pixel without editing `kit`.

`ui/widgets/badge` is a larger example. It imports `ui/core` for `core.Opts`
and `kit`, defines the `badge` widget and its constructor, and never imports the
root `ui` package; neither `ui` nor `kit` imports it.

## Shared options and motion

`core.Opts.Apply(n)` applies the shared fields and mounts `Initial`, `Animate`
and `Transition` on the node. A plugin that embeds `core.Opts` should call it
instead of duplicating the field mapping.

## Render and surface seams

`gpu.Sink` is the renderer contract. `gpu.SoftwareSink` and
`gpu/backends/recording.Recorder` provide sinks; optional operations are
implemented through `gpu.FuncSink` callbacks.

`kit.Surface` is the presentation contract; `kit.NewHeadlessSurface` and the
platform windows (`*x11.Window`, `*wayland.Window`, `*wasm.Window`) implement
it. `Context.Picker` and `AppOpts.Picker` select file dialogs per app.
`Context.A11y`/`AppOpts.A11y` is the accessibility bridge published after each
rendered frame. `ui/app` installs the default hooks if none are configured; a raw
kit app calls `a11y.Install()` before using the accessibility APIs. The first
hook installation remains in effect for the process lifetime. `kit.NewEventKind` allocates a
kind for a plugin event.

Custom accessibility hooks replace the standard lifecycle implementation and
must provide all four callbacks before any accessibility API is used.

## Current limits

- Plugin event kinds, theme tokens and icons do not have per-app tables.
- `kit.Is[*Lamp](n)` checks the concrete widget type. A matching metadata name
  alone does not identify a widget.

## Next

- [Architecture](/guide/architecture)
- [Hosts](/guide/hosts)
- [Renderers](/guide/renderers)

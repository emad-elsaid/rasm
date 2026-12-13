# Widget Plugins

A widget is a package-level `kit.Class` value plus a constructor. `Class` is one
struct: metadata (`Name`, `Overhang`, `Flags`, `Caps`, `A11yRole`, `Cursor`,
`DragCursor`, `AnimTime`, `DragGroup`) and optional callback fields. A nil
callback means the class does not implement it.

```go
var Dot = &kit.Class{
	Name:    "dot",
	Measure: dotMeasure,
	Draw:    dotDraw,
}

func NewDot() *kit.Node { return kit.NewNode(Dot) }

func dotMeasure(rd *kit.Renderer, n *kit.Node) (int, int) { return 40, 24 }

func dotDraw(rd *kit.Renderer, n *kit.Node) {
	rd.FillF(float32(n.X), float32(n.Y), float32(n.W), float32(n.H),
		kit.RGBA([4]uint8{255, 0, 0, 255}))
}
```

`kit.Node` is the instance (state and children). `kit.NewNode(cls)` builds it
and calls `cls.Init` when set.

## Adding input and drawing

Set more fields on the literal; nothing else changes:

- Layout: `Measure`, `Arrange`.
- Drawing: `Draw`, `DrawTree`.
- Pointer: `Hit`, `Press`, `Dbl`, `Drag`, `Release`, `Cancel`, `Move`, `Leave`,
  `Wheel`, `Gesture`, `CursorAt`.
- Keyboard and text: `Key`, `KeyUp`, `Ime`, `DeleteSelection`,
  `DeleteSurrounding`, `ToText`, `FromText`, `FinishEdit`.
- Values: `SetNum`, `GetNum`, `SetStr`, `GetStr`, `SetStrs`, `GetStrs`, `Step`,
  `Reset`, `Negate`, `Activate`.
- Popups and menus: `PopupPick`, `ContextItems`, `SetMenuItems`.
- Accessibility: `A11yItem`, `A11yDo`. Set `A11yRole` when the widget is not
  just decoration, or the accessibility walker will skip it.

The full list lives on `kit.Class`; the rest (`Free`, `View`, `SetView`,
`AnimTarget`, `Accept`, `Detach`, `Detached`, `ForwardEvent`, `RowText`,
`IconsChanged`) follow the same pattern.

## The plugin contract

A widget plugin is a plain Go package:

- a package-level `*kit.Class` literal,
- an exported `New<Name>()` constructor that calls `kit.NewNode`.

There is no class registration or `Plugin` interface. Some built-in packages
use `init` to finish callback tables or install kernel hooks; construction uses
typed constructors. Nothing is looked up by name: `Class.Name` and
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
| Widget | a `*kit.Class` literal with optional callbacks | a package with `New<Name>()` |
| Host | `kit.HostWindow` (or `kit.Surface`) | `ui.AppOpts.NewWindow` or direct construction |
| Renderer/backend | `gpu.Backend`; `gpu.Presenter` when it owns a context | `raster.AttachSink(backend.Sink())` |

Widgets live under `kit/widgets/*`; hosts under `kit/host/*`; renderers under
`gpu/backends/*`. An app selects its host constructor, and a
renderer is attached to a raster by the host or application.

## Boundaries

A widget plugin package may import `kit` (and `gpu` through `kit.Renderer`) and
the lower-level widget packages it composes. The `kit` kernel package imports
no `kit/widgets/*` package.

`kit/plugin_example_test.go` is the reference for a private widget: it lives in
`package kit_test`, builds a widget from its own class, renders it and checks a
pixel without editing `kit`.

`ui/widgets/badge` is a larger example. It imports `ui/core` for `core.Opts`
and `kit`, defines the `badge` class and its constructor, and never imports the
root `ui` package; neither `ui` nor `kit` imports it.

## Shared options and motion

`core.Opts.Apply(n)` applies the shared fields and mounts `Initial`, `Animate`
and `Transition` on the node. A plugin that embeds `core.Opts` should call it
instead of duplicating the field mapping.

## Render and surface seams

`gpu.Backend` is the renderer contract: `Sink() *gpu.Sink` plus
`Capabilities()`. `gpu.SoftwareSink` and `gpu/backends/recording.Recorder`
implement it. Text and images travel through the same Sink callbacks, so a
backend advertises them in `Capabilities`.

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
- `kit.SameClass` compares class pointers. Reusing a built-in name does not
  replace that class; kernel integration uses capability bits and callbacks.

## Next

- [Architecture](/guide/architecture)
- [Hosts](/guide/hosts)
- [Renderers](/guide/renderers)

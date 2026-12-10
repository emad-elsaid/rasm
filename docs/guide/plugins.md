# Widget Plugins

A widget is a `kit.Behaviour` plus the capability interfaces it implements.
`Behaviour` only names the class; each capability is optional and cached at
registration.

```go
type dot struct{}

func (dot) ClassName() string { return "plugin-dot" }
func (dot) Measure(rd *kit.Renderer, n *kit.Node) (int, int) { return 40, 24 }
func (dot) Draw(rd *kit.Renderer, n *kit.Node) {
	rd.FillF(float32(n.X), float32(n.Y), float32(n.W), float32(n.H),
		kit.RGBA([4]uint8{255, 0, 0, 255}))
}

func newDot() *kit.Node {
	reg := kit.NewRegistry()
	reg.Register(kit.NewClass(dot{}, kit.ClassMeta{Name: "plugin-dot"}))
	return reg.NewNode("plugin-dot")
}
```

`Measure`, `Draw`, `Arrange`, `Press`, `Key` and the other hooks are the
interfaces in `kit/behaviour.go` (`Measurer`, `Drawer`, `Presser`, ...). A class
implements only the ones it needs. Set `ClassMeta.A11yRole` when the widget is
not just decoration, or the accessibility walker will skip it.

## Registries

`kit.NewRegistry` returns an isolated, thread-safe table. `Register` replaces a
class with the same name, `Class` looks one up, `NewNode` constructs it and
`Len` reports the count.

`kit.RegisterClass`, `kit.ClassFind` and `kit.NewNode` are the default registry.
The standard widget plugins register there when the application imports
`github.com/emad-elsaid/bui-go/builtin`. A plugin that wants isolation registers
in its own registry and passes that registry to its constructors.

## Built-in bundle

`builtin` is the single wiring point for the standard widget set:

```go
import (
	_ "github.com/emad-elsaid/bui-go/builtin"
	"github.com/emad-elsaid/bui-go/ui"
)
```

It imports, for their registration side effects, `kit/widgets/image`,
`kit/widgets/leaf`, `kit/widgets/meter`, `kit/widgets/number`,
`kit/widgets/picker`, `kit/widgets/text`, `kit/widgets/textarea` and
`kit/widgets/video`. Import it once in the application or test binary; demos
and `_test` packages are the other legitimate wiring points.

## Plugin types

The same registry/factory pattern covers three kinds of extension:

| Type | Contract | Wiring |
|---|---|---|
| Widget | `kit.Behaviour` plus the hooks in `kit/behaviour.go` | `kit.Registry.Register`, usually from the plugin's `init` |
| Host | `kit.HostWindow` (or `kit.Surface`) | `kit.SetWindowFactory` and `kit.SetWindowSupported` from a host bundle |
| Renderer/backend | `gpu.Backend`; `gpu.Presenter` when it owns a context | `raster.AttachSink(backend.Sink())` |

Widgets live under `kit/widgets/*`; hosts under `kit/host/*`; renderers under
`gpu/backends/*`. Only widgets are registered by class name. A host registers a
constructor for the process, and a renderer is attached to a raster by the
host or application.

Replacing a class only affects nodes created afterward; existing nodes keep the
`*Class` they were built with. Classes that `kit` constructs by pointer only are
never visible through a registry.

## Boundaries

A widget plugin package may import `kit` (and `gpu` through `kit.Renderer`).
Production `kit`, `ui` and `ui/core` import zero widget plugins; no package
under `kit` imports `kit/widgets/*`. Applications and `_test` packages are the
only wiring point: import `github.com/emad-elsaid/bui-go/builtin` once for the
standard set, or import selected plugin packages directly. Nothing registers
implicitly.

```go
import (
	_ "github.com/emad-elsaid/bui-go/builtin"
	"github.com/emad-elsaid/bui-go/ui"
)
```

`kit/plugin_example_test.go` is the reference for a private widget: it lives in
`package kit_test`, registers a widget in a local registry, renders it and
checks a pixel without editing `kit`.

`ui/widgets/badge` is a larger example. It imports `ui/core` for `core.Opts`
and `kit`, registers the `badge` class, and never imports the root `ui`
package; neither `ui` nor `kit` imports it.

## Shared options and motion

`core.Opts.Apply(n)` applies the shared fields and mounts `Initial`, `Animate`
and `Transition` on the node. A plugin that embeds `core.Opts` should call it
instead of duplicating the field mapping.

## Registries and plugins

`kit.Plugin` has one method, `Register(*kit.Registry)`; `Registry.Use` runs it.
`Registry.Clone` copies a registry, and `DefaultRegistry` exposes the one used
by the package-level constructors. `ui/widgets/badge` also exports
`badge.Register(reg)` for apps that want the class in their own registry.

Every `ui` constructor that takes `ui.Opts` reads the shared `ui.Opts.Registry`
(and `GraphNodeOpts.Registry` does the same), passing it to the children they
build. A nil registry uses `kit.DefaultRegistry()`. To replace one built-in
class while keeping the rest, start from a clone:

```go
reg := kit.DefaultRegistry().Clone()
reg.Register(kit.NewClass(myButton{}, kit.ClassMeta{Name: "button"}))

root := ui.Column(ui.StackOpts{Opts: ui.Opts{Registry: reg}},
    ui.Button("Save", ui.ButtonOpts{Opts: ui.Opts{Registry: reg}}),
)
app := ui.NewApp("app", [2]int{480, 320}, ui.AppOpts{Registry: reg})
```

A registry must contain every class the constructors it reaches will build.
An isolated `kit.NewRegistry()` builds only the classes registered in it, so
use a clone of the default for partial replacements. `ui.App.Registry` and
`ui.App.Ctx.Registry` are the same table.

## Render and surface seams

`gpu.Backend` is the renderer contract: `Sink() *gpu.Sink` plus
`Capabilities()`. `gpu.SoftwareSink` and `gpu/backends/recording.Recorder`
implement it. Text and images travel through the same Sink callbacks, so a
backend advertises them in `Capabilities`.

`kit.Surface` is the presentation contract; `kit.NewHeadlessSurface` and the
platform windows (`*x11.Window`, `*wayland.Window`, `*wasm.Window`) implement
it. `kit.Picker` is the process default for
file dialogs; `Context.Picker` and `AppOpts.Picker` override it per app.
`Context.A11y`/`AppOpts.A11y` is the accessibility bridge published by
`Context.PublishA11y` after each rendered frame. `kit.NewEventKind` allocates a
kind for a plugin event.

## Current limits

- `ui` constructors, their composite children and the `ui.App` root use
  `ui.Opts.Registry`/`ui.AppOpts.Registry`; nil means the default registry.
  A custom registry must include the built-in classes it creates (clone the
  default for partial replacements).
- Behavior checks now compare class names, so a replaced class still
  participates in panel/area/a11y rules. Internally constructed children still
  use `kit`'s built-in class pointers, though: a panel's body column, a
  popover's body column, popup menus and color-picker panels, file-browser
  internals, the screen drag tool, and areas created by
  `kit.AreaSplit`/`ui.CreateArea` (as opposed to `ui.Area`, which takes
  `AreaOpts.Registry`). Replacing those names does not change the internals.
- A registry that lacks a class makes `ui/core.NewNode` panic with
  `ui: class "..." missing from registry: import github.com/emad-elsaid/bui-go/builtin or register the plugin`;
  clone the default registry for partial replacements.
- Plugin event kinds, theme tokens and icons do not have per-app registries yet.

## Next

- [Architecture](/guide/architecture)
- [Hosts](/guide/hosts)
- [Renderers](/guide/renderers)

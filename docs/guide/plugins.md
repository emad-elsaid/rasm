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
The built-in widgets register there during `kit`'s init, so existing code keeps
working. A plugin that wants isolation registers in its own registry and passes
that registry to its constructors.

Replacing a class only affects nodes created afterward; existing nodes keep the
`*Class` they were built with. Classes that `kit` constructs by pointer only are
never visible through a registry.

## Boundaries

A widget plugin package may import `kit` (and `gpu` through `kit.Renderer`).
`kit` and `ui` must never import the plugin; the application that uses the
plugin wires it in. `kit/plugin_example_test.go` is the reference: it lives in
`package kit_test`, registers a widget in a local registry, renders it and
checks a pixel without editing `kit`.

`ui/widgets/badge` is a larger example. It imports `ui` for `ui.Opts` and
registers the `badge` class, while neither `ui` nor `kit` imports it.

## Current limits

- `ui.Opts.Apply` and the motion mount are not exported yet. A plugin that
  accepts `ui.Opts` must map the public fields itself; motion props are ignored.
- Class registration is process-global through the default registry. Passing a
  local `kit.Registry` isolates a plugin, but the `ui` constructors still use
  the default registry.
- Plugin event kinds, theme tokens and icons do not have per-app registries yet.

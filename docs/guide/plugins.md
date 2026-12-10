# Widget plugins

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

reg := kit.NewRegistry()
reg.Register(kit.NewClass(dot{}, kit.ClassMeta{Name: "plugin-dot"}))
n := reg.NewNode("plugin-dot")
```

`Measure`, `Draw`, `Arrange`, `Press`, `Key` and the other hooks are the
interfaces in `kit/behaviour.go` (`Measurer`, `Drawer`, `Presser`, ...). A class
implements only the ones it needs.

## Registries

`kit.NewRegistry` returns an isolated, thread-safe table. `Register` replaces a
class with the same name, `Class` looks one up and `NewNode` constructs it.

`kit.RegisterClass`, `kit.ClassFind` and `kit.NewNode` are the default registry.
The built-in widgets register there during `kit`'s init, so existing code keeps
working. A plugin that wants isolation registers in its own registry and passes
that registry to its constructors.

Names in `internalClassNames` are never visible to any registry: they are built
by pointer only.

## Boundaries

A widget plugin package may import `kit` (and `gpu` through `kit.Renderer`).
`kit` and `ui` must never import the plugin; the application that uses the
plugin wires it in. `kit/plugin_example_test.go` is the reference: it lives in
`package kit_test`, registers a widget in a local registry, renders it and
checks a pixel without editing `kit`.

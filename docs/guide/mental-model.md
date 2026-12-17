# Mental Model

Feature examples use `github.com/emad-elsaid/bui-go/ui/widgets`.

Four objects explain almost everything:

```
ui constructors          kit.Context              kit.HostWindow
      |                       |                       |
      v                       v                       v
 *kit.Node tree  ---->  layout + input + damage  ---->  gpu.Raster  ---->  host
```

## The node tree

A UI is a tree of `*kit.Node`. Each node has a class and properties:

```go
button := controls.NewButton()
button.SetText("Save")
```

The `ui/widgets` package provides declarative constructors with option structs:

```go
button := widgets.Button("Save", widgets.ButtonOpts{OnClick: save})
```

Containers are nodes too. `ui.Column`, `ui.Row`, `ui.Panel` and `ui.Split`
arrange their children. Leaf widgets draw themselves and handle input.

Properties are set through typed methods when they must participate in
layout and damage tracking:

```go
button.SetText("Saved")
button.SetEnabled(false)
```

Use `BaseWidget()` to get the `*kit.Node` from a concrete widget.
`Lineage` walks from that node to the root, in the same order used for
keyboard and wheel event propagation:

```go
for n := range button.BaseWidget().Lineage() {
	fmt.Println(n.Type())
}
```

## The context

A `kit.Context` owns one tree. It is responsible for:

- Measuring and arranging nodes.
- Hit testing, focus, hover, drag, tooltips and popups.
- Scroll offsets, animations and damage rectangles.
- Dispatching events to the node under the pointer.

Create one context per window or headless tree and reuse it across frames:

```go
ctx := kit.NewContext(root)
defer ctx.Free()
```

## The window

`kit.HostWindow` is the platform host (`*x11.Window`, `*wayland.Window` or
`*wasm.Window`, chosen by `kit/host`). It owns a connection, a raster and a
loop:

```go
win, err := host.NewWindow("Title", ctx, 800, 600)
if err != nil {
	panic(err) // e.g. no DISPLAY
}
defer win.Free()
win.Show()
win.Run()
```

`Run` processes host events, renders when needed and presents damaged rectangles.
`RunFor(d)` does the same for a bounded time, which is useful in demos and
tests.

## The frame pipeline

A frame is roughly:

1. Deliver pending input events to the context.
2. Mutate nodes from callbacks.
3. Run the layout pass if something was marked dirty.
4. Draw the tree into a `gpu.Raster`.
5. Present only the damaged regions to the window.

Damage tracking is why the kit does not redraw the whole window on every
keystroke.

## The facade

`ui` is not a second renderer. It builds the same `*kit.Node` tree and sets
each node's typed `On` handler. `ui.Bind(ctx)` adds the context-level
dispatcher for menu items and hotkeys; component callbacks need no binding.

```go
ctx := kit.NewContext(root)
defer ctx.Free()
ui.Bind(ctx)
defer ui.Unbind(ctx)
```

Call it once, after `NewContext` and before `NewWindow`. `ui.NewApp` does this
for you.

## Threading

A context is single-goroutine: touch its tree, run its input and call
`ctx.Render` from one goroutine (the window loop owns it for you). Different
contexts are independent and may render concurrently — shared caches (fonts,
icons, images, the animation clock) are synchronized, and global theme/scale/
font changes are published as snapshots that each frame adopts. That does not make
mutating one context's tree from another goroutine safe; use the loop, a
timer, or a command queue.

```go
var wg sync.WaitGroup
wg.Go(func() { ctxA.Render(rA, w, h, true) })
wg.Go(func() { ctxB.Render(rB, w, h, true) })
wg.Wait()
```

## Next

- [Build a to-do app](/guide/first-app)
- [How the pieces fit](/guide/how-it-fits)
- [Layout](/guide/layout)
- [Events and State](/guide/events)
- [Raw kit and gpu](/guide/raw-kit)

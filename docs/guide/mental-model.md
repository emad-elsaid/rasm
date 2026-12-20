# Mental Model

Four objects explain almost everything:

```
widget constructors          rasm.Context              rasm.HostWindow
      |                       |                       |
      v                       v                       v
 rasm.Widget tree  ---->  layout + input + damage  ---->  gpu.Raster  ---->  host
```

## The widget tree

Every concrete widget embeds `rasm.Base` and implements `rasm.Widget`.
The constructor returns the concrete type, so you can use its methods directly:

```go
button := button.New("Save", button.Opt{OnClick: save})
row := row.New(row.Opt{}, label.New("Document", label.Opt{}), button)
```

`row.Child(1)` returns the same button through the `rasm.Widget` interface.
Containers are nodes too. `column.New`, `row.New`, `panel.New` and `split.New`
arrange their children. Leaf widgets draw themselves and handle input.

Properties are set through typed methods when they must participate in
layout and damage tracking:

```go
button.SetText("Saved")
button.SetEnabled(false)
```

Use `BaseWidget()` to get the `*rasm.Base` from a concrete widget.
`Lineage` walks from that node to the root, in the same order used for
keyboard and wheel event propagation:

```go
for n := range button.BaseWidget().Lineage() {
	fmt.Println(n.Type())
}
```

## The context

A `rasm.Context` owns one tree. It is responsible for:

- Measuring and arranging nodes.
- Hit testing, focus, hover, drag, tooltips and popups.
- Scroll offsets, animations and damage rectangles.
- Dispatching events to the node under the pointer.

Create one context per window or headless tree and reuse it across frames:

```go
ctx := rasm.NewContext(root)
defer ctx.Free()
```

## The window

`rasm.HostWindow` is the platform host (`*x11.Window`, `*wayland.Window` or
`*wasm.Window`, chosen by `host`). It owns a connection, a raster and a
loop:

```go
win, err := host.NewWindow("Title", ctx, 800, 600)
if err != nil {
	panic(err) // e.g. no DISPLAY
}
defer win.Free()
win.Show()
if err := win.Run(); err != nil {
    panic(err)
}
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

Damage tracking is why the toolkit does not redraw the whole window on every
keystroke.

## Context callbacks

`rasm.On` attaches callbacks to the concrete widget. `menu.Bind(ctx)` adds the context-level
dispatcher for menu items and hotkeys; component callbacks need no binding.

```go
ctx := rasm.NewContext(root)
defer ctx.Free()
menu.Bind(ctx)
defer rasm.Unbind(ctx)
```

Call it once, after `NewContext` and before `NewWindow`. `app.NewApp` does this
for you.

## Threading

A context is single-goroutine: touch its tree, run its input and call
`ctx.Render` from one goroutine (the window loop owns it for you). Different
contexts own independent animation players and may render concurrently — shared caches (fonts,
icons and images) are synchronized, and global theme/scale/
font changes are published as snapshots that each frame adopts. That does not make
mutating one context's tree from another goroutine safe; use the loop, a
timer, or a command queue.

```go
var wg sync.WaitGroup
var errA, errB error
wg.Go(func() { _, errA = ctxA.Render(rA, w, h, true) })
wg.Go(func() { _, errB = ctxB.Render(rB, w, h, true) })
wg.Wait()
return errors.Join(errA, errB)
```

## Next

- [Build a to-do app](/guide/first-app)
- [How the pieces fit](/guide/how-it-fits)
- [Layout](/guide/layout)
- [Events and State](/guide/events)
- [Raw Rasm and gpu](/guide/raw-rasm)

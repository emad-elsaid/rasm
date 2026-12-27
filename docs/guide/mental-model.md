# Mental model

Four objects explain almost everything:

```
widget literals              rasm.Context              rasm.HostWindow
      |                       |                       |
      v                       v                       v
 rasm.Widget tree  -->  layout + input + damage  -->  gpu.Raster  -->  host
```

## The widget tree

Every concrete widget embeds `rasm.Base` and implements `rasm.Widget`.
`rasm.Init` calls `Init()` and returns the same pointer:

```go
button := rasm.Init(&button.Button{Caption: text.Text{Text: "Save"}, OnClick: save})
row := rasm.Init(&row.Row{Content: []rasm.Widget{rasm.Init(&text.Text{Text: "Document"}), button}})
```

`row.Child(1)` returns the same button through the `rasm.Widget` interface.
Containers are nodes too. `column.Column`, `row.Row`, `panel.Panel` and `split.Split`
arrange their children. Leaf widgets draw themselves and handle input.

Assign related properties together and request one redraw from the parent:

```go
button.Caption.Text = "Saved"
button.Flat = true
row.Redraw()
```

Use methods such as `SetEnabled(false)` to cancel input or `SetValue` to
notify listeners. A redraw only requests display work.

Use `BaseWidget()` to get the `*rasm.Base` from a concrete widget.
`Lineage` walks from that node to the root, in the same order used for
keyboard and wheel event propagation:

```go
for n := range button.BaseWidget().Lineage() {
	fmt.Println(n.Type())
}
```

## The context

A `rasm.Context` owns one tree and handles these tasks:

- Measures and arranges nodes.
- Handles hit testing, focus, hover, drag, tooltips, and popups.
- Tracks scroll offsets, animations, and damage rectangles.
- Dispatches events to the node under the pointer.

Create one context per window or headless tree and reuse it across frames:

```go
ctx := rasm.NewContext(root)
defer ctx.Free()
```

## The window

The `host` package selects a platform implementation of `rasm.HostWindow`,
such as `*x11.Window`, `*wayland.Window`, or `*wasm.Window`.
The window owns a connection, a raster, and an event loop:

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

`Run` processes host events, renders when needed, and presents damaged rectangles.
`RunFor(d)` does the same for a bounded time, which is useful in demos and
tests.

## The frame pipeline

A frame is roughly:

1. Deliver pending input events to the context.
2. Mutate nodes from callbacks.
3. Recalculate layout if any node needs it.
4. Draw the tree into a `gpu.Raster`.
5. Present only the damaged regions to the window.

Damage tracking lets Rasm redraw only the regions a keystroke affects.

## Context callbacks

`rasm.On` attaches callbacks to the concrete widget. `menu.Bind(ctx)` adds the context-level
dispatcher for menu actions and hotkeys. Component callbacks need no binding.

```go
ctx := rasm.NewContext(root)
defer ctx.Free()
menu.Bind(ctx)
defer rasm.Unbind(ctx)
```

Call it once, after `NewContext` and before `NewWindow`. `(*app.App).NewWindow` does this
for you.

## Threading

Access the tree, handle input, and call `ctx.Render` on the same goroutine.
The window loop owns that goroutine. To update the tree from elsewhere,
send work to the loop through a timer or a command queue.

Different contexts own independent animation players and can render concurrently.
Each context owns its theme, scale, font settings, and layout caches.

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

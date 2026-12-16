# Raw kit and gpu

The `ui` facade covers most applications. Drop a level when you need a class it
does not wrap, or exact control over a context.

## Build a tree

Import `kit/widgets/controls` for `controls.NewButton()`; layout nodes such as
`kit.NewColumn()` live in `kit`.

```go
root := kit.NewColumn()
root.Padding = 12

label := kit.NewLabel()
label.Text = "hello"

button := controls.NewButton()
button.Text = "Save"
button.Weight = 0

root.Add(label)
root.Add(button)
```

`Add` attaches a constructed widget to the tree; it does not initialize it.
Built-in constructors handle their own setup. For custom widgets, call
`kit.InitBase(w)` in the constructor to initialize the embedded base.

Class names match the kit's widgets: `column`, `row`, `panel`, `tabs`,
`scroll`, `button`, `label`, `number`, `text`, `dropdown`, `list`, `tree`,
`gridview`, and so on. Properties are set through typed methods:

```go
label.SetText("hello")
button.SetWeight(0)
panel.SetCollapsed(true)
tree.SetHeaders([]string{"Name", "Kind"})
```

Class-specific properties have their own functions in the plugin that owns the
class (`screen.RegionSetSize`, `filebrowser.FBSetDir`, `coloreditors.RampSetActive`,
`meter.MeterSetBounds`, …), and typed getters mirror them
(`filebrowser.FBResultAt`, `nodeedit.GraphNodePos`, `n.TextValue()`).

## Render headlessly

```go
r := gpu.NewRaster(480, 360)
ctx := kit.NewContext(root)
defer ctx.Free()

ctx.Render(r, 480, 360, true)
```

`Context` owns the tree, input, popup, damage, animation, undo and frame
bookkeeping through embedded internal subsystems. Its `RD` is a renderer used
for measurement and dispatch; each `Context.Render` creates a frame-local
renderer with that frame's raster and clip state, then clears the raster at
`EndFrame`. Default settings and shared caches remain process-wide.
Context-local style overrides are limited to theme and scale; fonts and other
defaults remain shared. For one-off drawing, make a renderer with
`kit.NewRenderer()` and call `BeginFrame`.

`ctx.Render` returns the number of regions drawn. The first call with `full`
true draws everything; pass `false` on later calls to draw only damaged rects.

## Open a window

Import the host bundle:

```go
import "github.com/emad-elsaid/bui-go/kit/host"
```

Then open a window with the context:

```go
ctx := kit.NewContext(root)
defer ctx.Free()
ui.Bind(ctx)
defer ui.Unbind(ctx)

if !host.Supported() {
	panic("no window host") // e.g. no DISPLAY and no WAYLAND_DISPLAY
}
win, err := host.NewWindow("kit demo", ctx, 480, 360)
if err != nil {
	panic(err)
}
defer win.Free()
win.Show()
win.Run()
```

`host.NewWindow(title, ctx, w, h)` returns `kit.ErrNoHost` when no host is
available. `Window.Run` owns the loop. `Window.RunFor(d)` runs for a bounded
duration; `Window.RenderNow` renders once without entering the loop.

For path fields in a manually created context, set `ctx.Picker` explicitly.
For example, wrap `filebrowser.FileDialog` in a `kit.FilePickerFunc` and pass
`host.NewWindow` as its window factory. `ui.New` configures this by default.
For context menus on raw kit nodes, set `ctx.ContextMenuOpener = menus.OpenMenu`.

## The host seam

A context talks to its window through `kit.Host`; headless contexts use
`kit.NoHost`:

```go
type Host interface {
    Request()
    SetCursor(cursor int)
    Warp(x, y int)
    ClipGet() (string, bool)
    ClipSet(text string)
    Data() any
    CanSchedule() bool
    After(ms int, f func()) Timer
}
```

The platform windows implement it through `kit.HostWindow`
(`*x11.Window`, `*wayland.Window`, `*wasm.Window`). For tests or a custom loop,
`kit.HostFuncs` adapts functions:

```go
redraw := false
ctx.SetHost(kit.HostFuncs{RequestFunc: func() { redraw = true }})
ctx.Request()
fmt.Println(redraw)
```

For timers, set `CanSchedule_: true` and supply an `AfterFunc` that schedules
`f` on the host loop and returns a `kit.Timer`. Its `Stop` method cancels
the callback. `ctx.TooltipTimeout()` fires a due tooltip immediately in tests.

A custom host can be supplied directly to an app:

```go
opts := ui.AppOpts{NewWindow: myWindow}
```

`host.Supported()` reports whether a default host is available. `kit.NewHeadlessSurface`
implements `kit.Surface` when you need presentation without a window. See
[Hosts](/guide/hosts) for the platform hosts and the `BUI_HOST` choice.

## Custom drawing

A custom node receives its rect and a raster whose clip is already set:

```go
type tile struct{}

func (tile) NaturalSize() (int, int) { return 80, 40 }

func (tile) Draw(_ any, n *kit.Node, r *gpu.Raster, rect [4]int) {
	r.FillRect(float32(rect[0]), float32(rect[1]),
		float32(rect[2]), float32(rect[3]),
		[4]float32{0.2, 0.3, 0.4, 1})
}

func newTile() *kit.Node {
	node := kit.NewCustom().BaseWidget()
	kit.CustomSet(node, tile{}, nil)
	return node
}
```

`CustomContent` requires `NaturalSize`; return zero for the default of eight
widget units on either axis. `Draw`, `Event`, `Frame` and `Free` are optional
methods. `CustomSet` stores the implementation and `CustomData` returns the
payload. Request another frame with
`kit.CustomRequestFrame(node, ms)`.

`Frame` is the immediate-mode update: advance state there, call
`node.Invalidate()`, then request the next frame. `Draw` may run several times
per render, once per damaged region, so it must paint the current state without
changing it.

## Direct raster

For a one-off image, use `gpu` without a tree:

```go
r := gpu.NewRaster(320, 200)
r.FillRect(0, 0, 320, 200, [4]float32{0.1, 0.1, 0.12, 1})
r.RoundRect(20, 20, 120, 28, 4, [4]float32{0.2, 0.5, 0.9, 1})
r.DrawText(32, 40, "hello", 12, [4]float32{1, 1, 1, 1})
```

`cmd/demo` shows the primitive set: rectangles, circles,
polygons, gradients, images, text, meshes and the widget base shapes.

Images decode with `imbuf.LoadFile` (path) or `imbuf.Decode` (bytes), then draw
from the frame's pixmap:

```go
ib, err := imbuf.LoadFile("scene.png", 800, 600)
if err != nil {
    return // unsupported, corrupt, or unreadable
}
r.DrawImage(0, 0, float32(ib.X), float32(ib.Y), ib.Pixmap(0), nil, 1, 0)
```

`imbuf.DecodeFrame` reads one frame of an animation; `imbuf.Probe` reads a header
without decoding pixels.

## Use a renderer directly

The raster is the default renderer. To send the same draw calls to another
backend, attach its `gpu.Sink` to a source raster and render the context into
that source. The sink sees the stream; the source raster is only a coordinate
surface and is never filled.

Software, as the reference, consumes the stream back into pixels:

```go
src := gpu.NewRaster(320, 200)
dst := gpu.NewRaster(320, 200)

backend := gpu.NewSoftwareBackend(dst)
src.AttachSink(backend.Sink())
ctx.Render(src, 320, 200, true)
src.DetachSink()
```

GL and Vulkan are native presenters chosen by the host plan; both are pure Go
and require `linux`:

```go
import (
    "github.com/emad-elsaid/bui-go/gpu"
    "github.com/emad-elsaid/bui-go/gpu/backends/gl"
)

back, err := gl.New()
if err != nil {
    return // no EGL driver or display
}
defer back.Close()

src := gpu.NewRaster(320, 200)
src.SetFont(kit.FontFamily(), 0)
src.AttachSink(back.Sink())
ctx.Render(src, 320, 200, true)

frame := make([]uint32, 320*200)
err = back.ReadFrame(frame) // top-down 0x00RRGGBB
```

`vulkan.New()` has the same shape and requires Vulkan 1.3. For the window
path (X11, or the Wayland dmabuf/readback paths), let the host own the presenter instead of
attaching manually:

```bash
BUI_GPU=gl go run ./cmd/demo -mode ui
BUI_GPU=vulkan go run ./cmd/demo -mode ui
BUI_GPU=software go run ./cmd/demo -mode ui
```

Use `host.SetRenderer` before opening a window to force a renderer.
`win.RendererName()` reports the attached renderer. The concrete X11 and
Wayland windows also expose `SetGPU` and `SetRenderer`. A window that already presents through a host must not have
a second sink attached. `webgl.New(canvasID)` is the browser equivalent and needs
`GOOS=js GOARCH=wasm`. See [Renderers](/guide/renderers) for capabilities,
configs and the parity rules.

## Widget primitives

The kit's drawing primitives are methods on the frame's renderer:

```go
r := gpu.NewRaster(200, 60)
rd := kit.NewRenderer()
rd.BeginFrame(r, 200, 60)
defer rd.EndFrame()

th := kit.ActiveTheme()
var w kit.WCol
kit.WidgetState(&w, &th.Regular, 0)

rect := kit.Rect{Xmin: 20, Ymin: 20, Xmax: 140, Ymax: 48}
rd.WidgetBut(&w, rect, 0, kit.CnrAll)
rd.TextIn(rect, "Button", th.Text, kit.AlignCenter, false)
```

A renderer draws only between `BeginFrame` and `EndFrame`. Text measurement
(`rd.TextWidth`, `rd.FontSize`) works without a raster, which is what
`Window.Renderer()` gives you outside a frame.

Use these when you are porting a widget or drawing a custom editor body; keep
the theme colors and the unit-based rects.

## Next

- [Hosts](/guide/hosts)
- [Renderers](/guide/renderers)
- [Examples Tour](/guide/examples)
- [Porting Notes](/guide/porting)

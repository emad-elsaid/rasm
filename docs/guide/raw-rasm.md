# Raw Rasm and gpu

Use a context directly for headless rendering or custom window integration.

## Build a tree

Import `widgets/button`, `widgets/column`, and `widgets/label`.

```go
root := column.New(column.Opt{})
root.Padding = 12

label := label.New("", label.Opt{})
label.Text = "hello"

button := button.New("", button.Opt{})
button.Text = "Save"
button.Weight = 0

root.Add(label)
root.Add(button)
```

`Add` attaches a constructed widget to the tree; it does not initialize it.
Built-in constructors handle their own setup. For custom widgets, call
`rasm.InitBase(w)` in the constructor to initialize the embedded base.

Class names match Rasm's widgets: `column`, `row`, `panel`, `tabs`,
`scroll`, `button`, `label`, `number`, `text`, `dropdown`, `list`, `tree`,
`gridview`, and so on. Properties are set through typed methods:

```go
label.SetText("hello")
button.SetWeight(0)
panel.SetCollapsed(true)
tree.SetHeaders([]string{"Name", "Kind"})
```

Class-specific properties have their own functions in the plugin that owns the
class (`screen.RegionSetSize`, `filebrowser.FBSetDir`, `ramp.RampSetActive`,
`meter.MeterSetBounds`, …), and typed getters mirror them
(`filebrowser.FBResultAt`, `graphnode.GraphNodePos`, `n.TextValue()`).

## Render headlessly

```go
r := gpu.NewRaster(480, 360)
ctx := rasm.NewContext(root)
defer ctx.Free()

if _, err := ctx.Render(r, 480, 360, true); err != nil {
    panic(err)
}
```

`Context` owns the tree, input, popup, damage, animation, undo and frame
bookkeeping through embedded internal subsystems. Its `RD` is a renderer used
for measurement and dispatch; each `Context.Render` creates a frame-local
renderer with that frame's raster and clip state, then clears the raster at
`EndFrame`. Default settings and shared caches remain process-wide.
Context-local style overrides are limited to theme and scale; fonts and other
defaults remain shared. For one-off drawing, make a renderer with
`rasm.NewRenderer()` and call `BeginFrame`.

`ctx.Render` returns the number of regions drawn. The first call with `full`
true draws everything; pass `false` on later calls to draw only damaged rects.

## Open a window

Import the host bundle:

```go
import "github.com/emad-elsaid/rasm/host"
```

Then open a window with the context:

```go
ctx := rasm.NewContext(root)
defer ctx.Free()
menu.Bind(ctx)
defer rasm.Unbind(ctx)

if !host.Supported() {
	panic("no window host") // e.g. no DISPLAY and no WAYLAND_DISPLAY
}
win, err := host.NewWindow("Rasm demo", ctx, 480, 360)
if err != nil {
	panic(err)
}
defer win.Free()
win.Show()
if err := win.Run(); err != nil {
    panic(err)
}
```

`host.NewWindow(title, ctx, w, h)` returns `rasm.ErrNoHost` when no host is
available. `Window.Run` owns the loop. `Window.RunFor(d)` runs for a bounded
duration; `Window.RenderNow` renders once without entering the loop.

For a manually created context, set `ctx.NewWindow = host.NewWindow` so path
fields can open file dialogs. Set `pathfield.Opt.OnBrowse` to choose a path
yourself. Call `menu.Bind(ctx)` to open context menus on secondary clicks.
`app.NewApp` configures the window factory and binds menus by default.

## The host seam

A context talks to its window through `rasm.Host`; headless contexts use
`rasm.NoHost`:

```go
type Host interface {
    Request()
    SetCursor(cursor int)
    Warp(x, y int)
    ClipGet() (string, bool)
    ClipSet(text string)
    Data() any
    CanSchedule() bool
    After(delay time.Duration, f func()) Timer
}
```

The platform windows implement it through `rasm.HostWindow`
(`*x11.Window`, `*wayland.Window`, `*wasm.Window`). For tests or a custom loop,
`rasm.HostFuncs` adapts functions:

```go
redraw := false
ctx.SetHost(rasm.HostFuncs{RequestFunc: func() { redraw = true }})
ctx.Request()
fmt.Println(redraw)
```

For timers, set `CanSchedule_: true` and supply an `AfterFunc` that schedules
`f` on the host loop and returns a `rasm.Timer`. Its `Stop` method cancels
the callback. `ctx.TooltipTimeout()` fires a due tooltip immediately in tests.

A custom host can be supplied directly to an app:

```go
opts := app.AppOpts{NewWindow: myWindow}
```

`host.Supported()` reports whether a default host is available. `rasm.NewHeadlessSurface`
implements `rasm.Surface` when you need presentation without a window. See
[Hosts](/guide/hosts) for the platform hosts and the `RASM_HOST` choice.

## Custom drawing

Embed `rasm.Base` and implement `Measure` and `Draw` on the widget itself:

```go
type tile struct{ rasm.Base }

func newTile() *tile {
	w := &tile{}
	rasm.InitBase(w)

	return w
}

func (*tile) Measure(*rasm.Renderer) (int, int) {
	return 80, 40
}

func (w *tile) Draw(rd *rasm.Renderer) {
	if rd.R == nil {
		return
	}
	rd.R.FillRect(float32(w.X), float32(w.Y), float32(w.W), float32(w.H),
		[4]float32{0.2, 0.3, 0.4, 1})
}
```

Store state on the widget and invalidate it when the state changes. `Draw` may
run once per damaged region, so it should paint without advancing the animation.

Implement `Frame()` for updates after layout. It runs on first display, on
resize and when a request is due. Call `w.Invalidate()` after a visible change
and `w.RequestFrame(16*time.Millisecond)` to schedule the next update.
For input, implement methods such as `Press(e *rasm.InputEvent) int` and use
`e.Lx` and `e.Ly` for widget-local coordinates.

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
if _, err := ctx.Render(src, 320, 200, true); err != nil {
    panic(err)
}
src.DetachSink()
```

GL and Vulkan are native presenters chosen by the host plan; both are pure Go
and require `linux`:

```go
import (
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/gl"
)

back, err := gl.New()
if err != nil {
    return // no EGL driver or display
}
defer back.Close()

src := gpu.NewRaster(320, 200)
src.SetFont(rasm.FontFamily(), 0)
src.AttachSink(back.Sink())
if _, err := ctx.Render(src, 320, 200, true); err != nil {
    panic(err)
}

frame := make([]uint32, 320*200)
err = back.ReadFrame(frame) // top-down 0x00RRGGBB
```

`vulkan.New()` has the same shape and requires Vulkan 1.3. For the window
path (X11, or the Wayland dmabuf/readback paths), let the host own the presenter instead of
attaching manually:

```bash
RASM_GPU=gl go run ./cmd/demo -mode ui
RASM_GPU=vulkan go run ./cmd/demo -mode ui
RASM_GPU=software go run ./cmd/demo -mode ui
```

Use `host.SetRenderer` before opening a window to force a renderer.
`win.RendererName()` reports the attached renderer. The concrete X11 and
Wayland windows also expose `SetGPU` and `SetRenderer`. A window that already presents through a host must not have
a second sink attached. `webgl.New(canvasID)` is the browser equivalent and needs
`GOOS=js GOARCH=wasm`. See [Renderers](/guide/renderers) for capabilities,
configs and the parity rules.

## Widget primitives

Rasm's drawing primitives are methods on the frame's renderer:

```go
r := gpu.NewRaster(200, 60)
rd := rasm.NewRenderer()
rd.BeginFrame(r, 200, 60)
defer rd.EndFrame()

th := rasm.ActiveTheme()
w := rasm.WidgetState(&th.Regular, 0)

rect := rasm.Rect{Xmin: 20, Ymin: 20, Xmax: 140, Ymax: 48}
rd.WidgetBut(&w, rect, 0, rasm.CnrAll)
rd.TextIn(rect, "Button", th.Text, rasm.AlignCenter, false)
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
- [Contributing](/guide/contributing)

# Using a context and raster directly {#raw-rasm-and-gpu}

Use a context directly for headless rendering or custom window integration.

## Build a tree

Import `widgets/button`, `widgets/column`, `widgets/flex`, and `widgets/text`.

```go
root := rasm.Init(&column.Column{Padding: 12})

label := rasm.Init(&text.Text{String: "Draft"})
button := rasm.Init(&button.Button{String: "Save"})

root.Add(label)
root.Add(button)
```

`Add` attaches a child to the tree. A fresh child initializes at its final address.
For custom widgets, call `rasm.InitBase(w)` in `Init()` to bind the embedded base.

Class names match Rasm's widgets: `column`, `row`, `panel`, `tabs`,
`scroll`, `button`, `text`, `number`, `textfield`, `dropdown`, `list`, `tree`,
`gridview`, and so on. Set properties with typed methods:

```go
label.SetText("Saved")
button.SetText("Save again")
root.SetItem(button, flex.Item{Grow: 1})
panel.SetCollapsed(true)
tree.SetHeaders([]string{"Name", "Kind"})
```

Each plugin provides functions or methods for its own properties. For example,
use `area.RegionSetSize`, `browser.SetDir`, `gradient.SetActive`, or
`meter.SetBounds` to update a widget. Read values with typed getters such as
`browser.Result()`, `node.Pos()`, and `button.TextValue()`.

## Render headlessly

```go
r := gpu.NewRaster(480, 360)
ctx := rasm.NewContext(root)
defer ctx.Free()

if _, err := ctx.Render(r, 480, 360, true); err != nil {
    panic(err)
}
```

`Context` manages the tree, input, popups, damage, animation, undo, and frame
bookkeeping through embedded internal subsystems. It uses `RD` for measurement
and dispatch. Each `Context.Render` creates a renderer with that frame's
raster and clip state, then clears the raster reference at `EndFrame`.

Contexts share default settings and caches across the process. You can override
only the theme and scale per context. All contexts share fonts and other
defaults. For one-off drawing, make a renderer with
`rasm.NewRenderer()` and call `BeginFrame`.

`ctx.Render` returns the number of regions drawn. Pass `true` for `full` on
the first call to draw everything. Pass `false` on later calls to draw only
damaged rectangles.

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
duration. `Window.RenderNow` renders once without entering the loop.

For a manually created context, set `ctx.NewWindow = host.NewWindow` to let
the inspector open a window. Call `menu.Bind(ctx)` to open context menus on
secondary clicks. `(*app.App).NewWindow` configures both by default.

To connect a [path field](/components/path-field) to a custom picker, set
`OnBrowse` and call `field.SetValue(path)` when the user chooses a path.

## The host seam

A context communicates with its window through `rasm.Host`. Headless contexts use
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

The platform windows `*x11.Window`, `*wayland.Window`, and `*wasm.Window`
implement this interface through `rasm.HostWindow`. For tests or a custom loop,
`rasm.HostFuncs` adapts functions:

```go
redraw := false
ctx.SetHost(rasm.HostFuncs{RequestFunc: func() { redraw = true }})
ctx.Request()
fmt.Println(redraw)
```

For timers, set `CanSchedule_: true` and supply an `AfterFunc` that schedules
`f` on the host loop and returns a `rasm.Timer`. Its `Stop` method cancels
the callback. Use `tooltip.Show(ctx)` from `widgets/tooltip` to display a hint immediately in tests.

Pass your custom host's window factory directly to the app:

```go
a := app.New()
a.WindowFactory = myWindow
```

`host.Supported()` reports whether a default host is available. `rasm.NewHeadlessSurface`
implements `rasm.Surface` when you need presentation without a window. See
[Hosts](/guide/hosts) for the platform hosts and the `RASM_HOST` choice.

## Custom drawing

Embed `rasm.Base` and implement `Layout` and `Draw` on the widget itself:

```go
type tile struct{ rasm.Base }

func newTile() *tile {
	w := &tile{}
	rasm.InitBase(w)

	return w
}

func (*tile) Layout(
	rd *rasm.Renderer, _ rasm.Constraints,
) (float32, float32) {
	return 4 * rd.LayoutUnit(), 2 * rd.LayoutUnit()
}

func (w *tile) Draw(rd *rasm.Renderer) {
	if rd.R == nil {
		return
	}
	rd.R.FillRect(float32(w.X), float32(w.Y), float32(w.W), float32(w.H),
		[4]float32{0.2, 0.3, 0.4, 1})
}
```

The tile returns its preferred size. `rasm.Layout` keeps the result within
the parent's minimum and maximum width and height in pixels. Use
`rasm.Tight(width, height)` to fix both dimensions. Set a maximum to
`rasm.Unbounded` to let the child choose that dimension.

For example, a vertical stack with a fixed width can give each child as
much height as it needs:

```go
func (s *stack) Layout(
	rd *rasm.Renderer, c rasm.Constraints,
) (float32, float32) {
	childSize := rasm.Constraints{
		MinWidth: c.MaxWidth, MaxWidth: c.MaxWidth, MaxHeight: rasm.Unbounded,
	}
	var y float32
	for _, child := range s.ChildBases() {
		if child.Visible() {
			_, h := rasm.Layout(child, rd, childSize)
			rd.Position(child, 0, y)
			y += h
		}
	}
	return c.MaxWidth, y
}
```

`rd.Position` takes offsets from the parent's top left. Rasm adds the
parent's window coordinates after layout. Use `Placed(rd *rasm.Renderer)`
for work that needs the final pixel bounds.

Use `rasm.NaturalAtWidth(child, rd, width)` to check a preferred size
without moving the child. If the parent allows a range of widths, Rasm
first asks for a preferred width. It then lays out the widget at the
chosen width. Keep `Layout` free of changes to the child list. For example,
a virtual list builds its visible rows in `Placed`.

Text inherits the parent's `FontScale` during layout and drawing.
Use `SetFontScale(1)` for the default font size or `SetFontScale(0)` to
inherit the parent's scale.

Use `rd.LayoutUnit()` and `rd.LayoutPad()` for UI-scaled sizes.
For a standard row with text, use `rd.RowHeight()` to fit the line height.
Rasm rounds the edges of each `rasm.Rect` to get `X`, `Y`, `W`, and `H`
for drawing and input. Adjacent children share the same rounded edge.
Call `rect.Snap()` when you need an `image.Rectangle` for custom drawing.

Store state on the widget and invalidate it when the state changes. `Draw` may
run once per damaged region, so it should paint without advancing the animation.

Implement `Frame()` for updates after layout. It runs on first display, on
resize and when a request is due. Call `w.Invalidate()` after a visible change
and `w.RequestFrame(16*time.Millisecond)` to schedule the next update.
For input, implement methods such as `Press(e *input.Event) int` and use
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
polygons, gradients, images, text, meshes, and the widget base shapes.

Import `image/png` to load `.png` files. Use `LoadFile` for a path or
`Decode` for bytes. Then draw the frame's pixmap:

```go
var images imbuf.Decoders
ib, err := images.LoadFile("scene.png", 800, 600)
if err != nil {
    return // unsupported, corrupt, or unreadable
}
r.DrawImage(0, 0, float32(ib.X), float32(ib.Y), ib.Pixmap(0), nil, 1, 0)
```

`ib.Pixmap` gives each frame a stable `gpu.PixmapKey`. After you edit pixels
in place, call `ib.Rekey()` before you request the next pixmap. If you build
a `gpu.Pixmap` directly, set `Key` to `gpu.NewPixmapKey()` whenever the
pixels change. Leave `Key` at its zero value to upload pixels on every draw.

`images.Probe` reads a header without decoding pixels. To read one frame
of an animation, select a [decoder](media.md) with
`images := imbuf.NewDecoders(gif.Decoder())` and call `images.DecodeFrame`.

## Use a renderer directly

The raster is the default renderer. To send the same draw calls to another
backend, attach its `gpu.Sink` to a source raster and render the context into
that source. The sink receives the draw calls. The source raster supplies
coordinates without storing the rendered pixels.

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

The host plan can select GL or Vulkan for native presentation. Both presenters
use pure Go and require `linux`. For GL, use an app window's context
or [create a context with a GPU owner](/guide/renderers#h1-headless):

```go
import (
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/gl"
)

back, err := gl.New(ctx.GPU())
if err != nil {
    return // no EGL driver or display
}
defer back.Close()

src := gpu.NewRaster(320, 200)
src.SetFont(ctx.FontFamily(), 0)
src.AttachSink(back.Sink())
if _, err := ctx.Render(src, 320, 200, true); err != nil {
    panic(err)
}

frame := make([]uint32, 320*200)
err = back.ReadFrame(frame) // top-down 0x00RRGGBB
```

`vulkan.New()` follows the same pattern and requires Vulkan 1.3. For X11
windows and both Wayland paths, `dmabuf` and readback, let the host manage
the presenter instead of attaching it manually:

```bash
RASM_GPU=gl go run ./cmd/demo -mode ui
RASM_GPU=vulkan go run ./cmd/demo -mode ui
RASM_GPU=software go run ./cmd/demo -mode ui
```

Use `host.Options{Renderer: "software"}.NewWindow` to force software for one window.
`win.RendererName()` reports the attached renderer. The concrete X11 and
Wayland windows also expose `SetGPU` and `SetRenderer`. A window that already presents through a host must not have
a second sink attached. `webgl.New(canvasID)` is the browser equivalent and needs
`GOOS=js GOARCH=wasm`. See [Renderers](/guide/renderers) for capabilities,
configurations, and the parity rules.

## Widget primitives

Use `widgets/button` for button backgrounds and `widgets/text` for aligned captions:

```go
r := gpu.NewRaster(200, 60)
rd := rasm.NewRenderer()
rd.BeginFrame(r, 200, 60)
defer rd.EndFrame()

th := rd.ThemeSnapshot()
w := rasm.WidgetState(&th.Regular, 0)

rect := rasm.Pixels(20, 20, 120, 28)
button.DrawBackground(rd, &w, rect, 0, rasm.CnrAll)
caption := rasm.Init(&text.Text{String: "Button", Align: rasm.AlignCenter})
rasm.Arrange(caption, 20, 20, 120, 28, rd)
rasm.DrawTree(caption, rd)
```

A renderer draws only between `BeginFrame` and `EndFrame`. Outside a frame,
`Window.Renderer()` returns a renderer without a raster. You can still measure
text with `rd.TextWidth` and `rd.FontSize`.

Use these primitives to port a widget or draw a custom editor body.
Keep the theme colors and unit-based rectangles.

## Next

- [Hosts](/guide/hosts)
- [Renderers](/guide/renderers)
- [Examples Tour](/guide/examples)
- [Contributing](/guide/contributing)

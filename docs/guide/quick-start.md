# Quick Start

This is the smallest useful application: a window, a label and a button.

::: example hello
:::

Run it from a directory with a `go.mod` that requires the library:

```bash
go run .
```

The docs program calls `example.Run` after building the app: it opens the
window normally, and writes the PNG when the docs generator sets
`BUI_DOCS_RENDER`. In your own program import
`github.com/emad-elsaid/bui-go/builtin` once (it registers the standard widget
plugins), call `app.Run()` and drop the `docs/examples/example` import.

You should see a 380x170 window with a bold label and a Blender-style button.
Clicking the button prints `clicked`.

## What `NewApp` did

`ui.NewApp` is a shortcut for the common case:

1. Creates a `column` root with Blender's default padding and spacing.
2. Creates a `kit.Context` for that root.
3. Calls `ui.Bind`, which enables delivery and routes menu/hotkey callables.
4. Returns an `*ui.App` that can open a window, run the loop or render headlessly.

## Headless version

No display is needed to render a frame:

```go
app := ui.NewApp("Hello", [2]int{420, 320}, ui.AppOpts{},
	ui.Label("Hello, BUI", ui.LabelOpts{}),
)
defer app.Close()

raster := app.RenderRaster(420, 320, true)
_ = raster // inspect raster.Pixels() or encode raster.Image()
```

`RenderRaster` keeps the frame buffer on the app, so later calls redraw only
what changed. This is the basis of [headless testing](/guide/testing).

## Manual version

If you do not want `App`, build the same thing yourself. Import the host bundle
once so `kit.NewWindow` has a factory:

```go
import (
	_ "github.com/emad-elsaid/bui-go/kit/host"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
)

root := ui.Column(ui.StackOpts{},
	ui.Label("Hello", ui.LabelOpts{}),
)
ctx := kit.NewContext(root)
ui.Bind(ctx)
defer ui.Unbind(ctx)

win, err := kit.NewWindow("Hello", ctx, 420, 320)
if err != nil {
	panic(err) // e.g. no DISPLAY and no WAYLAND_DISPLAY
}
defer win.Free()
win.Show()
win.Run()
```

`kit/host` prefers Wayland and falls back to X11/XWayland, then headless.
`BUI_HOST=wayland` or `BUI_HOST=x11` forces one. Renderers are automatic:
`BUI_GPU=software` opts out, while `gl`, `vulkan`/`vk` and `webgl` force a
specific presenter. See [Hosts](/guide/hosts) and
[Renderers](/guide/renderers).

This is the form used by `cmd/demo -mode ui`. See [Raw kit and gpu](/guide/raw-kit)
for the lower-level version.

## Next

- [Mental Model](/guide/mental-model)
- [Layout](/guide/layout)
- [Widgets](/guide/widgets)

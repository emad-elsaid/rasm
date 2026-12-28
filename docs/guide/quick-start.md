# Quick start

Build a Go app with a button that updates a badge. Try it in the browser,
or [install the module](/guide/installation) and save the same code as `main.go`.

::: example hello
:::

Run `go mod tidy` and `go run .`. In the 380x170 window, click the button
to change the badge from **Ready** to **Hello, Rasm**.

## What `NewWindowWith` did

`a.NewWindowWith` is a shortcut for the common case:

1. Creates a `rasm.Context` and initializes the root widget. Each container
   initializes its children as it attaches them.
2. Calls `menu.Bind` to route menu actions and hotkeys to their callbacks.
3. Returns an `*app.Window` that can open a native window or render headlessly.

## Headless version

Use `RenderRaster` to draw a frame without a display:

```go
a := app.New()
window := a.NewWindowWith("Hello", [2]int{420, 320}, app.Opts{},
	&badge.Badge{Caption: text.Text{Text: "Hello, Rasm"}},
)
defer a.Close()

raster := window.RenderRaster(420, 320, true)
_ = raster // inspect raster.Pixels() or encode raster.Image()
```

`RenderRaster` keeps the frame buffer on the window, so later calls redraw only
what changed when `full` is `false`. Pass `true` to force a full redraw. This is the
basis of [headless testing](/guide/testing). When the window finishes closing,
it clears `window.Raster`. You can still read the frame through `raster`.

## Manual version

To manage the window yourself, use the host bundle directly:

```go
import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/host"
	"github.com/emad-elsaid/rasm/widgets/badge"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/text"
)

status := &badge.Badge{Caption: text.Text{Text: "Hello"}}
root := &column.Column{Content: []rasm.Widget{status}}
ctx := rasm.NewContext(root)
defer ctx.Free()
menu.Bind(ctx)
defer rasm.Unbind(ctx)

win, err := host.NewWindow("Hello", ctx, 420, 320)
if err != nil {
	panic(err) // e.g. no DISPLAY and no WAYLAND_DISPLAY
}
defer win.Free()
win.Show()
if err := win.Run(); err != nil {
    panic(err)
}
```

`host` prefers Wayland and falls back to X11/XWayland, then headless.
`RASM_HOST=wayland` or `RASM_HOST=x11` forces one. Renderers are automatic:
`RASM_GPU=software` opts out, while `gl`, `vulkan`/`vk` and `webgl` force a
specific presenter. See [Hosts](/guide/hosts) and
[Renderers](/guide/renderers).

This is the form used by `cmd/demo -mode ui`. See [Raw Rasm and gpu](/guide/raw-rasm)
for the lower-level version.

## Next

- [Build a to-do app](/guide/first-app): the step-by-step learning path
- [How the pieces fit](/guide/how-it-fits)
- [Mental Model](/guide/mental-model)
- [Layout](/guide/layout)
- [Widgets](/guide/widgets)

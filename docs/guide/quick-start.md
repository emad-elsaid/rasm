# Quick start

Build an app with a window, a label, and a button.

::: example hello
:::

The live example uses `example.Run` to connect to the page. For a native
window, [install the module](/guide/installation), save this as `main.go`
and run `go run .`:

```go
package main

import (
	"fmt"
	"log"

	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/label"
)

func main() {
	a := app.New()
	root := column.New(column.Opt{Padding: 18, Spacing: new(12)},
		label.New("Hello, Rasm", label.Opt{Bold: true}),
		button.New("Click me", button.Opt{
			OnClick: func() { fmt.Println("clicked") },
		}),
	)
	a.NewWindowWith("Hello", [2]int{380, 170}, app.Opts{}, root)
	defer a.Close()
	if err := a.Run(); err != nil {
		log.Print(err)
	}
}
```

You should see a 380x170 window with a bold label and a Blender-style button.
Clicking the button prints `clicked`.

## What `NewWindowWith` did

`a.NewWindowWith` is a shortcut for the common case:

1. Creates a `rasm.Context` with the widget you supplied as its root.
2. Calls `menu.Bind` to route menu actions and hotkeys to their callbacks.
3. Returns an `*app.Window` that can open a native window or render headlessly.

## Headless version

Use `RenderRaster` to draw a frame without a display:

```go
a := app.New()
window := a.NewWindowWith("Hello", [2]int{420, 320}, app.Opts{},
	label.New("Hello, Rasm", label.Opt{}),
)
defer a.Close()

raster := window.RenderRaster(420, 320, true)
_ = raster // inspect raster.Pixels() or encode raster.Image()
```

`RenderRaster` keeps the frame buffer on the window, so later calls redraw only
what changed when `full` is `false`. Pass `true` to force a full redraw. This is the
basis of [headless testing](/guide/testing).

## Manual version

To manage the window yourself, use the host bundle directly:

```go
import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/host"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/menu"
)

root := column.New(column.Opt{}, label.New("Hello", label.Opt{}))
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

# Quick Start

This is the smallest useful application: a window, a label and a button.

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

	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
)

func main() {
	app := app.NewAppWith("Hello", [2]int{380, 170}, app.AppOpts{
		Padding: new(18),
		Spacing: new(12),
	},
		label.New("Hello, BUI", label.Opt{Bold: true}),
		button.New("Click me", button.Opt{OnClick: func() { fmt.Println("clicked") }}),
	)
	defer app.Close()
	if err := app.Run(); err != nil {
		log.Print(err)
	}
}
```

You should see a 380x170 window with a bold label and a Blender-style button.
Clicking the button prints `clicked`.

## What `NewAppWith` did

`app.NewAppWith` is a shortcut for the common case:

1. Creates a `column` root with Blender's default padding and spacing.
2. Creates a `kit.Context` for that root.
3. Calls `menu.Bind`, which enables delivery and routes menu/hotkey callables.
4. Returns an `*app.App` that can open a window, run the loop or render headlessly.

## Headless version

No display is needed to render a frame:

```go
app := app.NewAppWith("Hello", [2]int{420, 320}, app.AppOpts{},
	label.New("Hello, BUI", label.Opt{}),
)
defer app.Close()

raster := app.RenderRaster(420, 320, true)
_ = raster // inspect raster.Pixels() or encode raster.Image()
```

`RenderRaster` keeps the frame buffer on the app, so later calls redraw only
what changed when `full` is `false`; `true` forces a full redraw. This is the
basis of [headless testing](/guide/testing).

## Manual version

If you do not want `App`, build the same thing yourself with the host bundle:

```go
import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/menu"
)

root := column.New(column.Opt{}, label.New("Hello", label.Opt{}))
ctx := kit.NewContext(root)
defer ctx.Free()
menu.Bind(ctx)
defer kit.Unbind(ctx)

win, err := host.NewWindow("Hello", ctx, 420, 320)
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

- [Build a to-do app](/guide/first-app) — the step-by-step learning path
- [How the pieces fit](/guide/how-it-fits)
- [Mental Model](/guide/mental-model)
- [Layout](/guide/layout)
- [Widgets](/guide/widgets)

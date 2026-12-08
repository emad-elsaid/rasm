# Quick Start

This is the smallest useful application: a window, a label and a button.

```go
package main

import (
	"fmt"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	if !kit.Supported() {
		panic("no X11 display; set DISPLAY")
	}

	app := ui.NewApp("Hello", [2]int{420, 320}, ui.AppOpts{},
		ui.Label("Hello, BUI", ui.LabelOpts{Bold: true}),
		ui.Button("Click me", ui.ButtonOpts{
			OnClick: func() { fmt.Println("clicked") },
		}),
	)
	defer app.Close()
	app.Run()
}
```

Run it from a directory with a `go.mod` that requires the library:

```bash
go run .
```

You should see a 420x320 window with a bold label and a Blender-style button.
Clicking the button prints `clicked`.

## What `NewApp` did

`ui.NewApp` is a shortcut for the common case:

1. Creates a `column` root with Blender's default padding and spacing.
2. Creates a `kit.Context` for that root.
3. Calls `ui.Bind`, so component callbacks receive kit events.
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

If you do not want `App`, build the same thing yourself:

```go
root := ui.Column(ui.StackOpts{},
	ui.Label("Hello", ui.LabelOpts{}),
)
ctx := kit.NewContext(root)
ui.Bind(ctx)
defer ui.Unbind(ctx)

win := kit.NewWindow(ctx, "Hello", 420, 320)
if win == nil {
	panic("cannot open a window")
}
defer win.Free()
win.Show()
win.Run()
```

This is the form used by `cmd/uidemo`. See [Raw kit and gpu](/guide/raw-kit)
for the lower-level version.

## Next

- [Mental Model](/guide/mental-model)
- [Layout](/guide/layout)
- [Widgets](/guide/widgets)

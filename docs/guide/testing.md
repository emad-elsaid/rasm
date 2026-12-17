# Headless Testing

Feature examples use `github.com/emad-elsaid/bui-go/ui/widgets`.

Every context can render without a display. That is how the project tests
widgets, input and pixels.

Production `kit` imports no widget plugin. Tests import the widget packages
they construct, like any other code.

## Render a frame

```go
app := ui.NewAppWith("test", [2]int{320, 200}, ui.AppOpts{},
	widgets.Label("hello"),
)
defer app.Close()

raster := app.RenderRaster(320, 200, true)
if raster == nil {
	t.Fatal("no raster")
}
```

With a manual context:

```go
root := ui.Column(widgets.Label("hello"))
ctx := kit.NewContext(root)
defer ctx.Free()
ui.Bind(ctx)
defer ui.Unbind(ctx)

raster := gpu.NewRaster(320, 200)
ctx.Configure(320, 200)
ctx.Render(raster, 320, 200, true)
```

## Click a widget

Keep a reference to the node, render once so it has a rect, then drive input:

```go
clicked := false
button := widgets.Button("Go", widgets.ButtonOpts{
	OnClick: func() { clicked = true },
})
app := ui.NewAppWith("test", [2]int{320, 200}, ui.AppOpts{}, button)
defer app.Close()

app.RenderRaster(320, 200, true)

x := button.X + button.W/2
y := button.Y + button.H/2
app.Ctx.Press(x, y, 0)
app.Ctx.Release(x, y, 0)

require.True(t, clicked)
```

`Press`, `Release` and `Motion` take `(x, y, mods)`. They default to the left
button; set `ctx.NextButton` before the call for another button. `ctx.Key(text,
keysym, mods)` and `ctx.Wheel(x, y, delta, mods)` cover the rest.

## Sample pixels

```go
px := raster.Pixels()
width := raster.Width()
p := px[y*width+x]

r := p >> 16 & 0xff
g := p >> 8 & 0xff
b := p & 0xff
```

Compare against `kit.ActiveTheme()` colors or known values. Allow a small
tolerance for antialiased edges.

## Keep tests deterministic

```go
enabled := kit.AnimationsEnabled()
t.Cleanup(func() { kit.SetAnimations(enabled) })
kit.SetAnimations(false)
require.True(t, app.Ctx.SetTheme("dark"))
app.Ctx.SetScale(1)
```

Global state (the theme default, scale, fonts) is
process-wide. Tests that change it should restore it with `t.Cleanup` and avoid
running concurrently with tests that depend on those settings. `-count=1`
disables the test cache; it does not isolate tests within a package.
A context's own theme is per context.

## Golden frames

The project hashes the frame buffer for pixel-exact tests. The test helper
`frameHash` in `gpu/raster_test.go` shows the encoding; keep the expected hash
inline in the test and regenerate it only for an intentional rendering change.
For antialiased or font-dependent scenes, prefer targeted pixel samples over a
whole-frame hash.

## Parallel contexts

Give each context its own raster and goroutine. Use `sync.WaitGroup` to
finish both frames before reading pixels or freeing the contexts:

```go
var wg sync.WaitGroup
wg.Go(func() { ctxA.Render(ra, 800, 600, true) })
wg.Go(func() { ctxB.Render(rb, 800, 600, true) })
wg.Wait()
```

Run those tests under `go test -race`. A single context must stay on one
goroutine. Shared caches (fonts, icons, images, the animation clock) are
synchronized internally.

## Fuzzing

Run each target in its owning package:

```bash
go test ./core -run '^$' -fuzz '^FuzzParseExpr$' -fuzztime 10s
go test ./kit/widgets/screen -run '^$' -fuzz '^FuzzParseThemeJSON$' -fuzztime 10s
go test ./gpu/imbuf -run '^$' -fuzz '^FuzzDecode$' -fuzztime 10s
```

These exercise expressions, screen-layout JSON and image decoders respectively.
Their seed corpora run with the normal test suite.

## Test the callback, not the window

A headless test does not need the X11 loop. Render, press, release, then assert
on your own state or on typed getters such as `n.TextValue()` or
`filebrowser.FBResultAt` (from `kit/widgets/filebrowser`). This keeps tests fast
and works in CI without a display.

## Next

- [Raw kit and gpu](/guide/raw-kit)
- [Troubleshooting](/guide/troubleshooting)

# Troubleshooting

Find your symptom to check your display, build settings, or app code.

## `NewWindow` returns an error

Rasm couldn't open a display or host. The error wraps the cause:

```go
win, err := host.NewWindow("Title", ctx, 800, 600)
if err != nil {
	return err
}
defer win.Free()
```

Set `DISPLAY`, start a Wayland session, import the `host` bundle, or use
headless rendering with `App.RenderRaster` or `Context.Render`.
Use `host.Supported()` for a quick pre-check.

## The window is blank

- Call `win.Show()`.
- Call `win.Run()` or use `win.RenderNow()` for one frame.
- With a manual context, call `menu.Bind(ctx)` before `NewWindow` so menu
  commands and hotkeys invoke their callbacks.
- Make sure the root has children and a size. An all-zero tree draws nothing.

## Clicks do nothing

- Rendering alone doesn't deliver input. Run the window loop or
  [simulate a click](/guide/testing#click-a-widget) in a headless test.
- Check `Opt.Disabled` / `Opt.Hidden`.
- Check the coordinates are inside the node's rect after layout.
- A popup or another node might cover the widget. Use `ctx.HitAt(x, y)` to
  see what's under the pointer.
- In tests, call `ctx.Configure(w, h)` and render once before pressing.

## Everything is tiny or huge

The unit depends on DPI and scale:

```go
ctx.SetScale(1.0)
unit := ctx.Unit()
```

Use widget units for `Rows`, `Height`, `Tile`, and `Size`. Use pixels only for
explicit `Padding` and `Spacing`.

## A child stays small {#a-child-does-not-grow}

- Rows give each child one share by default. Use `flex.Item{}` for natural width.
- Columns keep natural heights by default. Call `parent.SetItem(child, flex.Item{Grow: 1})` to use spare height.
- In a flex container, set `Grow` on the child with `parent.SetItem`.

## Text is missing or the wrong size

- `ctx.SetFont("")` restores the default family.
- `ctx.SetFontSize` clamps the size to `6..48`.
- Rasm searches registered and system fonts for missing glyphs. A missing font
  file isn't an error.
- Changing the font or scale resets measurements for that context.

## Images are blank

- Check the path and that the source exists.
- `ImageSize` becomes available after the decoder reads the header. The first
  frame may be empty while decoding.
- `Frame` holds one frame. Set it to `nil` to play an animation.
- `Fit` affects the drawn rect, not the decoded size.

## Video is black

If `node.Video().State()` is `video.Error`, inspect
`node.Video().Err()`. Check that the source is a non-fragmented H.264 MP4
and that the reader is still open and supports seeking from both ends.

## Tests are order-dependent

Create a fresh context for each test. To check for leaked state, run each test twice
in the same process:

```bash
go test -count=2 .
```

`-count=1` bypasses the test cache but doesn't isolate tests in a package.

## Docs fail to build

```bash
cd docs
npm ci
npm run build
```

- Dead links fail the build. Add the page or fix the path.
- The VitePress `base` is `/`. If you deploy under a subdirectory,
  set `base` in `docs/.vitepress/config.mjs` to match that path.
- Node and npm are only needed for the docs.

## Still stuck

Read the closest demo under `cmd/`, then the package doc:

```bash
go doc ./app
go doc .
```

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
rasm.SetScale(1.0)
unit := rasm.Unit()
```

Use widget units for `Rows`, `Height`, `Tile`, and `Size`. Use pixels only for
explicit `Padding` and `Spacing`.

## A child stays small {#a-child-does-not-grow}

- `Weight` 0 means the default share of 1, not zero width.
- Use `Fixed: true` for natural width.
- Use `Fill: true` to grow into a column's spare height.
- A parent with `Align: true` packs children instead of spreading them.

## Text is missing or the wrong size

- `rasm.SetFont("")` restores the default family.
- `rasm.SetFontSize` clamps the size to `6..48`.
- Rasm searches registered and system fonts for missing glyphs. A missing font
  file isn't an error.
- Changing font or scale resets measurements. Force a reload by creating the
  context after the change.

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

Prefer `ctx.SetTheme` and `ctx.SetScale` for local changes. Restore process-wide
settings with `t.Cleanup`. To check for leaked state, run each test twice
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
- The VitePress `base` is `/rasm/`. Change it in
  `docs/.vitepress/config.mjs` if you deploy elsewhere.
- Node and npm are only needed for the docs.

## Still stuck

Read the closest demo under `cmd/`, then the package doc:

```bash
go doc ./app
go doc .
```

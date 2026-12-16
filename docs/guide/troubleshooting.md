# Troubleshooting

Feature examples use `github.com/emad-elsaid/bui-go/ui/media`.

## `NewWindow` returns an error

There is no usable display or host. The error wraps the cause:

```go
win, err := host.NewWindow("Title", ctx, 800, 600)
if err != nil {
	return err
}
defer win.Free()
```

Set `DISPLAY`, start a Wayland session, import the `kit/host` bundle, or use
headless rendering (`App.RenderRaster` / `Context.Render`). `host.Supported()` is
still the cheap pre-check.

## The window is blank

- Call `win.Show()`.
- Call `win.Run()` (or `win.RenderNow()` for one frame).
- With a manual context, call `ui.Bind(ctx)` before `NewWindow` so menu items
  and hotkeys reach their callables.
- Make sure the root has children and a size; an all-zero tree draws nothing.

## Clicks do nothing

- Rendering alone does not deliver input. Run the window loop or
  [simulate a click](/guide/testing#click-a-widget) in a headless test.
- Check `Opts.Disabled` / `Opts.Hidden`.
- Check the coordinates are inside the node's rect after layout.
- A widget may be covered by a popup or another node; use `ctx.HitAt(x, y)` to
  see what is under the pointer.
- In tests, call `ctx.Configure(w, h)` and render once before pressing.

## Everything is tiny or huge

The unit depends on DPI and scale:

```go
kit.SetScale(1.0)
unit := kit.Unit()
```

Use widget units for `Rows`, `Height`, `Tile` and `Size`; use pixels only for
explicit `Padding` and `Spacing`.

## A child does not grow

- `Weight` 0 means the default share of 1, not zero width.
- Use `Fixed: true` for natural width.
- Use `Fill: true` to grow into a column's spare height.
- A parent with `Align: true` packs children instead of spreading them.

## Text is missing or the wrong size

- `kit.SetFont("")` restores the default family.
- `kit.SetFontSize` is clamped to `6..48`.
- Missing glyphs fall back through registered and system fonts; an absent font
  file is not an error.
- Changing font or scale resets measurements; force a reload by creating the
  context after the change.

## Images are blank

- Check the path and that the source exists.
- `ImageSize` is only available after the header has been read; the first frame
  may be empty while decoding.
- `Frame` holds one frame; `nil` plays an animation.
- `Fit` affects the drawn rect, not the decoded size.

## Video is black

If `media.VideoState(node)` is `kit.VideoError`, inspect
`media.VideoPlayer(node).Err()`. Check that the source is a readable,
non-fragmented H.264 MP4 and that the path exists in the widget’s `FS`.

## Tests are order-dependent

Prefer `ctx.SetTheme` and `ctx.SetScale` for local changes. Restore process-wide
settings with `t.Cleanup`. To check for leaked state, run each test twice
in the same process:

```bash
go test -count=2 ./kit
```

`-count=1` bypasses the test cache but does not isolate tests in a package.

## Docs fail to build

```bash
cd docs
npm ci
npm run build
```

- Dead links fail the build; add the page or fix the path.
- The VitePress `base` is `/bui-go/`; change it in
  `docs/.vitepress/config.mjs` if you deploy elsewhere.
- Node and npm are only needed for the docs.

## Still stuck

Read the closest demo under `cmd/`, then the package doc:

```bash
go doc ./ui
go doc ./kit
```

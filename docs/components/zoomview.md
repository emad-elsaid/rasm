# `zoomview.New`

Inspect an image or a widget subtree at 10–1600% magnification. The view
scales the child's natural bounds and local UI metrics. Its rulers stay fixed
and its annotations follow the content. Pass a container as the child to
compose several widgets.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `zoomview.New` | `rasm.Widget, zoomview.Opt` | Creates a `*zoomview.ZoomView`. A `nil` child gives an empty workspace. |
| `zoomview.Opt.Opt` | `rasm.Opt` | Shared sizing and event options. |
| `zoomview.Opt.Zoom` | `float64` | Initial magnification. Zero defaults to 1. |
| `zoomview.Opt.Rulers` | `bool` | Show the top and left rulers in unzoomed pixels. |
| `zoomview.Opt.GuidesX`, `GuidesY` | `[]float64` | Initial vertical and horizontal snap positions. |
| `zoomview.Opt.OnMeasure` | `func(zoomview.Point, zoomview.Point, float64)` | Receives both endpoints and their Euclidean distance on release. |
| `zoomview.Opt.OnSelect` | `func(zoomview.Selection)` | Receives a copy of the closed polygon. Use `Contains` to test points. |

## Interaction

Wheel or pinch to zoom. Drag or slide two fingers together to pan. Interactive children
handle their usual clicks. Use the middle button to drag over a control.

| Drag | Action |
|---|---|
| Alt | Measure a line in content pixels. |
| Shift | Select a rectangle in either direction. |
| Ctrl | Trace a freehand lasso. Release to close it. |
| From a ruler | Pull a guide into the view. Box corners and measurement endpoints snap within six screen pixels. |

Click the rulers' shared corner or call `Clear()` to clear the guides, selection,
and measurement. `SetView(dx, dy, zoom)` positions the origin relative to
the content area's top left in screen pixels. `World(x, y)` and `Window(p)`
convert between window and content coordinates. `Selection()` returns the
last committed polygon.

The examples import `github.com/emad-elsaid/rasm/gpu/imbuf/svg` and set
`app.Opts.Images` to `rasm.NewImageCache(svg.Decoder())`.
At high magnification, SVG previews use a raster up to 2048 pixels on
the longer side. Layout, measurements and hit testing keep the full zoom.

## Examples

### Measure an illustration

Measure the mountain against the guides, or draw a selection around its peak.

::: example zoomview
:::

### Browse assets

Choose a thumbnail in the grid to open it in the zoomable preview. Each
illustration starts at 300% with fresh rulers.

::: example zoomview alternate
:::

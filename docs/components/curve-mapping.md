# Curve mapping {#curvemapping}

`github.com/emad-elsaid/rasm/widgets/curvemapping` provides an editable curve graph.
Click to add points, Ctrl-click to add anywhere, drag to move, and press `X`
or `Delete` to remove a selected point.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `points` | `[]curvemapping.CurvePoint` | Initial points with `X` and `Y` coordinates. Pass `nil` for the identity curve. |
| `Channels` | `[]string` | Up to four channel tabs. Pass `nil` for `["C"]`. |
| `Height` | `*float64` | Widget height. Use `nil` for the default of 8 units. |
| `OnChange` | `func(string, []curvemapping.CurvePoint)` | Reports the active channel and points. |
| `Opt` | `rasm.Opt` | Shared widget options. |
| `Align` | `bool` | Join adjacent controls. |
| `Spacing` | `*int` | Gap in pixels. |
| `Padding` | `int` | Inner padding in pixels. |

## Examples

### A single-channel curve

Adjust the curve points to brighten the middle range.

::: example editor-curve
:::

### A curve with channel tabs

Switch between combined, red, green, and blue curves.

::: example editor-curve alternate
:::

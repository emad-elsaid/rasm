# Curve mapping {#curvemapping}

`github.com/emad-elsaid/rasm/widgets/curvemapping` provides an editable curve graph.
Click to add points, Ctrl-click to add anywhere, drag to move, and press `X`
or `Delete` to remove a selected point.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `Initial` | `[]curvemapping.CurvePoint` | Initial points with `X` and `Y` coordinates. Pass `nil` for the identity curve. |
| `Channels` | `[]string` | Up to four channel tabs. Pass `nil` for `["C"]`. |
| `HeightUnits` | `float32` | Graph height, excluding the toolbar. Use zero for the default of 8 units. |
| `OnChange` | `func(string, []curvemapping.CurvePoint)` | Reports the active channel and points. |

After editing `Channels`, call `Redraw()` to update the tabs. Each curve
keeps its points by channel index. The tabs disappear for a single channel.
Use `SetHeight(units)` to resize the graph.

## Examples

### A single-channel curve

Adjust the curve points to brighten the middle range.

::: example editor-curve
:::

### A curve with channel tabs

Switch between combined, red, green, and blue curves.

::: example editor-curve alternate
:::

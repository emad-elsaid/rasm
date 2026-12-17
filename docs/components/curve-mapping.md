# CurveMapping

`github.com/emad-elsaid/bui-go/kit/widgets/colorramp` provides an editable curve graph.
Click to add points, Ctrl-click to add anywhere, drag to move, and press `X`
or `Delete` to remove a selected point.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `points` | `[]curvemapping.CurvePoint` | Initial points (`X`, `Y`); nil uses the identity curve. |
| `Channels` | `[]string` | Channel tabs; nil defaults to `["C"]`, with at most four. |
| `Height` | `*float64` | Widget height; nil keeps the default of 8 units. |
| `OnChange` | `func(string, []curvemapping.CurvePoint)` | Reports the active channel and points. |
| `StackOpt` | `kit.StackOpt` | Shared description, sizing, visibility, spacing, and padding options. |

## Examples

### A single-channel curve

Adjust the curve points to brighten the middle range.

::: example editor-curve
:::

### A curve with channel tabs

Switch between combined, red, green, and blue curves.

::: example editor-curve alternate
:::

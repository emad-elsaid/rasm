# Meter

A gauge that colors a value according to low, high, and optimum thresholds.
The preferred zone uses the theme's progress color. An adjacent zone uses amber, and the farthest zone uses red.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `Value` | `float64` | Current gauge value. |
| `meter.Meter` | `meter.Meter` | Configuration. Use the zero value for defaults. |
| `Vmin`, `Vmax` | `float64` | Optional scale bounds. |
| `LowLimit`, `HighLimit` | `float64` | Thresholds defining the gauge zones. |
| `Target` | `float64` | Value marking the preferred zone. |
| `Tooltip` | `rasm.Widget` | Hint to show on hover. Use `tooltip.Text("…")` for text. |
| `Disabled` | `bool` | start with input turned off. |
| `Hidden` | `bool` | start hidden. |
| `Events` | `bool` | forward raw input events. |
| `ViewEvents` | `bool` | report view changes. |

## Examples

### Default-scale gauge

Show a value in the default range from 0 to 1.

::: example meter
:::

### Custom-scale gauge

Set the preferred zone to 90–100 on a scale from 0 to 100.

::: example meter alternate
:::

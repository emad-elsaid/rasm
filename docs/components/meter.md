# Meter

A gauge that colors a value according to low, high, and optimum thresholds.
The preferred zone uses the theme's progress color. An adjacent zone uses amber, and the farthest zone uses red.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `value` | `float64` | Current gauge value. |
| `meter.Opt` | `meter.Opt` | Configuration. Use the zero value for defaults. |
| `Min`, `Max` | `*float64` | Optional scale bounds. |
| `Low`, `High` | `*float64` | Thresholds defining the gauge zones. |
| `Optimum` | `*float64` | Value marking the preferred zone. |
| `Tooltip` | `rasm.Widget` | Hint to show on hover. Use `tooltip.Text("…")` for text. |
| `Disabled` | `bool` | Shared option: start with input turned off. |
| `Hidden` | `bool` | Shared option: start hidden. |
| `Events` | `bool` | Shared option: forward raw input events. |
| `ViewEvents` | `bool` | Shared option: report view changes. |

## Examples

### Default-scale gauge

Show a value in the default range from 0 to 1.

::: example meter
:::

### Custom-scale gauge

Set the preferred zone to 90–100 on a scale from 0 to 100.

::: example meter alternate
:::

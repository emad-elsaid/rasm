# Meter

A gauge that colors a value according to low, high, and optimum thresholds.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `value` | `float64` | Current gauge value. |
| `meter.Opt` | `meter.Opt` | Configuration. Use the zero value for defaults. |
| `Min`, `Max` | `*float64` | Optional scale bounds. |
| `Low`, `High` | `*float64` | Thresholds defining the gauge zones. |
| `Optimum` | `*float64` | Value marking the preferred zone. |
| `Desc` | `string` | Shared option: tooltip description. |
| `Weight` | `float64` | Shared option: row share. Zero keeps the default. |
| `Fixed` | `bool` | Shared option: use natural row width. |
| `Fill` | `bool` | Shared option: grow into spare column height. |
| `Disabled` | `bool` | Shared option: start with input turned off. |
| `Hidden` | `bool` | Shared option: start hidden. |
| `Events` | `bool` | Shared option: forward raw input events. |
| `ViewEvents` | `bool` | Shared option: report view changes. |
| `Initial` | `map[int]any` | Shared option: initial motion values. |
| `Animate` | `map[int]any` | Shared option: target motion values. |
| `Transition` | `map[string]any` | Shared option: motion transition settings. |

## Examples

### Default-scale gauge

Show a value in a gauge with low, high, and optimum thresholds.

::: example meter
:::

### Custom-scale gauge

Use a smaller scale and place the preferred zone near its upper end.

::: example meter alternate
:::

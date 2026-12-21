# Progress

A determinate progress bar. The drawing clamps its value to 0..1.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `value` | `float64` | Progress fraction. |
| `Text` | `string` | Optional text drawn inside the bar. |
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

### Progress with a percentage

Show a partial value and its matching label.

::: example progress
:::

### Completed progress

Use a full value and a completion message.

::: example progress alternate
:::

# Progress

A determinate progress bar. The drawing clamps its value to 0..1.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `value` | `float64` | Progress fraction. |
| `Text` | `string` | Optional text drawn inside the bar. |
| `Tooltip` | `rasm.Widget` | Hint to show on hover. Use `tooltip.Text("…")` for text. |
| `Disabled` | `bool` | Shared option: start with input turned off. |
| `Hidden` | `bool` | Shared option: start hidden. |
| `Events` | `bool` | Shared option: forward raw input events. |
| `ViewEvents` | `bool` | Shared option: report view changes. |

## Examples

### Progress with a percentage

Show a partial value and its matching label.

::: example progress
:::

### Completed progress

Use a full value and a completion message.

::: example progress alternate
:::

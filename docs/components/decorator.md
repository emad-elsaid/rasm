# Decorator

Blender-style keyframe dot for an animated property.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `Value` | `float64` | Zero means off. Use `1` for on or `checkbox.State(checked)` for a boolean. |
| `Defval` | `float64` | Set `DefaultSet` to use this reset value. Otherwise, reset restores the initial value. |
| `OnChange` | `func(bool)` | Callback with the updated value. |
| `Tooltip` | `rasm.Widget` | Hint to show on hover. Use `tooltip.Text("…")` for text. |
| `Disabled`, `Hidden` | `bool` | Block interaction with the widget or hide it. |
| `Events`, `ViewEvents` | `bool` | forward input or report scroll changes. |

## Examples

### Unkeyed property

Starts without a keyframe.

::: example decorator
:::

### Keyed property

Starts with its keyframe indicator active.

::: example decorator alternate
:::

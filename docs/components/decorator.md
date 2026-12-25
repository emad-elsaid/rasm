# Decorator

Blender-style keyframe dot for an animated property.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `value` | `bool` | Initial keyframe state. |
| `Default` | `*bool` | Reset value. Pass `nil` to reset to `value`. |
| `OnChange` | `func(bool)` | Callback with the updated value. |
| `Tooltip` | `rasm.Widget` | Hint to show on hover. Use `tooltip.Text("…")` for text. |
| `Disabled`, `Hidden` | `bool` | Block interaction with the widget or hide it. |
| `Events`, `ViewEvents` | `bool` | Shared options: forward input or report scroll changes. |

## Examples

### Unkeyed property

Starts without a keyframe.

::: example decorator
:::

### Keyed property

Starts with its keyframe indicator active.

::: example decorator alternate
:::

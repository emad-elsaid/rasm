# Decorator

Blender-style keyframe dot for an animated property.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `value` | `bool` | Initial keyframe state. |
| `Default` | `*bool` | Reset value. Pass `nil` to reset to `value`. |
| `OnChange` | `func(bool)` | Callback with the updated value. |
| `Desc` | `string` | Shared option: tooltip description. |
| `Disabled`, `Hidden` | `bool` | Block interaction with the widget or hide it. |
| `Events`, `ViewEvents` | `bool` | Shared options: forward input or report scroll changes. |
| `Initial`, `Animate` | `map[int]any` | Motion values keyed by animation constants. |
| `Transition` | `map[string]any` | Timing and easing settings. |

## Examples

### Unkeyed property

Starts without a keyframe.

::: example decorator
:::

### Keyed property

Starts with its keyframe indicator active.

::: example decorator alternate
:::

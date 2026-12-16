# Decorator

Blender-style keyframe dot for an animated property.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `value` | `bool` | Initial keyframe state. |
| `Default` | `*bool` | Reset value; nil uses `value`. |
| `OnChange` | `func(bool)` | Callback with the updated value. |
| `Desc` | `string` | Shared option: tooltip description. |
| `Disabled`, `Hidden` | `bool` | Shared options: disable or hide the node. |
| `Weight` | `float64` | Shared option: row share; zero keeps the default. |
| `Fixed`, `Fill` | `bool` | Shared options: keep natural width or fill column height. |
| `Events`, `ViewEvents` | `bool` | Shared options: forward input or report scroll changes. |
| `Initial`, `Animate`, `Transition` | `map[string]any` | Shared motion-property options. |

## Examples

### Unkeyed property

Starts without a keyframe.

::: example decorator
:::

### Keyed property

Starts with its keyframe indicator active.

::: example decorator alternate
:::

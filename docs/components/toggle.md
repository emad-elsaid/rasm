# Toggle

A button that stays pressed while its value is on.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `label` | `string` | Text beside the toggle. |
| `value` | `bool` | Initial pressed state. |
| `Icon` | `*icons.Icon` | Optional icon. |
| `IconOn` | `*icons.Icon` | Optional icon while on. |
| `Flat` | `bool` | Remove the emboss. |
| `Default` | `*bool` | Reset value. Use `nil` to reset to `value`. |
| `OnChange` | `func(bool)` | Callback with the updated value. |
| `Desc` | `string` | Shared option: tooltip description. |
| `Disabled`, `Hidden` | `bool` | Shared options: turn off input or hide the node. |
| `Weight` | `float64` | Shared option: row share. Zero keeps the default. |
| `Fixed`, `Fill` | `bool` | Shared options: keep natural width or fill column height. |
| `Events`, `ViewEvents` | `bool` | Shared options: forward input or report scroll changes. |
| `Initial`, `Animate` | `map[int]any` | Motion values keyed by animation constants. |
| `Transition` | `map[string]any` | Timing and easing settings. |

## Examples

### Snap toggle

Starts off and displays its snap icon.

::: example toggle
:::

### Active flat toggle

Starts on with a distinct on-state icon and no emboss.

::: example toggle alternate
:::

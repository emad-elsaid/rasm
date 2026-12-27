# Toggle

A button that stays pressed while its value is on.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `label` | `string` | Text beside the toggle. |
| `value` | `bool` | Initial pressed state. |
| `Icon` | `icons.Icon` | Optional icon. |
| `IconOn` | `icons.Icon` | Optional icon while on. |
| `Flat` | `bool` | Remove the emboss. |
| `Switch` | `bool` | Show a sliding switch instead of the button and its icons. |
| `Default` | `*bool` | Reset value. Use `nil` to reset to `value`. |
| `OnChange` | `func(bool)` | Callback with the updated value. |
| `Tooltip` | `rasm.Widget` | Hint to show on hover. Use `tooltip.Text("…")` for text. |
| `Disabled`, `Hidden` | `bool` | Shared options: turn off input or hide the node. |
| `Events`, `ViewEvents` | `bool` | Shared options: forward input or report scroll changes. |

## Examples

### Snap toggle

Starts off and displays its snap icon.

::: example toggle
:::

### Active flat toggle

Starts on with a distinct on-state icon and no emboss.

::: example toggle alternate
:::

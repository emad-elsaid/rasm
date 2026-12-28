# Toggle

A button that stays pressed while its value is on.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `Label` | `text.Text` | Text beside the toggle. |
| `Value` | `float64` | Zero means off. Use `1` for on or `checkbox.State(checked)` for a boolean. |
| `Label.Icon` | `icons.Icon` | Optional icon. |
| `IconOn` | `icons.Icon` | Optional icon while on. |
| `Flat` | `bool` | Remove the emboss. |
| `Switch` | `bool` | Show a sliding switch instead of the button and its icons. |
| `Defval` | `float64` | Set `DefaultSet` to use this reset value. Otherwise, reset restores the initial value. |
| `OnChange` | `func(bool)` | Callback with the updated value. |
| `Tooltip` | `rasm.Widget` | Hint to show on hover. Use `tooltip.Text("…")` for text. |
| `Disabled`, `Hidden` | `bool` | turn off input or hide the node. |
| `Events`, `ViewEvents` | `bool` | forward input or report scroll changes. |

## Examples

### Snap toggle

Starts off and displays its snap icon.

::: example toggle
:::

### Active flat toggle

Starts on with a distinct on-state icon and no emboss.

::: example toggle alternate
:::

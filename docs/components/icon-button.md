# IconButton

Set `Caption.Icon` in `button.Button` and leave `Caption.Text` empty.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `Caption.Icon` | `icons.Icon` | Built-in icon, such as `icons.Trash()`. |
| `Flat` | `bool` | Hide the default embossing. |
| `OnClick` | `func()` | Callback invoked on activation. |
| `Tooltip` | `rasm.Widget` | Hint to show on hover. Use `tooltip.Text("…")` for text. |
| `Disabled`, `Hidden` | `bool` | Block interaction with the widget or hide it. |
| `Events`, `ViewEvents` | `bool` | forward input or report scroll changes. |

## Examples

### Embossed delete

Shows a trash icon with embossing.

::: example icon-button
:::

### Flat settings

Uses a gear icon with `Flat: true`.

::: example icon-button alternate
:::

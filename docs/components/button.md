# Button

Use a button to run an action when the user clicks it.
For pointer input, `OnClick` runs when the user releases the pointer over the button.

For an inline button, set `Caption` to a `text.Text` value. The parent initializes the button and its permanent caption when you add the button.
The button uses `Caption.Text` and `Caption.Bold` for sizing and drawing. The accessible name comes from `Caption.Text` unless you set a separate `Label`.
Assign `OnClick` to replace the action or set it to `nil` to clear it.
An explicit `rasm.Handlers.Click` overrides this action.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `Caption` | `text.Text` | The inline label. Set `Caption.Text` to change it. |
| `Caption.Icon` | `icons.Icon` | Optional built-in icon. |
| `Flat` | `bool` | Draw the button without a raised edge. |
| `OnClick` | `rasm.ClickAction` | Assign a `func()` to run when the user activates the button. |
| `Tooltip` | `rasm.Widget` | Hint to show on hover. Use `tooltip.Text("…")` for text. |
| `Disabled`, `Hidden` | `bool` | Block interaction with the widget or hide it. |
| `Events`, `ViewEvents` | `bool` | Forward input or report scroll changes. |

## Examples

### Run action

Hover over **Run** to see its tooltip. Use `node.SetTooltip(tooltip.Text("Run again"))` to change the text or `node.SetTooltip(nil)` to remove it.

::: example button
:::

### Flat stop action

Uses a flat style and a stop icon.

::: example button alternate
:::

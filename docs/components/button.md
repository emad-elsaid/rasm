# Button

Use a button to run an action when the user clicks it.
For pointer input, `OnClick` runs when the user releases the pointer over the button.

The button embeds `text.Text` as its first child. Set `Text: text.Text{Text: "Save"}` in the button literal or call `SetText("Save")` to update the caption.
To show both a caption and an icon, put them in the same field: `Text: text.Text{Text: "Run", Icon: icons.Play()}`.
The accessible name comes from the caption unless you set a separate `Label`.
Assign `OnClick` to replace the action or set it to `nil` to clear it.
An explicit `rasm.Handlers.Click` overrides this action.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `Text` | `text.Text` | The caption. Use `DisplayText()` to read its string. |
| `Icon` | `icons.Icon` | Optional built-in icon. |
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

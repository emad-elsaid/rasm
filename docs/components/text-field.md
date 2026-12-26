# Text field {#textfield}

Use `textfield.New` to display a label and edit one line of text.
Use [Text](/components/text) for a caption that users can't edit.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `label` | `string` | Visible label. |
| `value` | `string` | Initial text. |
| `opt` | `textfield.Opt` | Optional field and shared widget settings. |
| `Placeholder` | `string` | Hint shown when the value is empty. |
| `Icon` | `icons.Icon` | Leading icon. |
| `Live` | `bool` | Enables updates while typing. |
| `OnChange` | `func(string)` | Called when the text changes. |
| `Tooltip` | `rasm.Widget` | Hint to show on hover. Use `tooltip.Text("…")` for text. |
| `Disabled`, `Hidden` | `bool`, `bool` | Shared initial interaction and visibility controls. |

## Examples

### Basic text field

A labeled field with an initial value.

::: example text-field
:::

### Search-style name entry

Adds a placeholder, icon, and live typing updates.

::: example text-field alternate
:::

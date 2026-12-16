# TextField

A labeled single-line text editor.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `label` | `string` | Visible label. |
| `value` | `string` | Initial text. |
| `options` | `TextOpts` | Optional field and shared widget settings. |
| `Placeholder` | `string` | Hint shown when the value is empty. |
| `Icon` | `string` | Leading icon name. |
| `Live` | `bool` | Enables updates while typing. |
| `OnChange` | `func(string)` | Called when the text changes. |
| `Desc` | `string` | Shared tooltip description. |
| `Weight`, `Fixed`, `Fill` | `float64`, `bool`, `bool` | Shared layout sizing controls. |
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

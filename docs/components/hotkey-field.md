# HotkeyField

A field that captures a key binding after activation.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `label` | `string` | Visible label. |
| `value` | `string` | Initial binding text. |
| `opt` | `hotkey.Opt` | Optional field and shared widget settings. |
| `Placeholder` | `string` | Hint shown when the value is empty. |
| `Icon` | `*icons.Icon` | Leading icon. |
| `Live` | `bool` | Enables updates while typing. |
| `OnChange` | `func(string)` | Called when the binding changes. |
| `Desc` | `string` | Shared tooltip description. |
| `Weight`, `Fixed`, `Fill` | `float64`, `bool`, `bool` | Shared layout sizing controls. |
| `Disabled`, `Hidden` | `bool`, `bool` | Shared initial interaction and visibility controls. |

## Examples

### Basic search shortcut

Displays a shortcut that can be recaptured by activating the field.

::: example hotkey-field
:::

### Command shortcut

Shows a longer binding and a capture hint.

::: example hotkey-field alternate
:::

# Hotkey field {#hotkeyfield}

A field that captures a key binding after activation.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `label` | `string` | Visible label. |
| `value` | `string` | Initial binding text. |
| `opt` | `hotkey.Opt` | Optional field and shared widget settings. |
| `Placeholder` | `string` | Hint shown when the value is empty. |
| `OnChange` | `func(string)` | Called when the binding changes. |
| `Tooltip` | `rasm.Widget` | Hint to show on hover. Use `tooltip.Text("…")` for text. |
| `Disabled`, `Hidden` | `bool`, `bool` | Shared initial interaction and visibility controls. |

## Examples

### Basic search shortcut

Activate the field to record a new shortcut.

::: example hotkey-field
:::

### Command shortcut

Shows a longer binding and a capture hint.

::: example hotkey-field alternate
:::

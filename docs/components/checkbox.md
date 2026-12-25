# Checkbox

An option box that stores an on/off value.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `label` | `string` | Text beside the checkbox. |
| `value` | `bool` | Initial checked state. |
| `Default` | `*bool` | Reset value. Pass `nil` to reset to `value`. |
| `OnChange` | `func(bool)` | Callback with the updated value. |
| `Tooltip` | `rasm.Widget` | Hint to show on hover. Use `tooltip.Text("…")` for text. |
| `Disabled`, `Hidden` | `bool` | Block interaction with the widget or hide it. |
| `Events`, `ViewEvents` | `bool` | Shared options: forward input or report scroll changes. |

## Examples

### Enabled option

Starts checked to enable shadows.

::: example checkbox
:::

<a id="disabled-option"></a>

### Unchecked option

Starts unchecked and adds a tooltip description.

::: example checkbox alternate
:::

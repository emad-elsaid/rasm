# Checkbox

An option box that stores an on/off value.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `Label` | `text.Text` | Text beside the checkbox. |
| `Value` | `float64` | Zero means off. Use `1` for on or `checkbox.State(checked)` for a boolean. |
| `Defval` | `float64` | Set `DefaultSet` to use this reset value. Otherwise, reset restores the initial value. |
| `OnChange` | `func(bool)` | Callback with the updated value. |
| `Tooltip` | `rasm.Widget` | Hint to show on hover. Use `tooltip.Text("…")` for text. |
| `Disabled`, `Hidden` | `bool` | Block interaction with the widget or hide it. |
| `Events`, `ViewEvents` | `bool` | forward input or report scroll changes. |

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

# Checkbox

An option box that stores an on/off value.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `label` | `string` | Text beside the checkbox. |
| `value` | `bool` | Initial checked state. |
| `Default` | `*bool` | Reset value. Pass `nil` to reset to `value`. |
| `OnChange` | `func(bool)` | Callback with the updated value. |
| `Desc` | `string` | Shared option: tooltip description. |
| `Disabled`, `Hidden` | `bool` | Block interaction with the widget or hide it. |
| `Events`, `ViewEvents` | `bool` | Shared options: forward input or report scroll changes. |
| `Initial`, `Animate` | `map[int]any` | Motion values keyed by animation constants. |
| `Transition` | `map[string]any` | Timing and easing settings. |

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

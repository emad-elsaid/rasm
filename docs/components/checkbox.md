# Checkbox

An option box that stores an on/off value.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `label` | `string` | Text beside the checkbox. |
| `value` | `bool` | Initial checked state. |
| `Default` | `*bool` | Reset value; nil uses `value`. |
| `OnChange` | `func(bool)` | Callback with the updated value. |
| `Desc` | `string` | Shared option: tooltip description. |
| `Disabled`, `Hidden` | `bool` | Shared options: disable or hide the node. |
| `Weight` | `float64` | Shared option: row share; zero keeps the default. |
| `Fixed`, `Fill` | `bool` | Shared options: keep natural width or fill column height. |
| `Events`, `ViewEvents` | `bool` | Shared options: forward input or report scroll changes. |
| `Initial`, `Animate` | `map[int]any` | Motion values keyed by animation constants. |
| `Transition` | `map[string]any` | Timing and easing settings. |

## Examples

### Enabled option

Starts checked to enable shadows.

::: example checkbox
:::

### Disabled option

Starts unchecked and adds a tooltip description.

::: example checkbox alternate
:::

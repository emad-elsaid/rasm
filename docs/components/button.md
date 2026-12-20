# Button

An operator button that invokes a callback when released over it.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `text` | `string` | Button label. |
| `Icon` | `*icons.Icon` | Optional built-in icon. |
| `Flat` | `bool` | Remove the button emboss. |
| `OnClick` | `func()` | Callback invoked on activation. |
| `Desc` | `string` | Shared option: tooltip description. |
| `Disabled`, `Hidden` | `bool` | Shared options: disable or hide the node. |
| `Weight` | `float64` | Shared option: row share; zero keeps the default. |
| `Fixed`, `Fill` | `bool` | Shared options: keep natural width or fill column height. |
| `Events`, `ViewEvents` | `bool` | Shared options: forward input or report scroll changes. |
| `Initial`, `Animate` | `map[int]any` | Motion values keyed by animation constants. |
| `Transition` | `map[string]any` | Timing and easing settings. |

## Examples

### Run action

Adds a play icon to a standard button.

::: example button
:::

### Flat stop action

Uses a flat style and a stop icon.

::: example button alternate
:::

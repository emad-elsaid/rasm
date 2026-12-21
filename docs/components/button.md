# Button

Use a button to run an action when the user clicks it.
For pointer input, `OnClick` runs when the user releases the pointer over the button.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `text` | `string` | Button label. |
| `Icon` | `*icons.Icon` | Optional built-in icon. |
| `Flat` | `bool` | Draw the button without a raised edge. |
| `OnClick` | `func()` | Run this function when the user activates the button. |
| `Desc` | `string` | Shared option: tooltip description. |
| `Disabled`, `Hidden` | `bool` | Block interaction with the widget or hide it. |
| `Weight` | `float64` | Share of row space. Zero keeps the default. |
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

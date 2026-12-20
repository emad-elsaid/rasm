# IconButton

Pass an empty caption and set `Icon` in `button.Opt`.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `Icon` | `*icons.Icon` | Built-in icon, such as `icons.Trash`. |
| `Flat` | `bool` | Hide the default embossing. |
| `OnClick` | `func()` | Callback invoked on activation. |
| `Desc` | `string` | Shared option: tooltip description. |
| `Disabled`, `Hidden` | `bool` | Shared options: disable or hide the node. |
| `Weight` | `float64` | Shared option: row share; zero keeps the default. |
| `Fixed`, `Fill` | `bool` | Shared options: keep natural width or fill column height. |
| `Events`, `ViewEvents` | `bool` | Shared options: forward input or report scroll changes. |
| `Initial`, `Animate` | `map[int]any` | Motion values keyed by animation constants. |
| `Transition` | `map[string]any` | Timing and easing settings. |

## Examples

### Embossed delete

Shows a trash icon with embossing.

::: example icon-button
:::

### Flat settings

Uses a gear icon with `Flat: true`.

::: example icon-button alternate
:::

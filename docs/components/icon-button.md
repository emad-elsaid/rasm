# IconButton

An icon-only button, flat by default.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `icon` | `string` | Blender icon name. |
| `Emboss` | `bool` | Add embossing; the default is flat. |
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

Uses a gear icon with the default flat style.

::: example icon-button alternate
:::

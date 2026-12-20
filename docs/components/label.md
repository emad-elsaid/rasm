# Label

Displays static text, optionally with an icon.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `text` | `string` | Text to display. |
| `Icon` | `*icons.Icon` | Optional built-in icon. |
| `Align` | `int` | `rasm.AlignLeft`, `rasm.AlignCenter`, or `rasm.AlignRight`. |
| `Color` | `*rasm.Color` | Optional text color. |
| `Muted` | `bool` | Use the current theme's text at 75% opacity for supporting labels. An explicit `Color` takes precedence. |
| `Bold` | `bool` | Draw text in bold. |
| `Desc` | `string` | Shared option: tooltip description. |
| `Disabled`, `Hidden` | `bool` | Shared options: disable or hide the node. |
| `Weight` | `float64` | Shared option: row share; zero keeps the default. |
| `Fixed`, `Fill` | `bool` | Shared options: keep natural width or fill column height. |
| `Events`, `ViewEvents` | `bool` | Shared options: forward input or report scroll changes. |
| `Initial`, `Animate` | `map[int]any` | Motion values keyed by animation constants. |
| `Transition` | `map[string]any` | Timing and easing settings. |

## Examples

### Status label

An icon and bold text make the status easy to scan.

::: example label
:::

### Muted centered label

Centers the text and changes its color.

::: example label alternate
:::
